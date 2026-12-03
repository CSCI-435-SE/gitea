// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"net/http/httptest"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/reqctx"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalendarTokenVerify(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	tokenOf := func(uid int64) string {
		token, err := auth_model.GenerateCalendarToken(t.Context(), uid)
		require.NoError(t, err)
		return token
	}
	user2Token := tokenOf(2)
	inactiveToken := tokenOf(9)    // user9 is not active
	prohibitedToken := tokenOf(37) // user37 is prohibited from signing in

	cases := []struct {
		name  string
		query string
		uid   int64 // 0: no one is signed in
	}{
		{"owner's token", "?calendar_token=" + user2Token, 2},
		{"no token", "", 0},
		{"made-up token", "?calendar_token=0123456789abcdef0123456789abcdef01234567", 0},
		{"sent as an API token", "?token=" + user2Token, 0},
		{"owner deactivated", "?calendar_token=" + inactiveToken, 0},
		{"owner prohibited from signing in", "?calendar_token=" + prohibitedToken, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), "GET", "/user2/repo1/milestones.ics"+c.query, nil)
			u, err := (&CalendarToken{}).Verify(req, nil, nil, nil)
			require.NoError(t, err)
			if c.uid == 0 {
				assert.Nil(t, u)
			} else {
				require.NotNil(t, u)
				assert.Equal(t, c.uid, u.ID)
			}
		})
	}
}

func TestCalendarTokenAuthedMethod(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)

	group := NewGroup(&CalendarToken{}, &Session{})
	req := httptest.NewRequestWithContext(t.Context(), "GET", "/user2/repo2/issues.ics?calendar_token="+token, nil)
	data := reqctx.ContextData{}
	u, err := group.Verify(req, nil, data, nil)
	require.NoError(t, err)
	require.NotNil(t, u)
	assert.Equal(t, CalendarTokenMethodName, data["AuthedMethod"], "how the feed tells a calendar token sign-in apart")
}
