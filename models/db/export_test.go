// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package db

// ResetTestEngineHooks lets a test undo RegisterTestEngineHook
func ResetTestEngineHooks() {
	testEngineHooks.mu.Lock()
	defer testEngineHooks.mu.Unlock()
	testEngineHooks.hooks = nil
}
