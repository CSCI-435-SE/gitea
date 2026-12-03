// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	"gitea.dev/models/perm"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unit"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/util"
	feed_service "gitea.dev/services/feed"
	org_service "gitea.dev/services/org"
	repo_service "gitea.dev/services/repository"
	"gitea.dev/tests"

	"github.com/PuerkitoBio/goquery"
	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// calendarTokenSection reads what the Calendar Token section of Settings → Applications shows
func calendarTokenSection(t *testing.T, session *TestSession) (heading, token string, buttons []string) {
	t.Helper()
	resp := session.MakeRequest(t, NewRequest(t, "GET", "/user/settings/applications"), http.StatusOK)
	doc := NewHTMLParser(t, resp.Body)
	header := doc.Find("#calendar-token")
	segment := header.Next()
	segment.Find(".button").Each(func(_ int, b *goquery.Selection) {
		if strings.Contains(b.AttrOr("data-url", ""), "/calendar_token") {
			buttons = append(buttons, strings.TrimSpace(b.Text()))
		}
	})
	token, _ = segment.Find(`input[readonly]`).Attr("value")
	return strings.TrimSpace(header.Text()), token, buttons
}

func TestCalendarTokenSettings(t *testing.T) {
	defer tests.PrepareTestEnv(t)()
	session := loginUser(t, "user2")
	// haveToken lets a subtest run alone; run in order, AC1 has already created the token
	haveToken := func(t *testing.T) string {
		if _, token, _ := calendarTokenSection(t, session); token != "" {
			return token
		}
		session.MakeRequest(t, NewRequest(t, "POST", "/user/settings/applications/calendar_token"), http.StatusOK)
		_, token, _ := calendarTokenSection(t, session)
		require.NotEmpty(t, token)
		return token
	}
	flashSuccess := func(t *testing.T) string {
		flash := session.GetCookieFlashMessage()
		require.NotNil(t, flash, "no flash message")
		return flash.SuccessMsg
	}

	t.Run("AC1 create, then shown on every visit", func(t *testing.T) {
		heading, token, _ := calendarTokenSection(t, session)
		assert.Equal(t, "Calendar Token", heading)
		assert.Empty(t, token)

		session.MakeRequest(t, NewRequest(t, "POST", "/user/settings/applications/calendar_token"), http.StatusOK)
		assert.Equal(t, "Your new calendar token has been generated.", flashSuccess(t))
		_, token, buttons := calendarTokenSection(t, session)
		require.NotEmpty(t, token)
		assert.Equal(t, []string{"Regenerate", "Delete"}, buttons)
		uid, err := auth_model.GetUserIDByCalendarToken(t.Context(), token)
		require.NoError(t, err)
		assert.EqualValues(t, 2, uid)

		_, shownAgain, _ := calendarTokenSection(t, session)
		assert.Equal(t, token, shownAgain)
	})

	t.Run("AC2 Regenerate", func(t *testing.T) {
		oldToken := haveToken(t)

		session.MakeRequest(t, NewRequest(t, "POST", "/user/settings/applications/calendar_token"), http.StatusOK)
		assert.Equal(t, "Your new calendar token has been generated.", flashSuccess(t))
		_, newToken, _ := calendarTokenSection(t, session)
		require.NotEmpty(t, newToken)
		assert.NotEqual(t, oldToken, newToken)
		_, err := auth_model.GetUserIDByCalendarToken(t.Context(), oldToken)
		assert.ErrorIs(t, err, util.ErrNotExist)
	})

	t.Run("token can no longer be shown", func(t *testing.T) {
		haveToken(t)
		defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()

		_, token, buttons := calendarTokenSection(t, session)
		assert.Empty(t, token)
		assert.Equal(t, []string{"Regenerate", "Delete"}, buttons)
	})

	t.Run("AC2 Delete", func(t *testing.T) {
		oldToken := haveToken(t)

		session.MakeRequest(t, NewRequest(t, "POST", "/user/settings/applications/calendar_token/delete"), http.StatusOK)
		assert.Equal(t, "Your calendar token has been deleted.", flashSuccess(t))
		_, token, buttons := calendarTokenSection(t, session)
		assert.Empty(t, token)
		assert.Len(t, buttons, 1, "only the button to create one")
		_, err := auth_model.GetUserIDByCalendarToken(t.Context(), oldToken)
		assert.ErrorIs(t, err, util.ErrNotExist)
	})

	t.Run("AC11 feeds turned off", func(t *testing.T) {
		defer test.MockVariableValue(&setting.Other.EnableFeed, false)()

		resp := session.MakeRequest(t, NewRequest(t, "GET", "/user/settings/applications"), http.StatusOK)
		assert.Zero(t, NewHTMLParser(t, resp.Body).Find("#calendar-token").Length())
		session.MakeRequest(t, NewRequest(t, "POST", "/user/settings/applications/calendar_token"), http.StatusNotFound)
		_, err := auth_model.GetCalendarToken(t.Context(), 2)
		assert.ErrorIs(t, err, util.ErrNotExist)
	})
}

