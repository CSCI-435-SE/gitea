// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v1_27

import (
	"gitea.dev/models/db"
	"gitea.dev/modules/timeutil"
)

func AddCalendarTokenTable(x db.EngineMigration) error {
	type CalendarToken struct {
		ID             int64              `xorm:"pk autoincr"`
		UID            int64              `xorm:"UNIQUE"`
		TokenHash      string             `xorm:"UNIQUE"`
		TokenEncrypted string             `xorm:"TEXT"`
		CreatedUnix    timeutil.TimeStamp `xorm:"created"`
	}

	return x.Sync(new(CalendarToken))
}
