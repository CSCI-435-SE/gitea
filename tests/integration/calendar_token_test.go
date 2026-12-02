// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"strings"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/util"
	"gitea.dev/tests"

	"github.com/PuerkitoBio/goquery"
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