func TestCalendarTokenFeeds(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	// due dates on private repos: user2/repo2 issue #2 (id 7); org3/repo3 issue #1 (id 6) and pull #2 (id 12)
	due := timeutil.TimeStampNow().AddDuration(7 * 24 * time.Hour)
	for _, id := range []int64{7, 6, 12} {
		require.NoError(t, issues_model.UpdateIssueCols(t.Context(), &issues_model.Issue{ID: id, DeadlineUnix: due}, "deadline_unix"))
	}
	milestone := &issues_model.Milestone{RepoID: 2, Name: "private milestone", DeadlineUnix: due}
	require.NoError(t, issues_model.NewMilestone(t.Context(), milestone))

	tokenOf := func(uid int64) string {
		token, err := auth_model.GenerateCalendarToken(t.Context(), uid)
		require.NoError(t, err)
		return token
	}
	user2Token := tokenOf(2)
	user4Token := tokenOf(4) // user4 reaches org3/repo3 only through team 2
	const madeUp = "0123456789abcdef0123456789abcdef01234567"
	uid := func(kind string, id int64) string { return feed_service.ICalUID(kind, id, setting.Domain) }
	fetch := func(t *testing.T, req *RequestWrapper, status int) (*httptest.ResponseRecorder, []string) {
		resp := MakeRequest(t, req, status)
		if status != http.StatusOK {
			return resp, nil
		}
		cal, err := ics.ParseCalendar(resp.Body)
		require.NoError(t, err)
		var ids []string
		for _, e := range cal.Events() {
			ids = append(ids, e.Id())
		}
		return resp, ids
	}
	get := func(url string) *RequestWrapper { return NewRequest(t, "GET", url) }

	t.Run("AC10 no token on a public repository, as today", func(t *testing.T) {
		resp, _ := fetch(t, get("/user2/repo1/milestones.ics"), http.StatusOK)
		assert.Equal(t, "public, max-age=300", resp.Header().Get("Cache-Control"))
	})

	t.Run("AC3 the owner's view, kept out of shared caches", func(t *testing.T) {
		resp, ids := fetch(t, get("/user2/repo2/issues.ics?calendar_token="+user2Token), http.StatusOK)
		assert.Equal(t, "private, max-age=300", resp.Header().Get("Cache-Control"))
		assert.Equal(t, []string{uid("issue", 7)}, ids)
		resp, ids = fetch(t, get("/user2/repo2/milestones.ics?calendar_token="+user2Token), http.StatusOK)
		assert.Equal(t, "private, max-age=300", resp.Header().Get("Cache-Control"))
		assert.Equal(t, []string{uid("milestone", milestone.ID)}, ids)

		resp, _ = fetch(t, get("/user2/repo1/milestones.ics?calendar_token="+user2Token), http.StatusOK)
		assert.Equal(t, "private, max-age=300", resp.Header().Get("Cache-Control"), "public repositories too")

		session := loginUser(t, "user2") // the subscribe link opened in the owner's browser
		session.MakeRequest(t, get("/user2/repo2/issues.ics?calendar_token="+user2Token), http.StatusOK)
	})

	t.Run("AC3 only the units the owner can read", func(t *testing.T) {
		url := "/org3/repo3/issues.ics?calendar_token=" + user4Token
		_, ids := fetch(t, get(url), http.StatusOK)
		assert.ElementsMatch(t, []string{uid("issue", 6), uid("issue", 12)}, ids)

		for hidden, shown := range map[unit.Type]string{unit.TypePullRequests: uid("issue", 6), unit.TypeIssues: uid("issue", 12)} {
			tu := unittest.AssertExistsAndLoadBean(t, &organization.TeamUnit{TeamID: 2, Type: hidden})
			_, err := db.DeleteByID[organization.TeamUnit](t.Context(), tu.ID)
			require.NoError(t, err)
			_, ids = fetch(t, get(url), http.StatusOK)
			assert.Equal(t, []string{shown}, ids)
			tu.ID = 0 // MSSQL refuses an explicit value for an identity column, so let it assign one
			require.NoError(t, db.Insert(t.Context(), tu))
		}
	})

	t.Run("AC4 any other page ignores the token", func(t *testing.T) {
		for _, url := range []string{
			"/user2/repo2?calendar_token=%s",
			"/user2/repo2.rss?calendar_token=%s",
			"/api/v1/repos/user2/repo2?calendar_token=%s",
			"/api/v1/repos/user2/repo2?token=%s",
		} {
			withToken := MakeRequest(t, get(fmt.Sprintf(url, user2Token)), NoExpectedStatus)
			withMadeUp := MakeRequest(t, get(fmt.Sprintf(url, madeUp)), NoExpectedStatus)
			assert.Equal(t, withMadeUp.Code, withToken.Code, url)
			MakeRequest(t, get(strings.Split(url, "?")[0]).AddBasicAuth("user2"), http.StatusOK) // the page shows repo2 to its signed-in owner
		}
		owner := loginUser(t, "user2")
		for _, page := range []string{"/user2/repo2/issues", "/user2/repo2/milestones", "/user2/repo2/issues/2"} { // the pages beside the feeds
			withToken := MakeRequest(t, get(page+"?calendar_token="+user2Token), NoExpectedStatus)
			withMadeUp := MakeRequest(t, get(page+"?calendar_token="+madeUp), NoExpectedStatus)
			assert.Equal(t, withMadeUp.Code, withToken.Code, page)
			owner.MakeRequest(t, get(page), http.StatusOK) // these take no basic auth, so the owner's session is the control
		}

		session := emptyTestSession(t) // nor does the token sign in the browser session it was sent with
		session.MakeRequest(t, get("/user2/repo2/issues.ics?calendar_token="+user2Token), http.StatusOK)
		session.MakeRequest(t, get("/user2/repo2"), http.StatusNotFound)
	})

	t.Run("AC5 other credentials still get 404 on a private feed", func(t *testing.T) {
		session := loginUser(t, "user2")
		pat := getTokenForLoggedInUser(t, session, auth_model.AccessTokenScopeReadRepository, auth_model.AccessTokenScopeReadIssue)
		for _, url := range []string{"/user2/repo2/issues.ics", "/user2/repo2/milestones.ics"} {
			session.MakeRequest(t, get(url), http.StatusNotFound)
			MakeRequest(t, get(url).AddTokenAuth(pat), http.StatusNotFound)
			MakeRequest(t, get(url+"?token="+pat), http.StatusNotFound)
			MakeRequest(t, get(url).AddBasicAuth("user2"), http.StatusNotFound)
		}
	})

	t.Run("AC11 feeds turned off", func(t *testing.T) {
		defer test.MockVariableValue(&setting.Other.EnableFeed, false)()
		for _, url := range []string{"/user2/repo2/issues.ics", "/user2/repo2/milestones.ics"} {
			MakeRequest(t, get(url+"?calendar_token="+user2Token), http.StatusNotFound)
		}
	})

	t.Run("AC2 a regenerated or deleted token opens nothing", func(t *testing.T) {
		feeds := []string{"/user2/repo2/issues.ics", "/user2/repo2/milestones.ics", "/user2/repo1/issues.ics", "/user2/repo1/milestones.ics"}
		oldToken := user2Token
		user2Token = tokenOf(2)
		for _, url := range feeds {
			MakeRequest(t, get(url+"?calendar_token="+oldToken), http.StatusNotFound)
			MakeRequest(t, get(url+"?calendar_token="+user2Token), http.StatusOK)
		}
		require.NoError(t, auth_model.DeleteCalendarToken(t.Context(), 2))
		for _, url := range feeds {
			MakeRequest(t, get(url+"?calendar_token="+user2Token), http.StatusNotFound)
		}
		user2Token = tokenOf(2)
	})

	t.Run("AC6 access is checked on every fetch", func(t *testing.T) {
		url := "/org3/repo3/issues.ics?calendar_token=" + user4Token
		MakeRequest(t, get(url), http.StatusOK)
		team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 2})
		user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
		require.NoError(t, org_service.RemoveTeamMember(t.Context(), team, user4))
		MakeRequest(t, get(url), http.StatusNotFound)

		require.NoError(t, org_service.AddTeamMember(t.Context(), team, user4))
		MakeRequest(t, get(url), http.StatusOK)
		org3 := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3})
		require.NoError(t, org_service.RemoveOrgUser(t.Context(), org3, user4))
		MakeRequest(t, get(url), http.StatusNotFound)

		repo2 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 2})
		url = "/user2/repo2/issues.ics?calendar_token=" + user4Token
		require.NoError(t, repo_service.AddOrUpdateCollaborator(t.Context(), repo2, user4, perm.AccessModeRead))
		MakeRequest(t, get(url), http.StatusOK)
		require.NoError(t, repo_service.DeleteCollaboration(t.Context(), repo2, user4))
		MakeRequest(t, get(url), http.StatusNotFound)
	})

	t.Run("a token opens nothing while its owner must set up the enforced 2FA or change their password", func(t *testing.T) {
		url := "/user2/repo2/issues.ics?calendar_token=" + user2Token
		MakeRequest(t, get(url), http.StatusOK)
		func() {
			defer test.MockVariableValue(&setting.TwoFactorAuthEnforced, true)()
			MakeRequest(t, get(url), http.StatusNotFound) // user2 has no 2FA
		}()
		user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
		user2.MustChangePassword = true
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user2, "must_change_password"))
		MakeRequest(t, get(url), http.StatusNotFound)
		user2.MustChangePassword = false
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user2, "must_change_password"))
		MakeRequest(t, get(url), http.StatusOK)
	})

	// must stay last: it deactivates user2
	t.Run("AC7 a deactivated or prohibited owner's token opens nothing", func(t *testing.T) {
		url := "/user2/repo2/issues.ics?calendar_token=" + user2Token
		MakeRequest(t, get(url), http.StatusOK)
		user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
		user2.IsActive = false
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user2, "is_active"))
		MakeRequest(t, get(url), http.StatusNotFound)
		user2.IsActive, user2.ProhibitLogin = true, true
		require.NoError(t, user_model.UpdateUserCols(t.Context(), user2, "is_active", "prohibit_login"))
		MakeRequest(t, get(url), http.StatusNotFound)
	})
}

