// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package timeutil

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Only fails under -race: test-unit runs with it, so CI catches a regression.
func TestMockConcurrentAccess(t *testing.T) {
	defer MockUnset()
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 1000 {
			MockSet(time.Unix(1700000000, 0))
			MockUnset()
		}
	})
	for range 1000 {
		TimeStampNow()
	}
	wg.Wait()
}

func TestMockSetUnset(t *testing.T) {
	mocked := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	defer MockSet(mocked)()
	assert.Equal(t, TimeStamp(1709294400), TimeStampNow())

	MockUnset()
	before := time.Now().Unix()
	now := int64(TimeStampNow())
	after := time.Now().Unix()
	assert.GreaterOrEqual(t, now, before)
	assert.LessOrEqual(t, now, after)
}
