// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"
	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPullReviewCommentDuringPushSync covers #195 AC2: the push sync marks a PR's reviews as stale while a reviewer posts a comment
func TestPullReviewCommentDuringPushSync(t *testing.T) {
	if !setting.Database.Type.IsMSSQL() {
		t.Skip("the deadlock, the lock hint and the blocked check are specific to MSSQL, see https://github.com/CSCI-435-SE/gitea/issues/195")
	}
	defer tests.PrepareTestEnv(t)()

	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 2}) // user2/repo1#3
	session := loginUser(t, "user4")

	for _, tc := range []struct {
		name      string
		olderType issues_model.ReviewType
	}{
		{"no open review request", issues_model.ReviewTypeComment},
		{"requested before the review", issues_model.ReviewTypeRequest},
	} {
		t.Run("AC2 "+tc.name, func(t *testing.T) {
			older := &issues_model.Review{Type: tc.olderType, ReviewerID: 4, IssueID: pr.IssueID}
			require.NoError(t, db.Insert(t.Context(), older))

			commentStatus := make(chan int, 1)
			syncErr := db.WithTx(t.Context(), func(ctx context.Context) error {
				// in a deadlock, cancel the comment and not the sync, as in the CI failure
				_, err := db.Exec(ctx, "SET DEADLOCK_PRIORITY HIGH")
				require.NoError(t, err)
				// the sync locks the older row first, an update lock still lets the comment's plain reads through
				_, err = db.Exec(ctx, "SELECT id FROM review WITH (UPDLOCK, ROWLOCK) WHERE id=?", older.ID)
				require.NoError(t, err)

				go func() {
					req := NewRequestWithValues(t, "POST", "/user2/repo1/pulls/3/files/reviews/comments", map[string]string{
						"origin": "diff", "content": "posted during the sync", "side": "proposed", "line": "1", "path": "README.md", "single_review": "true",
					})
					commentStatus <- session.MakeRequest(t, req, NoExpectedStatus).Code
				}()

				// without this the sync could finish first and the test would pass without any overlap
				require.Eventually(t, func() bool {
					var blocked int64
					_, err := db.GetEngine(ctx).SQL("SELECT COUNT(*) FROM sys.dm_exec_requests WHERE blocking_session_id=@@SPID").Get(&blocked)
					return err == nil && blocked > 0
				}, 10*time.Second, 10*time.Millisecond, "the comment was never blocked by the sync")

				return issues_model.MarkReviewsAsStale(ctx, pr.IssueID)
			})
			assert.NoError(t, syncErr)
			assert.Equal(t, http.StatusOK, <-commentStatus)
		})
	}
}
