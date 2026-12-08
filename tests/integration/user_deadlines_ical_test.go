// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unit"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/timeutil"
	"gitea.dev/routers/web/feed"
	feed_service "gitea.dev/services/feed"
	repo_service "gitea.dev/services/repository"
	"gitea.dev/tests"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserDeadlinesICal(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	// user4 is assigned org3/repo3 issue #1 (id 6) and pull #2 (id 12), which it reads through team 2,
	// and public user2/repo1 issues #1 (id 1, open) and #4 (id 5, closed)
	now := timeutil.TimeStampNow()
	day := func(n int) timeutil.TimeStamp { return now.AddDuration(time.Duration(n) * 24 * time.Hour) }
	for id, due := range map[int64]timeutil.TimeStamp{6: day(7), 12: day(1), 1: day(-2), 5: day(3), 7: day(1)} { // 7: user2/repo2, not user4's
		require.NoError(t, issues_model.UpdateIssueCols(t.Context(), &issues_model.Issue{ID: id, DeadlineUnix: due}, "deadline_unix"))
	}
	assign := func(t *testing.T, issueID int64) {
		require.NoError(t, db.Insert(t.Context(), &issues_model.IssueAssignees{AssigneeID: 4, IssueID: issueID}))
	}
	unassign := func(t *testing.T, issueID int64) {
		_, err := db.GetEngine(t.Context()).Delete(&issues_model.IssueAssignees{AssigneeID: 4, IssueID: issueID})
		require.NoError(t, err)
	}
	for _, id := range []int64{6, 12, 1, 5} {
		assign(t, id)
	}

	tokenOf := func(uid int64) string {
		token, err := auth_model.GenerateCalendarToken(t.Context(), uid)
		require.NoError(t, err)
		return token
	}
	user4Token := tokenOf(4)
	uid := func(id int64) string { return feed_service.ICalUID("issue", id, setting.Domain) }
	get := func(url string) *RequestWrapper { return NewRequest(t, "GET", url) }
	feedURL := func(query string) string { return "/user4/-/deadlines.ics?" + query }
	fetch := func(t *testing.T, url string) (*httptest.ResponseRecorder, *ics.Calendar, []string) {
		resp := MakeRequest(t, get(url), http.StatusOK)
		cal, err := ics.ParseCalendar(resp.Body)
		require.NoError(t, err)
		var ids []string
		for _, e := range cal.Events() {
			ids = append(ids, e.Id())
		}
		return resp, cal, ids
	}
	summaries := func(cal *ics.Calendar) map[string]string {
		m := map[string]string{}
		for _, e := range cal.Events() {
			m[e.Id()] = e.GetProperty(ics.ComponentPropertySummary).Value
		}
		return m
	}
	tokenQuery := "calendar_token=" + user4Token

	t.Run("AC1 AC2 assigned issues and pulls across repositories, kept out of shared caches", func(t *testing.T) {
		resp, cal, ids := fetch(t, feedURL(tokenQuery))
		assert.Equal(t, "private, max-age=300", resp.Header().Get("Cache-Control"))
		assert.ElementsMatch(t, []string{uid(6), uid(12), uid(1)}, ids) // not closed id 5, nor id 7 assigned to no one
		assert.Equal(t, "issue1 (user2/repo1#1)", summaries(cal)[uid(1)])
	})

	t.Run("AC3 state", func(t *testing.T) {
		_, _, ids := fetch(t, feedURL(tokenQuery+"&state=closed"))
		assert.Equal(t, []string{uid(5)}, ids)
		_, _, ids = fetch(t, feedURL(tokenQuery+"&state=all"))
		assert.ElementsMatch(t, []string{uid(6), uid(12), uid(1), uid(5)}, ids)
		_, _, ids = fetch(t, feedURL(tokenQuery+"&state=bogus"))
		assert.ElementsMatch(t, []string{uid(6), uid(12), uid(1)}, ids)
	})

	t.Run("AC5 the same UID, title and link as the repository feed", func(t *testing.T) {
		_, personal, _ := fetch(t, feedURL(tokenQuery))
		_, repoFeed, _ := fetch(t, "/org3/repo3/issues.ics?"+tokenQuery)
		mine, theirs := summaries(personal), summaries(repoFeed)
		for _, id := range []string{uid(6), uid(12)} {
			require.Contains(t, theirs, id)
			assert.Equal(t, theirs[id], mine[id])
		}
		urls := map[string]string{}
		for _, e := range repoFeed.Events() {
			urls[e.Id()] = e.GetProperty(ics.ComponentPropertyUrl).Value
		}
		for _, e := range personal.Events() {
			if want, ok := urls[e.Id()]; ok {
				assert.Equal(t, want, e.GetProperty(ics.ComponentPropertyUrl).Value)
			}
		}
	})

	t.Run("AC6 capped to the deadlines closest to today", func(t *testing.T) {
		defer test.MockVariableValue(&feed.ICalMaxItems, 2)()
		_, _, ids := fetch(t, feedURL(tokenQuery))
		assert.Equal(t, []string{uid(12), uid(1)}, ids) // 1 day ahead, 2 days overdue; the issue 7 days ahead is cut
	})

	t.Run("AC4 lost access hides rows per unit, though the assignment stays", func(t *testing.T) {
		for hidden, shown := range map[unit.Type]int64{unit.TypePullRequests: 6, unit.TypeIssues: 12} {
			tu := unittest.AssertExistsAndLoadBean(t, &organization.TeamUnit{TeamID: 2, Type: hidden})
			_, err := db.DeleteByID[organization.TeamUnit](t.Context(), tu.ID)
			require.NoError(t, err)
			_, _, ids := fetch(t, feedURL(tokenQuery))
			assert.ElementsMatch(t, []string{uid(shown), uid(1)}, ids)

			unassign(t, 1) // no readable repository left for one kind: that query must be skipped, not run unfiltered
			_, _, ids = fetch(t, feedURL(tokenQuery))
			if hidden == unit.TypeIssues {
				assert.Equal(t, []string{uid(12)}, ids)
			} else {
				assert.Equal(t, []string{uid(6)}, ids)
			}
			assign(t, 1)

			tu.ID = 0 // MSSQL refuses an explicit value for an identity column, so let it assign one
			require.NoError(t, db.Insert(t.Context(), tu))
		}

		// the team loses the repository: unlike removing a team member, this keeps the assignee rows
		team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 2})
		require.NoError(t, repo_service.RemoveRepositoryFromTeam(t.Context(), team, 3))
		assigned, err := issues_model.IsUserAssignedToIssue(t.Context(), &issues_model.Issue{ID: 6}, 4)
		require.NoError(t, err)
		require.True(t, assigned)
		_, _, ids := fetch(t, feedURL(tokenQuery))
		assert.Equal(t, []string{uid(1)}, ids)

		unassign(t, 1) // nothing readable at all: the feed is empty, not every assigned row
		_, cal, ids := fetch(t, feedURL(tokenQuery))
		assert.Empty(t, ids)
		assert.NotNil(t, cal)
		assign(t, 1)

		repo3 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 3})
		require.NoError(t, repo_service.TeamAddRepository(t.Context(), team, repo3))
		_, _, ids = fetch(t, feedURL(tokenQuery))
		assert.ElementsMatch(t, []string{uid(6), uid(12), uid(1)}, ids)
	})

	t.Run("AC7 only the owner's own calendar token opens it", func(t *testing.T) {
		MakeRequest(t, get("/user4/-/deadlines.ics"), http.StatusNotFound)
		MakeRequest(t, get(feedURL("calendar_token="+tokenOf(2))), http.StatusNotFound)
		MakeRequest(t, get(feedURL("calendar_token="+tokenOf(1))), http.StatusNotFound) // user1 is a site administrator
		MakeRequest(t, get(feedURL("token="+user4Token)), http.StatusNotFound)

		session := loginUser(t, "user4")
		session.MakeRequest(t, get("/user4/-/deadlines.ics"), http.StatusNotFound)
		pat := getTokenForLoggedInUser(t, session, auth_model.AccessTokenScopeReadIssue, auth_model.AccessTokenScopeReadUser)
		MakeRequest(t, get("/user4/-/deadlines.ics").AddTokenAuth(pat), http.StatusNotFound)
		MakeRequest(t, get(feedURL("token="+pat)), http.StatusNotFound)
		MakeRequest(t, get("/user4/-/deadlines.ics").AddBasicAuth("user4"), http.StatusNotFound)

		oldToken := user4Token
		user4Token = tokenOf(4)
		tokenQuery = "calendar_token=" + user4Token
		MakeRequest(t, get(feedURL("calendar_token="+oldToken)), http.StatusNotFound)
		MakeRequest(t, get(feedURL(tokenQuery)), http.StatusOK)
		require.NoError(t, auth_model.DeleteCalendarToken(t.Context(), 4))
		MakeRequest(t, get(feedURL(tokenQuery)), http.StatusNotFound)
		user4Token = tokenOf(4)
		tokenQuery = "calendar_token=" + user4Token
	})

	t.Run("AC9 unknown user, organisation, feeds turned off", func(t *testing.T) {
		MakeRequest(t, get("/no-such-user/-/deadlines.ics?"+tokenQuery), http.StatusNotFound)
		MakeRequest(t, get("/org3/-/deadlines.ics?"+tokenQuery), http.StatusNotFound)
		func() {
			defer test.MockVariableValue(&setting.Other.EnableFeed, false)()
			MakeRequest(t, get(feedURL(tokenQuery)), http.StatusNotFound)
		}()
		MakeRequest(t, get(feedURL(tokenQuery)), http.StatusOK)
	})

	t.Run("AC10 the settings page shows the feed's URL", func(t *testing.T) {
		session := loginUser(t, "user4")
		link := func(t *testing.T) (string, bool) {
			resp := session.MakeRequest(t, get("/user/settings/applications"), http.StatusOK)
			return NewHTMLParser(t, resp.Body).Find("#calendar-deadlines input[readonly]").Attr("value")
		}
		value, ok := link(t)
		require.True(t, ok)
		assert.Equal(t, setting.AppURL+"user4/-/deadlines.ics?calendar_token="+user4Token, value)
		MakeRequest(t, get(value[len(setting.AppURL)-1:]), http.StatusOK)

		func() {
			defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()
			_, ok = link(t)
			assert.False(t, ok, "the token can no longer be shown")
		}()

		require.NoError(t, auth_model.DeleteCalendarToken(t.Context(), 4))
		_, ok = link(t)
		assert.False(t, ok, "no token")
		user4Token = tokenOf(4)
		tokenQuery = "calendar_token=" + user4Token
	})

	// must stay last: it deactivates user4
	t.Run("AC8 a deactivated or prohibited owner's token opens nothing", func(t *testing.T) {
		user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
		user4.IsActive = false
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user4, "is_active"))
		MakeRequest(t, get(feedURL(tokenQuery)), http.StatusNotFound)
		user4.IsActive, user4.ProhibitLogin = true, true
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user4, "is_active", "prohibit_login"))
		MakeRequest(t, get(feedURL(tokenQuery)), http.StatusNotFound)
	})
}
