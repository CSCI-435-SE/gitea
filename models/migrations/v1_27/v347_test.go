// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v1_27

import (
	"testing"

	"gitea.dev/models/migrations/migrationtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_AddCalendarTokenTable(t *testing.T) {
	x, deferable := migrationtest.PrepareTestEnv(t, 0)
	defer deferable()
	if x == nil || t.Failed() {
		return
	}

	require.NoError(t, AddCalendarTokenTable(x))

	table := migrationtest.LoadTableSchemasMap(t, x)["calendar_token"]
	require.NotNil(t, table)
	assert.ElementsMatch(t, []string{"id", "uid", "token_hash", "token_encrypted", "created_unix"}, table.ColumnsSeq())

	indexes, err := x.Dialect().GetIndexes(x.DB(), t.Context(), "calendar_token")
	require.NoError(t, err)
	assert.True(t, hasIndexWithColumns(indexes, []string{"uid"}, true))        // one token per user
	assert.True(t, hasIndexWithColumns(indexes, []string{"token_hash"}, true)) // a token finds one owner
}
