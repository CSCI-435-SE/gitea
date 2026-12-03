// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"errors"
	"net/http"

	auth_model "gitea.dev/models/auth"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/log"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/util"
)

var _ Method = &CalendarToken{}

const (
	CalendarTokenMethodName = "calendar_token"
	CalendarTokenParam      = "calendar_token" // not "token", which is read as an API token
)

// CalendarToken signs in calendar apps by the calendar token in a feed's URL
type CalendarToken struct{}

// Name represents the name of auth method
func (c *CalendarToken) Name() string {
	return CalendarTokenMethodName
}

// Verify returns no user, rather than an error, for an unknown token or an owner who can't sign in, must change
// their password or lacks enforced 2FA, so the feed answers as it does without a token instead of with a 401 or a web page
func (c *CalendarToken) Verify(req *http.Request, _ http.ResponseWriter, _ DataStore, _ SessionStore) (*user_model.User, error) {
	token := req.URL.Query().Get(CalendarTokenParam)
	if token == "" {
		return nil, nil //nolint:nilnil // the auth method is not applicable
	}
	uid, err := auth_model.GetUserIDByCalendarToken(req.Context(), token)
	if errors.Is(err, util.ErrNotExist) {
		return nil, nil //nolint:nilnil // the auth method is not applicable
	} else if err != nil {
		return nil, err
	}
	u, err := user_model.GetUserByID(req.Context(), uid)
	if err != nil {
		return nil, err
	}
	if !u.IsActive || u.ProhibitLogin || u.MustChangePassword {
		log.Trace("CalendarToken: user[%d] cannot sign in", u.ID)
		return nil, nil //nolint:nilnil // the auth method is not applicable
	}
	if setting.TwoFactorAuthEnforced { // checked here as the API does: web pages read it from the browser session, which a token request lacks
		has, err := auth_model.HasTwoFactorOrWebAuthn(req.Context(), u.ID)
		if err != nil {
			return nil, err
		}
		if !has {
			log.Trace("CalendarToken: user[%d] has not enrolled in the enforced 2FA", u.ID)
			return nil, nil //nolint:nilnil // the auth method is not applicable
		}
	}
	return u, nil
}
