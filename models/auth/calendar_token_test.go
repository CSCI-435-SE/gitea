// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalendarTokenShownAgain(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	_, err := auth_model.GetCalendarToken(t.Context(), 2)
	assert.ErrorIs(t, err, util.ErrNotExist)

	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	shown, err := auth_model.GetCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	assert.Equal(t, token, shown)
	uid, err := auth_model.GetUserIDByCalendarToken(t.Context(), token)
	require.NoError(t, err)
	assert.EqualValues(t, 2, uid)
}

func TestCalendarTokenRegenerate(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	oldToken, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	otherUsersToken, err := auth_model.GenerateCalendarToken(t.Context(), 4)
	require.NoError(t, err)
	newToken, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	assert.NotEqual(t, oldToken, newToken)

	_, err = auth_model.GetUserIDByCalendarToken(t.Context(), oldToken)
	assert.ErrorIs(t, err, util.ErrNotExist)
	shown, err := auth_model.GetCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	assert.Equal(t, newToken, shown)
	uid, err := auth_model.GetUserIDByCalendarToken(t.Context(), otherUsersToken)
	require.NoError(t, err)
	assert.EqualValues(t, 4, uid)
}

func TestCalendarTokenDelete(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	require.NoError(t, auth_model.DeleteCalendarToken(t.Context(), 2))

	_, err = auth_model.GetCalendarToken(t.Context(), 2)
	assert.ErrorIs(t, err, util.ErrNotExist)
	_, err = auth_model.GetUserIDByCalendarToken(t.Context(), token)
	assert.ErrorIs(t, err, util.ErrNotExist)
}

func TestCalendarTokenMadeUp(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	_, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	for _, token := range []string{"0123456789abcdef0123456789abcdef01234567", ""} {
		_, err = auth_model.GetUserIDByCalendarToken(t.Context(), token)
		assert.ErrorIs(t, err, util.ErrNotExist)
	}
}

func TestCalendarTokenNotStoredAsIs(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	row := unittest.AssertExistsAndLoadBean(t, &auth_model.CalendarToken{UID: 2})
	assert.NotContains(t, row.TokenHash, token)
	assert.NotContains(t, row.TokenEncrypted, token)
	hash := sha256.Sum256([]byte(token)) // one-way and unsalted, as remember-me tokens are (services/auth/auth_token.go)
	assert.Equal(t, hex.EncodeToString(hash[:]), row.TokenHash)
}

func TestCalendarTokenSecretKeyChanged(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	token, err := auth_model.GenerateCalendarToken(t.Context(), 2)
	require.NoError(t, err)
	defer test.MockVariableValue(&setting.SecretKey, setting.SecretKey+"-changed")()

	_, err = auth_model.GetCalendarToken(t.Context(), 2)
	assert.ErrorIs(t, err, auth_model.ErrCalendarTokenUnreadable)
	uid, err := auth_model.GetUserIDByCalendarToken(t.Context(), token)
	require.NoError(t, err)
	assert.EqualValues(t, 2, uid)
}
