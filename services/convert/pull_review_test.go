// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package convert

import (
	"testing"
	"time"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/timeutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ToPullReview(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	review := unittest.AssertExistsAndLoadBean(t, &issues_model.Review{ID: 6})
	assert.Equal(t, reviewer.ID, review.ReviewerID)
	assert.Equal(t, issues_model.ReviewTypePending, review.Type)

	reviewList := []*issues_model.Review{review}

	t.Run("Anonymous User", func(t *testing.T) {
		prList, err := ToPullReviewList(t.Context(), reviewList, nil)
		assert.NoError(t, err)
		assert.Empty(t, prList)
	})

	t.Run("Reviewer Himself", func(t *testing.T) {
		prList, err := ToPullReviewList(t.Context(), reviewList, reviewer)
		assert.NoError(t, err)
		assert.Len(t, prList, 1)
	})

	t.Run("Other User", func(t *testing.T) {
		user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
		prList, err := ToPullReviewList(t.Context(), reviewList, user4)
		assert.NoError(t, err)
		assert.Empty(t, prList)
	})

	t.Run("Admin User", func(t *testing.T) {
		adminUser := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})
		prList, err := ToPullReviewList(t.Context(), reviewList, adminUser)
		assert.NoError(t, err)
		assert.Len(t, prList, 1)
	})
}

// #203 AC8, AC9: a review comment carries who applied its suggestion, in which commit and when
func TestToPullReviewCommentSuggestionApplied(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	load := func(t *testing.T) *issues_model.Comment {
		comment := unittest.AssertExistsAndLoadBean(t, &issues_model.Comment{ID: 4})
		require.NoError(t, comment.LoadIssue(t.Context()))
		require.NoError(t, comment.LoadPoster(t.Context()))
		return comment
	}

	t.Run("AC9 not applied", func(t *testing.T) {
		apiComment := ToPullReviewComment(t.Context(), load(t), nil)
		assert.Nil(t, apiComment.SuggestionAppliedBy)
		assert.Empty(t, apiComment.SuggestionAppliedCommit)
		assert.Nil(t, apiComment.SuggestionAppliedAt)
	})

	t.Run("AC8 applied", func(t *testing.T) {
		applier := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
		comment := load(t)
		comment.SuggestionAppliedByID, comment.SuggestionAppliedBy = applier.ID, applier
		comment.SuggestionAppliedCommit = "65f1bf27bc3bf70f64657658635e66094edbcb4d"
		comment.SuggestionAppliedUnix = timeutil.TimeStamp(1700000000)

		apiComment := ToPullReviewComment(t.Context(), comment, nil)
		require.NotNil(t, apiComment.SuggestionAppliedBy)
		assert.Equal(t, "user2", apiComment.SuggestionAppliedBy.UserName)
		assert.Equal(t, "65f1bf27bc3bf70f64657658635e66094edbcb4d", apiComment.SuggestionAppliedCommit)
		require.NotNil(t, apiComment.SuggestionAppliedAt)
		assert.Equal(t, time.Unix(1700000000, 0).UTC(), apiComment.SuggestionAppliedAt.UTC())
	})
}
