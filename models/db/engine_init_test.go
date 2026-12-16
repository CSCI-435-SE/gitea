// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package db_test

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"

	"gitea.dev/models/db"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm/contexts"
)

type countingHook struct{ calls atomic.Int64 }

func (h *countingHook) BeforeProcess(c *contexts.ContextHook) (context.Context, error) {
	h.calls.Add(1)
	return c.Ctx, nil
}

func (h *countingHook) AfterProcess(*contexts.ContextHook) error { return nil }

// #207 AC1: a registered hook is on the engine when InitEngine returns, once per engine however often it was registered
func TestInitEngineAddsRegisteredTestHooks(t *testing.T) {
	defer db.SetDefaultEngine(context.Background(), db.GetXORMEngineForTesting())
	defer db.ResetTestEngineHooks()
	defer test.MockVariableValue(&setting.Database.Type, setting.DatabaseTypeSQLite3)()
	defer test.MockVariableValue(&setting.Database.Path, filepath.Join(t.TempDir(), "hooks.db"))()

	hook := &countingHook{}
	db.RegisterTestEngineHook(hook)
	db.RegisterTestEngineHook(hook) // migration tests register before every engine they create

	for i := range 2 { // a second engine also gets the hook, still only once
		require.NoError(t, db.InitEngine(t.Context()))
		x := db.GetXORMEngineForTesting()
		before := hook.calls.Load()
		_, err := x.Exec("SELECT 1")
		require.NoError(t, err)
		assert.EqualValues(t, 1, hook.calls.Load()-before, "engine %d: the hook should run once for one query", i+1)
		require.NoError(t, x.Close())
	}
}
