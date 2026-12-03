// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package feed

import (
	"net/http"
	"net/http/httptest"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/optional"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	auth_service "gitea.dev/services/auth"
	"gitea.dev/services/context"
	"gitea.dev/services/contexttest"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseICalState(t *testing.T) {
	assert.Equal(t, optional.Some(false), parseICalState(""))
	assert.Equal(t, optional.Some(false), parseICalState("open"))
	assert.Equal(t, optional.Some(true), parseICalState("closed"))
	assert.Equal(t, optional.None[bool](), parseICalState("all"))
	assert.Equal(t, optional.Some(false), parseICalState("bogus")) // unknown values fall back to the default
}

func TestICalIsPull(t *testing.T) {
	assert.Equal(t, optional.None[bool](), icalIsPull(true, true))
	assert.Equal(t, optional.Some(true), icalIsPull(false, true))
	assert.Equal(t, optional.Some(false), icalIsPull(true, false))
}

// mockRepoRequest is a request on a repository's page or feed; authedMethod is how the auth middleware signed doerID in
func mockRepoRequest(t *testing.T, path string, doerID int64, authedMethod string, repoID int64) (*context.Context, *httptest.ResponseRecorder) {
	ctx, resp := contexttest.MockContext(t, path)
	if doerID != 0 {
		contexttest.LoadUser(t, ctx, doerID)
		ctx.Data["AuthedMethod"] = authedMethod
	}
	contexttest.LoadRepo(t, ctx, repoID)
	return ctx, resp
}

func TestReadableICalPermission(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	cases := []struct {
		name         string
		query        string
		doerID       int64
		authedMethod string
		repoID       int64
		readable     bool
	}{
		{"AC3 the token's owner, private repository", "?calendar_token=valid", 2, auth_service.CalendarTokenMethodName, 2, true},
		{"AC6 a token whose owner can't read the repository", "?calendar_token=valid", 5, auth_service.CalendarTokenMethodName, 2, false},
		{"AC2 a regenerated, deleted or made-up token, public repository", "?calendar_token=dead", 0, "", 1, false},
		{"AC5 a signed-in browser session, private repository", "", 2, "session", 2, false},
		{"AC10 no token, public repository", "", 0, "", 1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, resp := mockRepoRequest(t, "/repo/issues.ics"+c.query, c.doerID, c.authedMethod, c.repoID)
			_, ok := readableICalPermission(ctx, true)
			assert.Equal(t, c.readable, ok)
			if !c.readable {
				assert.Equal(t, http.StatusNotFound, resp.Code)
			}
		})
	}
}

func TestWriteICalCacheControl(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	ctx, resp := mockRepoRequest(t, "/user2/repo1/issues.ics?calendar_token=valid", 2, auth_service.CalendarTokenMethodName, 1)
	writeICal(ctx, ics.NewCalendar())
	assert.Equal(t, "private, max-age=300", resp.Header().Get("Cache-Control"), "AC3: the token owner's view")

	ctx, resp = mockRepoRequest(t, "/user2/repo1/issues.ics", 0, "", 1)
	writeICal(ctx, ics.NewCalendar())
	assert.Equal(t, "public, max-age=300", resp.Header().Get("Cache-Control"), "AC10: without a token, as before")
}

func TestSetRepoICalFeedLink(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	user2Token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	const settingsLink = "/user/settings/applications#calendar-token"

	link := func(t *testing.T, doerID, repoID int64) any {
		ctx, _ := mockRepoRequest(t, "/repo/issues", doerID, "session", repoID)
		SetRepoICalFeedLink(ctx, "issues.ics", true)
		require.False(t, ctx.Written())
		return ctx.Data["ICalFeedLink"]
	}

	t.Run("AC8 the token's owner on a private repository", func(t *testing.T) {
		assert.Equal(t, "/user2/repo2/issues.ics?calendar_token="+user2Token, link(t, 2, 2))
	})
	t.Run("AC8 a public repository links the feed without a token", func(t *testing.T) {
		assert.Equal(t, "/user2/repo1/issues.ics", link(t, 2, 1))
	})
	t.Run("AC8 signed out on a private repository", func(t *testing.T) {
		assert.Nil(t, link(t, 0, 2))
	})
	t.Run("AC9 without a token", func(t *testing.T) {
		assert.Equal(t, settingsLink, link(t, 4, 3)) // user4 reads org3/repo3 through team 2 and has no token
	})
	t.Run("token can no longer be shown", func(t *testing.T) {
		defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()
		assert.Equal(t, settingsLink, link(t, 2, 2))
	})
	t.Run("AC11 feeds turned off", func(t *testing.T) {
		defer test.MockVariableValue(&setting.Other.EnableFeed, false)()
		assert.Nil(t, link(t, 2, 2))
	})
}
