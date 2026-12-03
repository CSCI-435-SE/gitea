// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"gitea.dev/models/db"
	"gitea.dev/modules/secret"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/util"

	"xorm.io/builder"
)

// ErrCalendarTokenNotExist means the user has no calendar token, or no user has the given one
var ErrCalendarTokenNotExist = util.NewNotExistErrorf("calendar token does not exist")

// ErrCalendarTokenUnreadable means the user's token still works but can't be shown, e.g. after SECRET_KEY changed
var ErrCalendarTokenUnreadable = errors.New("calendar token cannot be decrypted")

// CalendarToken lets calendar apps fetch a user's .ics feeds without signing in; one per user
type CalendarToken struct {
	ID             int64              `xorm:"pk autoincr"`
	UID            int64              `xorm:"UNIQUE"`
	TokenHash      string             `xorm:"UNIQUE"` // finds the token on every feed fetch
	TokenEncrypted string             `xorm:"TEXT"`   // with SECRET_KEY, so the settings page can show it again
	CreatedUnix    timeutil.TimeStamp `xorm:"created"`
}

func init() {
	db.RegisterModel(new(CalendarToken))
}

// hashCalendarToken needs no salt: the token is random, as for remember-me tokens
func hashCalendarToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// GenerateCalendarToken gives the user a new calendar token, replacing their old one, and returns it
func GenerateCalendarToken(ctx context.Context, uid int64) (string, error) {
	token := hex.EncodeToString(util.CryptoRandomBytes(20))
	encrypted, err := secret.EncryptSecret(setting.SecretKey, token)
	if err != nil {
		return "", err
	}
	err = db.WithTx(ctx, func(ctx context.Context) error {
		if err := DeleteCalendarToken(ctx, uid); err != nil {
			return err
		}
		return db.Insert(ctx, &CalendarToken{UID: uid, TokenHash: hashCalendarToken(token), TokenEncrypted: encrypted})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// GetCalendarToken returns the user's calendar token, so it can be shown again
func GetCalendarToken(ctx context.Context, uid int64) (string, error) {
	t, has, err := db.Get[CalendarToken](ctx, builder.Eq{"uid": uid})
	if err != nil {
		return "", err
	}
	if !has {
		return "", ErrCalendarTokenNotExist
	}
	token, err := secret.DecryptSecret(setting.SecretKey, t.TokenEncrypted)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCalendarTokenUnreadable, err)
	}
	return token, nil
}

// GetUserIDByCalendarToken returns the ID of the user who owns the calendar token
func GetUserIDByCalendarToken(ctx context.Context, token string) (int64, error) {
	t, has, err := db.Get[CalendarToken](ctx, builder.Eq{"token_hash": hashCalendarToken(token)})
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, ErrCalendarTokenNotExist
	}
	return t.UID, nil
}

// DeleteCalendarToken removes the user's calendar token, if they have one
func DeleteCalendarToken(ctx context.Context, uid int64) error {
	_, err := db.GetEngine(ctx).Where(builder.Eq{"uid": uid}).Delete(new(CalendarToken))
	return err
}
