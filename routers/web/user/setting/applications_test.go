// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package setting

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/util"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/contexttest"
	"gitea.dev/services/forms"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalendarTokenHandlers(t *testing.T) {
	unittest.PrepareTestEnv(t)

	// shown is what Settings → Applications shows user2: their token, and whether it can no longer be shown
	shown := func(t *testing.T) (string, bool) {
		ctx, _ := contexttest.MockContext(t, "user/settings/applications")
		contexttest.LoadUser(t, ctx, 2)
		Applications(ctx)
		require.Equal(t, http.StatusOK, ctx.Resp.WrittenStatus())
		token, _ := ctx.Data["CalendarToken"].(string)
		unreadable, _ := ctx.Data["CalendarTokenUnreadable"].(bool)
		return token, unreadable
	}
	// post runs a Calendar Token button's handler as user2 and returns the message it flashed
	post := func(t *testing.T, handler func(*context.Context)) string {
		ctx, resp := contexttest.MockContext(t, "POST /user/settings/applications/calendar_token")
		contexttest.LoadUser(t, ctx, 2)
		handler(ctx)
		require.Equal(t, http.StatusOK, ctx.Resp.WrittenStatus())
		assert.JSONEq(t, `{"redirect": "/user/settings/applications"}`, resp.Body.String(), "back to the top of the page, where the message shows")
		return ctx.Flash.SuccessMsg
	}
	owner := func(token string) error {
		_, err := auth_model.GetUserIDByCalendarToken(t.Context(), token)
		return err
	}
	// haveToken lets a subtest run alone; run in order, AC1 has already created the token
	haveToken := func(t *testing.T) string {
		if token, _ := shown(t); token != "" {
			return token
		}
		post(t, GenerateCalendarToken)
		token, _ := shown(t)
		require.NotEmpty(t, token)
		return token
	}

	t.Run("AC1 create, then shown on every visit", func(t *testing.T) {
		token, _ := shown(t)
		assert.Empty(t, token, "no token before one is created")

		assert.Contains(t, post(t, GenerateCalendarToken), "settings.calendar_token_generate_success")
		token, _ = shown(t)
		require.NotEmpty(t, token)
		require.NoError(t, owner(token), "the shown token is the one that works")
		again, _ := shown(t)
		assert.Equal(t, token, again)
	})

	t.Run("#102 AC10 the personal deadline feed's URL is shown with the token", func(t *testing.T) {
		token := haveToken(t)
		ctx, _ := contexttest.MockContext(t, "user/settings/applications")
		contexttest.LoadUser(t, ctx, 2)
		Applications(ctx)
		require.Equal(t, http.StatusOK, ctx.Resp.WrittenStatus())
		assert.Equal(t, setting.AppURL+"user2/-/deadlines.ics?calendar_token="+token, ctx.Data["CalendarDeadlinesLink"])
	})

	t.Run("AC1 still shown when the access token form comes back with an error", func(t *testing.T) {
		token := haveToken(t)
		ctx, _ := contexttest.MockContext(t, "POST /user/settings/applications")
		contexttest.LoadUser(t, ctx, 2)
		web.SetForm(ctx, &forms.NewAccessTokenForm{Name: "no permission selected"})
		ApplicationsPost(ctx)
		require.Equal(t, http.StatusOK, ctx.Resp.WrittenStatus())
		assert.Contains(t, ctx.Flash.ErrorMsg, "settings.at_least_one_permission", "the page is shown again with the form's error")
		assert.Equal(t, token, ctx.Data["CalendarToken"])
	})

	t.Run("AC2 Regenerate", func(t *testing.T) {
		oldToken := haveToken(t)
		assert.Contains(t, post(t, GenerateCalendarToken), "settings.calendar_token_generate_success")
		newToken, _ := shown(t)
		assert.NotEqual(t, oldToken, newToken)
		assert.ErrorIs(t, owner(oldToken), util.ErrNotExist)
	})

	t.Run("token can no longer be shown", func(t *testing.T) {
		haveToken(t)
		defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()
		token, unreadable := shown(t)
		assert.Empty(t, token)
		assert.True(t, unreadable)
	})

	t.Run("AC2 Delete", func(t *testing.T) {
		oldToken := haveToken(t)
		assert.Contains(t, post(t, DeleteCalendarToken), "settings.calendar_token_delete_success")
		token, unreadable := shown(t)
		assert.Empty(t, token)
		assert.False(t, unreadable)
		assert.ErrorIs(t, owner(oldToken), util.ErrNotExist)
	})

	t.Run("AC11 feeds turned off", func(t *testing.T) {
		haveToken(t)
		defer test.MockVariableValue(&setting.Other.EnableFeed, false)()
		ctx, _ := contexttest.MockContext(t, "user/settings/applications")
		contexttest.LoadUser(t, ctx, 2)
		Applications(ctx)
		assert.Equal(t, false, ctx.Data["EnableFeed"])
		assert.Nil(t, ctx.Data["CalendarToken"], "no section, so nothing to show")
	})
}
