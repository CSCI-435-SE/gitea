// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package unittest

import (
	"context"
	"sync"
	"sync/atomic"

	"xorm.io/xorm/contexts"
)

type queryCounterKey struct{}

type queryCounterHook struct{}

func (queryCounterHook) BeforeProcess(c *contexts.ContextHook) (context.Context, error) {
	if n, ok := c.Ctx.Value(queryCounterKey{}).(*atomic.Int64); ok {
		n.Add(1)
	}
	return c.Ctx, nil
}

func (queryCounterHook) AfterProcess(*contexts.ContextHook) error { return nil }

var addQueryCounterHook sync.Once

// CountQueries returns a context whose SQL statements are counted in the returned counter, so a test can show
// that a loader's query count doesn't grow with its input (#214)
func CountQueries(ctx context.Context) (context.Context, *atomic.Int64) {
	addQueryCounterHook.Do(func() { GetXORMEngine().AddHook(queryCounterHook{}) }) // xorm can't remove a hook; it only counts marked contexts
	n := new(atomic.Int64)
	return context.WithValue(ctx, queryCounterKey{}, n), n
}
