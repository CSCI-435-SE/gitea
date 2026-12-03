// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/session"
	auth_service "gitea.dev/services/auth"
	"gitea.dev/services/context"
	"gitea.dev/services/contexttest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebAuthCalendarToken(t *testing.T) {
	unittest.PrepareTestEnv(t)
	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	webAuth := newWebAuthMiddleware()

	// signIn runs the web auth middleware for a request carrying user2's calendar token
	signIn := func(t *testing.T, path string, routeAcceptsToken bool) *context.Context {
		ctx, _ := contexttest.MockContext(t, path+"?calendar_token="+token, contexttest.MockContextOption{SessionStore: session.NewMockMemStore("calendar")})
		if routeAcceptsToken { // what a route listing webAuth.AllowCalendarToken runs before its handler
			webAuth.AllowCalendarToken(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(ctx.Resp, ctx.Req)
		}
		webAuth.MiddlewareHandler(ctx)
		require.False(t, ctx.Written())
		return ctx
	}

	t.Run("AC3 a feed route signs in the token's owner", func(t *testing.T) {
		ctx := signIn(t, "/user2/repo2/issues.ics", true)
		require.NotNil(t, ctx.Doer)
		assert.EqualValues(t, 2, ctx.Doer.ID)
		assert.Equal(t, auth_service.CalendarTokenMethodName, ctx.Data["AuthedMethod"])
	})

	t.Run("AC4 any other route ignores the token", func(t *testing.T) {
		ctx := signIn(t, "/user2/repo2", false)
		assert.Nil(t, ctx.Doer)
	})
}
