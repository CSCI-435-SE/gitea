// Copyright 2018 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues_test

import (
	"testing"

	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/optional"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateAssignee(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Fake issue with assignees
	issue, err := issues_model.GetIssueByID(t.Context(), 1)
	assert.NoError(t, err)

	err = issue.LoadAttributes(t.Context())
	assert.NoError(t, err)

	// Assign multiple users
	user2, err := user_model.GetUserByID(t.Context(), 2)
	assert.NoError(t, err)
	_, _, err = issues_model.ToggleIssueAssignee(t.Context(), issue, &user_model.User{ID: 1}, user2.ID)
	assert.NoError(t, err)

	org3, err := user_model.GetUserByID(t.Context(), 3)
	assert.NoError(t, err)
	_, _, err = issues_model.ToggleIssueAssignee(t.Context(), issue, &user_model.User{ID: 1}, org3.ID)
	assert.NoError(t, err)

	user1, err := user_model.GetUserByID(t.Context(), 1) // This user is already assigned (see the definition in fixtures), so running  UpdateAssignee should unassign him
	assert.NoError(t, err)
	_, _, err = issues_model.ToggleIssueAssignee(t.Context(), issue, &user_model.User{ID: 1}, user1.ID)
	assert.NoError(t, err)

	// Check if he got removed
	isAssigned, err := issues_model.IsUserAssignedToIssue(t.Context(), issue, user1.ID)
	assert.NoError(t, err)
	assert.False(t, isAssigned)

	// Check if they're all there
	err = issue.LoadAssignees(t.Context())
	assert.NoError(t, err)

	var expectedAssignees []*user_model.User
	expectedAssignees = append(expectedAssignees, user2, org3)

	for in, assignee := range issue.Assignees {
		assert.Equal(t, assignee.ID, expectedAssignees[in].ID)
	}

	// Check if the user is assigned
	isAssigned, err = issues_model.IsUserAssignedToIssue(t.Context(), issue, user2.ID)
	assert.NoError(t, err)
	assert.True(t, isAssigned)

	// This user should not be assigned
	isAssigned, err = issues_model.IsUserAssignedToIssue(t.Context(), issue, 4)
	assert.NoError(t, err)
	assert.False(t, isAssigned)
}

func TestMakeIDsFromAPIAssigneesToAdd(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	_ = unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})
	_ = unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	IDs, err := issues_model.MakeIDsFromAPIAssigneesToAdd(t.Context(), "", []string{""})
	assert.NoError(t, err)
	assert.Equal(t, []int64{}, IDs)

	_, err = issues_model.MakeIDsFromAPIAssigneesToAdd(t.Context(), "", []string{"none_existing_user"})
	assert.Error(t, err)

	IDs, err = issues_model.MakeIDsFromAPIAssigneesToAdd(t.Context(), "user1", []string{"user1"})
	assert.NoError(t, err)
	assert.Equal(t, []int64{1}, IDs)

	IDs, err = issues_model.MakeIDsFromAPIAssigneesToAdd(t.Context(), "user2", []string{""})
	assert.NoError(t, err)
	assert.Equal(t, []int64{2}, IDs)

	IDs, err = issues_model.MakeIDsFromAPIAssigneesToAdd(t.Context(), "", []string{"user1", "user2"})
	assert.NoError(t, err)
	assert.Equal(t, []int64{1, 2}, IDs)
}

func TestGetRepoIDsWithAssignedDeadlines(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	// user1 is assigned issues 1 (repo 1, open) and 6 (repo 3, open); add issue 5 (repo 1, closed)
	require.NoError(t, db.Insert(t.Context(), &issues_model.IssueAssignees{AssigneeID: 1, IssueID: 5}))
	repoIDs := func(t *testing.T, isClosed optional.Option[bool]) []int64 {
		ids, err := issues_model.GetRepoIDsWithAssignedDeadlines(t.Context(), 1, isClosed)
		require.NoError(t, err)
		return ids
	}
	assert.Empty(t, repoIDs(t, optional.None[bool]()), "no deadlines yet")

	for _, id := range []int64{1, 5, 6} {
		require.NoError(t, issues_model.UpdateIssueCols(t.Context(), &issues_model.Issue{ID: id, DeadlineUnix: 1_700_000_000}, "deadline_unix"))
	}
	assert.Equal(t, []int64{1, 3}, repoIDs(t, optional.Some(false)))
	assert.Equal(t, []int64{1}, repoIDs(t, optional.Some(true)))
	assert.Equal(t, []int64{1, 3}, repoIDs(t, optional.None[bool]()), "two rows in repo 1, listed once")

	ids, err := issues_model.GetRepoIDsWithAssignedDeadlines(t.Context(), 4, optional.None[bool]())
	require.NoError(t, err)
	assert.Empty(t, ids, "someone else's assignments")
}
