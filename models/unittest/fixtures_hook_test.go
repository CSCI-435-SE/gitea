// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package unittest

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"xorm.io/xorm/contexts"
)

type recordingLoader struct{ changed []string }

func (l *recordingLoader) Load() error { return nil }

func (l *recordingLoader) MarkTableChanged(tableName string) {
	l.changed = append(l.changed, tableName)
}

// #207 AC1: migrations write before InitFixtures builds a loader, so the hook must let those writes through
func TestFixturesHookWithoutLoader(t *testing.T) {
	saved := fixturesLoader.Load()
	defer fixturesLoader.Store(saved)
	fixturesLoader.Store(nil)

	for _, sql := range []string{
		"INSERT INTO `version` (id, version) VALUES (1, 330)",
		"EXEC sp_some_migration_helper", // would panic as unrecognized SQL if the hook parsed it
	} {
		assert.NotPanics(t, func() {
			_, err := fixturesHook.BeforeProcess(contexts.NewContextHook(t.Context(), sql, nil))
			assert.NoError(t, err)
		}, sql)
	}
}

// once InitFixtures has set the loader, the hook still marks the tables a write changes
func TestFixturesHookWithLoader(t *testing.T) {
	saved := fixturesLoader.Load()
	defer fixturesLoader.Store(saved)
	rec := &recordingLoader{}
	var loader FixturesLoader = rec
	fixturesLoader.Store(&loader)

	_, err := fixturesHook.BeforeProcess(contexts.NewContextHook(t.Context(), "UPDATE `user` SET name = ? WHERE id = ?", nil))
	assert.NoError(t, err)
	assert.Equal(t, []string{"user"}, rec.changed)
}
