// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/git"
	api "gitea.dev/modules/structs"
	"gitea.dev/modules/web"
	"gitea.dev/services/contexttest"
	pull_service "gitea.dev/services/pull"
	files_service "gitea.dev/services/repository/files"

	"github.com/stretchr/testify/assert"
)

// Each refusal's status comes from #160's revised spec: 403 stop, 409 refetch and retry, 422 nothing to apply.
func TestApplyPullReviewSuggestionError(t *testing.T) {
	at := func(err error) error {
		return files_service.ErrSuggestionAt{Comment: &issues_model.Comment{ID: 42}, Err: err}
	}
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"AC3a cannot push", files_service.ErrSuggestionPermission, http.StatusForbidden},
		{"decision 2 protected branch", files_service.ErrSuggestionProtectedBranch{Branch: "main"}, http.StatusForbidden},
		{"decision 2 signed commits required", files_service.ErrUserCannotCommit{UserName: "user2"}, http.StatusForbidden},
		{"decision 2 protected file", pull_service.ErrFilePathProtected{Path: "README.md"}, http.StatusForbidden},
		{"decision 2 pre-receive hook", &git.ErrPushRejected{Message: "rejected by policy"}, http.StatusForbidden},
		{"AC3b outdated", files_service.ErrSuggestionOutdated, http.StatusConflict},
		{"AC3c stale head_sha", files_service.ErrSuggestionHeadMoved, http.StatusConflict},
		{"AC3c pushed to between check and commit", &git.ErrPushOutOfDate{}, http.StatusConflict},
		{"AC3d closed pull request", files_service.ErrSuggestionPullClosed, http.StatusConflict},
		{"already applied (#157)", files_service.ErrSuggestionAlreadyApplied, http.StatusConflict},
		{"AC3e no single-line suggestion", files_service.ErrSuggestionNotApplicable, http.StatusUnprocessableEntity},
		{"decision 2 no change", files_service.ErrSuggestionNoChange, http.StatusUnprocessableEntity},
		{"a wrapped refusal keeps its status", fmt.Errorf("apply: %w", files_service.ErrSuggestionOutdated), http.StatusConflict},
		{"anything else is a server error", errors.New("disk full"), http.StatusInternalServerError},
		{"#203 AC4 empty batch", files_service.ErrSuggestionBatchEmpty, http.StatusUnprocessableEntity},
		{"#203 AC4 too many", files_service.ErrSuggestionBatchTooLarge, http.StatusUnprocessableEntity},
		{"#203 AC4 the same ID twice", files_service.ErrSuggestionBatchDuplicate, http.StatusUnprocessableEntity},
		{"#203 AC4 overlap", files_service.ErrSuggestionsOverlap{First: &issues_model.Comment{ID: 1}, Second: &issues_model.Comment{ID: 2}}, http.StatusUnprocessableEntity},
		{"#203 AC6 outdated in a batch", at(files_service.ErrSuggestionOutdated), http.StatusConflict},
		{"#203 AC6 already applied in a batch", at(files_service.ErrSuggestionAlreadyApplied), http.StatusConflict},
		{"#203 AC6 nothing to apply in a batch", at(files_service.ErrSuggestionNotApplicable), http.StatusUnprocessableEntity},
		{"#203 AC6 no change in a batch", at(files_service.ErrSuggestionNoChange), http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, resp := contexttest.MockAPIContext(t, "POST /api/v1/repos/user2/repo1/pulls/comments/1/suggestion/apply")
			applyPullReviewSuggestionError(ctx, c.err)
			assert.Equal(t, c.status, resp.Code)
		})
	}

	message := func(t *testing.T, err error) string {
		ctx, resp := contexttest.MockAPIContext(t, "POST /api/v1/repos/user2/repo1/pulls/1/suggestions/apply")
		applyPullReviewSuggestionError(ctx, err)
		return resp.Body.String()
	}

	t.Run("#203 AC11 the single endpoint's message no longer says single-line", func(t *testing.T) {
		assert.Contains(t, message(t, files_service.ErrSuggestionNotApplicable), `"the comment has no suggestion to apply"`)
	})

	t.Run("#203 AC4 an overlap names both comments", func(t *testing.T) {
		body := message(t, files_service.ErrSuggestionsOverlap{First: &issues_model.Comment{ID: 7}, Second: &issues_model.Comment{ID: 9}})
		assert.Contains(t, body, "7")
		assert.Contains(t, body, "9")
	})

	t.Run("#203 AC6 a batch refusal names its comment", func(t *testing.T) {
		for _, err := range []error{files_service.ErrSuggestionOutdated, files_service.ErrSuggestionAlreadyApplied, files_service.ErrSuggestionNotApplicable, files_service.ErrSuggestionNoChange} {
			assert.Contains(t, message(t, at(err)), "comment 42", err.Error())
		}
	})

	t.Run("decision 2 a pre-receive hook's message reaches the client", func(t *testing.T) {
		ctx, resp := contexttest.MockAPIContext(t, "POST /api/v1/repos/user2/repo1/pulls/comments/1/suggestion/apply")
		applyPullReviewSuggestionError(ctx, &git.ErrPushRejected{Message: "rejected by policy"})
		assert.Contains(t, resp.Body.String(), "rejected by policy")
	})
}

// #203: the batch handler's refusals before and around the service, on fixture repo1's pull request #2. The
// success path needs a push and is in tests/integration (TestAPIPullReviewApplySuggestions).
func TestApplyPullReviewSuggestions(t *testing.T) {
	unittest.PrepareTestEnv(t)

	tooMany := make([]int64, files_service.MaxSuggestionBatch+1)
	for i := range tooMany {
		tooMany[i] = 5
	}
	cases := []struct {
		name     string
		index    int64
		ids      []int64
		status   int
		contains string
	}{
		{"AC4 more than 50 IDs", 2, tooMany, http.StatusUnprocessableEntity, "more than 50"},
		{"a pull request that doesn't exist", 999, []int64{5}, http.StatusNotFound, ""},
		{"AC5 an unknown ID", 2, []int64{5, 999999}, http.StatusNotFound, "comment 999999"},
		{"AC5 another pull request's comment", 2, []int64{5, 7}, http.StatusNotFound, "comment 7"},
		{"AC5 someone else's pending review", 2, []int64{4}, http.StatusNotFound, "comment 4"},                   // user1's pending review 4
		{"AC6 nothing to apply names the comment", 2, []int64{5}, http.StatusUnprocessableEntity, "(comment 5)"}, // an old-side comment with no suggestion
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, resp := contexttest.MockAPIContext(t, "POST /api/v1/repos/user2/repo1/pulls/2/suggestions/apply")
			contexttest.LoadUser(t, ctx, 2)
			contexttest.LoadRepo(t, ctx, 1)
			ctx.SetPathParam("index", strconv.FormatInt(c.index, 10))
			web.SetForm(ctx, &api.ApplyPullReviewSuggestionsOptions{CommentIDs: c.ids, HeadSHA: "0000000000000000000000000000000000000000"})
			ApplyPullReviewSuggestions(ctx)
			assert.Equal(t, c.status, resp.Code)
			assert.Contains(t, resp.Body.String(), c.contains)
		})
	}
}
