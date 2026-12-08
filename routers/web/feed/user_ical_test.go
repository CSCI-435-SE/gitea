// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package feed

import (
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/modules/timeutil"

	"github.com/stretchr/testify/assert"
)

func TestSortByClosestDeadline(t *testing.T) {
	const now = timeutil.TimeStamp(1_000_000)
	issues := issues_model.IssueList{
		{ID: 5, DeadlineUnix: now + 300},
		{ID: 4, DeadlineUnix: now - 100}, // overdue counts by distance too
		{ID: 3, DeadlineUnix: now + 100}, // ties with ID 4: the lower ID first, as the query orders them
		{ID: 1, DeadlineUnix: now + 200},
	}
	sortByClosestDeadline(issues, now)
	ids := make([]int64, 0, len(issues))
	for _, issue := range issues {
		ids = append(ids, issue.ID)
	}
	assert.Equal(t, []int64{3, 4, 1, 5}, ids)
}