// subscribeLinks returns where each "Subscribe (iCal)" button on the page links to
func subscribeLinks(t *testing.T, session *TestSession, page string) []string {
	t.Helper()
	resp := session.MakeRequest(t, NewRequest(t, "GET", page), http.StatusOK)
	var links []string
	NewHTMLParser(t, resp.Body).Find("a").Each(func(_ int, a *goquery.Selection) {
		if strings.TrimSpace(a.Text()) == "Subscribe (iCal)" {
			links = append(links, a.AttrOr("href", ""))
		}
	})
	return links
}

func TestCalendarTokenSubscribeButton(t *testing.T) {
	defer tests.PrepareTestEnv(t)()
	user2 := loginUser(t, "user2")
	const settingsLink = "/user/settings/applications#calendar-token"
	// private: user2/repo2 has no pull request unit, so the pull list is org3/repo3's, which links the issues feed (#100)
	privateFeeds := map[string]string{
		"/user2/repo2/milestones": "/user2/repo2/milestones.ics",
		"/user2/repo2/issues":     "/user2/repo2/issues.ics",
		"/org3/repo3/pulls":       "/org3/repo3/issues.ics",
	}

	t.Run("AC9 without a token, the button opens the Calendar Token section", func(t *testing.T) {
		for page := range privateFeeds {
			assert.Equal(t, []string{settingsLink}, subscribeLinks(t, user2, page), page)
		}
		resp := user2.MakeRequest(t, NewRequest(t, "GET", settingsLink), http.StatusOK)
		assert.Equal(t, 1, NewHTMLParser(t, resp.Body).Find("#calendar-token").Length())
	})

	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)

	t.Run("AC8 with a token, the button subscribes to the private feed", func(t *testing.T) {
		for page, feed := range privateFeeds {
			link := feed + "?calendar_token=" + token
			assert.Equal(t, []string{link}, subscribeLinks(t, user2, page), page)
			user2.MakeRequest(t, NewRequest(t, "GET", link), http.StatusOK)
		}
	})

	t.Run("AC8 signed-out visitors and public repositories, as today", func(t *testing.T) {
		MakeRequest(t, NewRequest(t, "GET", "/user2/repo2/issues"), http.StatusNotFound)
		assert.Equal(t, []string{"/user2/repo1/issues.ics"}, subscribeLinks(t, loginUser(t, "user4"), "/user2/repo1/issues"), "no token")
		assert.Equal(t, []string{"/user2/repo1/issues.ics"}, subscribeLinks(t, user2, "/user2/repo1/issues"))
		assert.Equal(t, []string{"/user2/repo1/milestones.ics"}, subscribeLinks(t, user2, "/user2/repo1/milestones"))
	})

	t.Run("Decision 4 a public repository its owner hides from signed-out visitors", func(t *testing.T) {
		user5Token, err := auth_model.GenerateCalendarToken(t.Context(), 5) // user5 is a member of privated_org
		require.NoError(t, err)
		MakeRequest(t, NewRequest(t, "GET", "/privated_org/public_repo_on_private_org/issues.ics"), http.StatusNotFound)
		link := "/privated_org/public_repo_on_private_org/issues.ics?calendar_token=" + user5Token
		assert.Equal(t, []string{link}, subscribeLinks(t, loginUser(t, "user5"), "/privated_org/public_repo_on_private_org/issues"))
	})

	t.Run("token can no longer be shown", func(t *testing.T) {
		defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()
		assert.Equal(t, []string{settingsLink}, subscribeLinks(t, user2, "/user2/repo2/issues"))
	})

	t.Run("AC11 feeds turned off", func(t *testing.T) {
		defer test.MockVariableValue(&setting.Other.EnableFeed, false)()
		user4 := loginUser(t, "user4") // no calendar token
		for page := range privateFeeds {
			assert.Empty(t, subscribeLinks(t, user2, page), page)
		}
		assert.Empty(t, subscribeLinks(t, user4, "/org3/repo3/issues"))
	})
}
