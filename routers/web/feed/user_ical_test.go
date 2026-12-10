// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package feed

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	"gitea.dev/models/unit"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/optional"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/timeutil"
	auth_service "gitea.dev/services/auth"
	"gitea.dev/services/context"
	"gitea.dev/services/contexttest"
	feed_service "gitea.dev/services/feed"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortByClosestDeadline(t *testing.T) {
	const now = timeutil.TimeStamp(1_000_000)
	issues := issues_model.IssueList{
		{ID: 5, DeadlineUnix: now + 300},
		{ID: 4, DeadlineUnix: now - 100}, // overdue counts by distance too
		{ID: 3, DeadlineUnix: now + 100}, // ties with ID 4: the lower ID first, as the query orders them
		{ID: 1, DeadlineUnix: now + 200},
	}
	sortByClosestDeadline(issues, now)
	assert.Equal(t, []int64{3, 4, 1, 5}, issueIDs(issues))
}

func issueIDs(issues issues_model.IssueList) []int64 {
	ids := make([]int64, 0, len(issues))
	for _, issue := range issues {
		ids = append(ids, issue.ID)
	}
	return ids
}

// prepareAssignedDeadlines assigns user4 org3/repo3 issue id 6 and pull id 12, which it reads through team 2,
// and public user2/repo1 issues id 1 (open) and id 5 (closed), all with deadlines
func prepareAssignedDeadlines(t *testing.T, now timeutil.TimeStamp) {
	require.NoError(t, unittest.PrepareTestDatabase())
	day := func(n int) timeutil.TimeStamp { return now.AddDuration(time.Duration(n) * 24 * time.Hour) }
	for id, due := range map[int64]timeutil.TimeStamp{6: day(7), 12: day(1), 1: day(-2), 5: day(3), 7: day(1)} { // 7: user2/repo2, not user4's
		require.NoError(t, issues_model.UpdateIssueCols(t.Context(), &issues_model.Issue{ID: id, DeadlineUnix: due}, "deadline_unix"))
	}
	for _, id := range []int64{6, 12, 1, 5} {
		require.NoError(t, db.Insert(t.Context(), &issues_model.IssueAssignees{AssigneeID: 4, IssueID: id}))
	}
}

func TestAssignedICalIssues(t *testing.T) {
	now := timeutil.TimeStampNow()
	prepareAssignedDeadlines(t, now)
	user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
	assigned := func(t *testing.T, isClosed optional.Option[bool]) []int64 {
		ctx, _ := contexttest.MockContext(t, "/user4/-/deadlines.ics")
		issues, repos, err := assignedICalIssues(ctx, user4, isClosed, now)
		require.NoError(t, err)
		for _, issue := range issues {
			assert.Contains(t, repos, issue.RepoID, "every row's repository is there to name it")
		}
		return issueIDs(issues)
	}
	unassign := func(t *testing.T, issueID int64) func() {
		_, err := db.GetEngine(t.Context()).Delete(&issues_model.IssueAssignees{AssigneeID: 4, IssueID: issueID})
		require.NoError(t, err)
		return func() {
			require.NoError(t, db.Insert(t.Context(), &issues_model.IssueAssignees{AssigneeID: 4, IssueID: issueID}))
		}
	}
	dropTeamUnit := func(t *testing.T, unitType unit.Type) func() {
		tu := unittest.AssertExistsAndLoadBean(t, &organization.TeamUnit{TeamID: 2, Type: unitType})
		_, err := db.DeleteByID[organization.TeamUnit](t.Context(), tu.ID)
		require.NoError(t, err)
		return func() {
			tu.ID = 0
			require.NoError(t, db.Insert(t.Context(), tu))
		}
	}

	t.Run("AC1 open, closest to today first", func(t *testing.T) {
		assert.Equal(t, []int64{12, 1, 6}, assigned(t, optional.Some(false))) // 1 day ahead, 2 days overdue, 7 days ahead
	})
	t.Run("AC3 state", func(t *testing.T) {
		assert.Equal(t, []int64{5}, assigned(t, optional.Some(true)))
		assert.Equal(t, []int64{12, 1, 5, 6}, assigned(t, optional.None[bool]()))
	})
	t.Run("AC6 the cap keeps the closest across issues and pulls", func(t *testing.T) {
		defer test.MockVariableValue(&ICalMaxItems, 2)()
		assert.Equal(t, []int64{12, 1}, assigned(t, optional.Some(false)))
	})
	t.Run("AC4 the Pull Requests unit lost", func(t *testing.T) {
		defer dropTeamUnit(t, unit.TypePullRequests)()
		assert.Equal(t, []int64{1, 6}, assigned(t, optional.Some(false)))
		defer unassign(t, 1)()
		assert.Equal(t, []int64{6}, assigned(t, optional.Some(false)), "no readable pull repository: that query is skipped")
	})
	t.Run("AC4 the Issues unit lost", func(t *testing.T) {
		defer dropTeamUnit(t, unit.TypeIssues)()
		assert.Equal(t, []int64{12, 1}, assigned(t, optional.Some(false)))
		defer unassign(t, 1)()
		assert.Equal(t, []int64{12}, assigned(t, optional.Some(false)), "no readable issue repository: that query is skipped")
	})
	t.Run("AC4 nothing readable gives nothing, not every assigned row", func(t *testing.T) {
		defer dropTeamUnit(t, unit.TypePullRequests)()
		defer dropTeamUnit(t, unit.TypeIssues)()
		defer unassign(t, 1)()
		assert.Empty(t, assigned(t, optional.Some(false)))
	})
}

