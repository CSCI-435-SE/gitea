// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package unittest_test

import (
	"testing"

	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCountQueries(t *testing.T) {
	prepareTestFixturesLoaders(t)
	engine := unittest.GetXORMEngine()

	ctx, queries := unittest.CountQueries(t.Context())
	for range 2 {
		_, err := engine.Context(ctx).Exec("SELECT 1")
		require.NoError(t, err)
	}
	_, err := engine.Context(t.Context()).Exec("SELECT 1") // an unmarked context isn't counted
	require.NoError(t, err)
	assert.EqualValues(t, 2, queries.Load())

	// a second counter starts at zero and doesn't add to the first
	ctx2, queries2 := unittest.CountQueries(t.Context())
	_, err = engine.Context(ctx2).Exec("SELECT 1")
	require.NoError(t, err)
	assert.EqualValues(t, 1, queries2.Load())
	assert.EqualValues(t, 2, queries.Load())
}
