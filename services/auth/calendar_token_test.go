// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"net/http/httptest"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/reqctx"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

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
	user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
	user4.MustChangePassword = true
	require.NoError(t, user_model.UpdateUserCols(t.Context(), user4, "must_change_password"))
	mustChangePasswordToken := tokenOf(4)
	totpToken := tokenOf(24)     // user24 has a TOTP passcode
	webAuthnToken := tokenOf(32) // user32 has a security key

	cases := []struct {
		name          string
		query         string
		twoFAEnforced bool
		uid           int64 // 0: no one is signed in
	}{
		{"owner's token", "?calendar_token=" + user2Token, false, 2},
		{"no token", "", false, 0},
		{"made-up token", "?calendar_token=0123456789abcdef0123456789abcdef01234567", false, 0},
		{"sent as an API token", "?token=" + user2Token, false, 0},
		{"owner deactivated", "?calendar_token=" + inactiveToken, false, 0},
		{"owner prohibited from signing in", "?calendar_token=" + prohibitedToken, false, 0},
		{"owner must change their password", "?calendar_token=" + mustChangePasswordToken, false, 0},
		{"owner without 2FA, which is enforced", "?calendar_token=" + user2Token, true, 0},
		{"owner with a TOTP passcode, 2FA enforced", "?calendar_token=" + totpToken, true, 24},
		{"owner with a security key, 2FA enforced", "?calendar_token=" + webAuthnToken, true, 32},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer test.MockVariableValue(&setting.TwoFactorAuthEnforced, c.twoFAEnforced)()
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