func TestUserDeadlinesICal(t *testing.T) {
	prepareAssignedDeadlines(t, timeutil.TimeStampNow())
	serve := func(t *testing.T, query string, doerID int64, authedMethod string, contextUserID int64) (*context.Context, int, string) {
		ctx, resp := contexttest.MockContext(t, "/user4/-/deadlines.ics"+query)
		if doerID != 0 {
			contexttest.LoadUser(t, ctx, doerID)
			ctx.Data["AuthedMethod"] = authedMethod
		}
		ctx.ContextUser = unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: contextUserID})
		UserDeadlinesICal(ctx)
		return ctx, resp.Code, resp.Body.String()
	}

	t.Run("AC1 AC2 AC5 the owner's own calendar token", func(t *testing.T) {
		ctx, code, body := serve(t, "?calendar_token=valid", 4, auth_service.CalendarTokenMethodName, 4)
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, "private, max-age=300", ctx.Resp.Header().Get("Cache-Control"))
		cal, err := ics.ParseCalendar(strings.NewReader(body))
		require.NoError(t, err)
		summaries := map[string]string{}
		for _, e := range cal.Events() {
			summaries[e.Id()] = e.GetProperty(ics.ComponentPropertySummary).Value
		}
		uid := func(id int64) string { return feed_service.ICalUID("issue", id, setting.Domain) }
		assert.Len(t, summaries, 3)
		assert.Equal(t, "issue1 (user2/repo1#1)", summaries[uid(1)])
		assert.Contains(t, summaries, uid(6))
		assert.Contains(t, summaries, uid(12))
	})
	t.Run("AC3 state", func(t *testing.T) {
		_, code, body := serve(t, "?calendar_token=valid&state=closed", 4, auth_service.CalendarTokenMethodName, 4)
		require.Equal(t, http.StatusOK, code)
		cal, err := ics.ParseCalendar(strings.NewReader(body))
		require.NoError(t, err)
		require.Len(t, cal.Events(), 1)
		assert.Equal(t, feed_service.ICalUID("issue", 5, setting.Domain), cal.Events()[0].Id())
	})
	t.Run("AC7 a browser session", func(t *testing.T) {
		_, code, _ := serve(t, "", 4, "session", 4)
		assert.Equal(t, http.StatusNotFound, code)
	})
	t.Run("AC7 another user's token, a site admin's included", func(t *testing.T) {
		_, code, _ := serve(t, "?calendar_token=valid", 1, auth_service.CalendarTokenMethodName, 4)
		assert.Equal(t, http.StatusNotFound, code)
	})
	t.Run("AC7 no token", func(t *testing.T) {
		_, code, _ := serve(t, "", 0, "", 4)
		assert.Equal(t, http.StatusNotFound, code)
	})
	t.Run("AC10 the link the settings page shows", func(t *testing.T) {
		assert.Equal(t, "/user4/-/deadlines.ics", UserDeadlinesICalLink(unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})))
	})
	t.Run("AC9 an organisation's path", func(t *testing.T) {
		_, code, _ := serve(t, "?calendar_token=valid", 4, auth_service.CalendarTokenMethodName, 3)
		assert.Equal(t, http.StatusNotFound, code)
	})
}
