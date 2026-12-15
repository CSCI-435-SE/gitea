// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"gitea.dev/models/db"
	git_model "gitea.dev/models/git"
	issues_model "gitea.dev/models/issues"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/git"
	"gitea.dev/modules/test"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/contexttest"
	"gitea.dev/services/forms"
	pull_service "gitea.dev/services/pull"
	files_service "gitea.dev/services/repository/files"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Apply POST's responses (#156), against fixture pull request 2: user2/repo1 #3, head branch2, whose
// README.md has "And change for branch2" on line 5. The mock locale returns message keys, not their text.
func TestApplySuggestion(t *testing.T) {
	unittest.PrepareTestEnv(t)
	const branch2Head = "985f0301dba5e7b34be866819cd15ad3d8f508ee" // tests/gitea-repositories-meta/user2/repo1.git
	const masterHead = "65f1bf27bc3bf70f64657658635e66094edbcb4d"
	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	comment := func(t *testing.T, original, content string) int64 {
		c := &issues_model.Comment{
			Type: issues_model.CommentTypeCode, IssueID: 3, PosterID: 4, TreePath: "README.md", Line: 5,
			Patch: "@@ -4,1 +4,2 @@\n \n+" + original, Content: content,
		}
		require.NoError(t, db.Insert(t.Context(), c))
		return c.ID
	}
	fix := comment(t, "And change for branch2", "```suggestion\nAnd a change for branch2\n```")

	apply := func(t *testing.T, doerID, index, commentID int64, head string) (*context.Context, *httptest.ResponseRecorder) {
		ctx, resp := contexttest.MockContext(t, "user2/repo1/pulls/3/files/reviews/comments/apply")
		contexttest.LoadUser(t, ctx, doerID)
		contexttest.LoadRepo(t, ctx, repo.ID)
		ctx.SetPathParam("index", strconv.FormatInt(index, 10))
		ctx.SetPathParam("id", strconv.FormatInt(commentID, 10))
		web.SetForm(ctx, &forms.ApplySuggestionForm{HeadCommitID: head})
		ApplySuggestion(ctx)
		return ctx, resp
	}
	refused := func(t *testing.T, resp *httptest.ResponseRecorder, ctx *context.Context, message string) {
		assert.Equal(t, http.StatusBadRequest, ctx.Resp.WrittenStatus())
		assert.Equal(t, message, test.ParseJSONError(resp.Body.Bytes()).ErrorMessage)
	}

	t.Run("AC1 the page gets the head commit and the apply link for someone who can push", func(t *testing.T) {
		ctx, _ := contexttest.MockContext(t, "user2/repo1/pulls/3/files")
		contexttest.LoadUser(t, ctx, 2)
		contexttest.LoadRepo(t, ctx, repo.ID)
		issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 3})
		prepareSuggestionApply(ctx, issue)
		assert.Equal(t, branch2Head, ctx.Data["SuggestionApplyHeadCommitID"])
		assert.Equal(t, "/user2/repo1/pulls/3/files/reviews/comments", ctx.Data["SuggestionApplyLink"])
	})

	t.Run("AC2 the page gets nothing for someone who cannot push", func(t *testing.T) {
		ctx, _ := contexttest.MockContext(t, "user2/repo1/pulls/3/files")
		contexttest.LoadUser(t, ctx, 4)
		contexttest.LoadRepo(t, ctx, repo.ID)
		prepareSuggestionApply(ctx, unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 3}))
		assert.NotContains(t, ctx.Data, "SuggestionApplyHeadCommitID")
	})

	t.Run("AC2 someone who cannot push gets a 403", func(t *testing.T) {
		ctx, _ := apply(t, 4, 3, fix, branch2Head)
		assert.Equal(t, http.StatusForbidden, ctx.Resp.WrittenStatus())
	})

	t.Run("an issue that is not a pull request is not found", func(t *testing.T) {
		ctx, _ := apply(t, 2, 1, fix, branch2Head) // repo1 #1 is an issue
		assert.Equal(t, http.StatusNotFound, ctx.Resp.WrittenStatus())
	})

	t.Run("a pull request that does not exist is not found", func(t *testing.T) {
		ctx, _ := apply(t, 2, 999, fix, branch2Head)
		assert.Equal(t, http.StatusNotFound, ctx.Resp.WrittenStatus())
	})

	t.Run("a form that failed binding is refused", func(t *testing.T) {
		ctx, resp := contexttest.MockContext(t, "user2/repo1/pulls/3/files/reviews/comments/apply")
		contexttest.LoadUser(t, ctx, 2)
		contexttest.LoadRepo(t, ctx, repo.ID)
		ctx.SetPathParam("index", "3")
		ctx.SetPathParam("id", strconv.FormatInt(fix, 10))
		web.SetForm(ctx, &forms.ApplySuggestionForm{})
		ctx.Data["HasError"] = true // what binding sets when the required head_commit_id is missing
		ApplySuggestion(ctx)
		refused(t, resp, ctx, "invalid form data") // GetErrMsg's message when binding gave none
	})

	t.Run("a comment that does not exist is not found", func(t *testing.T) {
		ctx, _ := apply(t, 2, 3, 999999, branch2Head)
		assert.Equal(t, http.StatusNotFound, ctx.Resp.WrittenStatus())
	})

	t.Run("AC7 a comment with two suggestion blocks is not found", func(t *testing.T) {
		twoBlocks := comment(t, "And change for branch2", "```suggestion\na\n```\nor\n```suggestion\nb\n```")
		ctx, _ := apply(t, 2, 3, twoBlocks, branch2Head)
		assert.Equal(t, http.StatusNotFound, ctx.Resp.WrittenStatus())
	})

	t.Run("a suggestion in someone else's pending review is not found", func(t *testing.T) {
		pending := &issues_model.Review{Type: issues_model.ReviewTypePending, ReviewerID: 4, IssueID: 3}
		require.NoError(t, db.Insert(t.Context(), pending))
		draft := &issues_model.Comment{
			Type: issues_model.CommentTypeCode, IssueID: 3, PosterID: 4, ReviewID: pending.ID, TreePath: "README.md", Line: 5,
			Patch: "@@ -4,1 +4,2 @@\n \n+And change for branch2", Content: "```suggestion\nAnd a change for branch2\n```",
		}
		require.NoError(t, db.Insert(t.Context(), draft))
		ctx, _ := apply(t, 2, 3, draft.ID, branch2Head)
		assert.Equal(t, http.StatusNotFound, ctx.Resp.WrittenStatus())
	})

	t.Run("AC4 the head moved", func(t *testing.T) {
		ctx, resp := apply(t, 2, 3, fix, masterHead)
		refused(t, resp, ctx, "repo.diff.suggestion.head_moved")
	})

	t.Run("AC3 the line changed", func(t *testing.T) {
		outdated := comment(t, "And an older change for branch2", "```suggestion\nAnd a change for branch2\n```")
		ctx, resp := apply(t, 2, 3, outdated, branch2Head)
		refused(t, resp, ctx, "repo.diff.suggestion.outdated")
	})

	t.Run("AC10 the suggestion changes nothing", func(t *testing.T) {
		same := comment(t, "And change for branch2", "```suggestion\nAnd change for branch2\n```")
		ctx, resp := apply(t, 2, 3, same, branch2Head)
		refused(t, resp, ctx, "repo.diff.suggestion.no_change")
	})

	t.Run("AC6 a protected branch gets the web editor's message", func(t *testing.T) {
		rule := &git_model.ProtectedBranch{RepoID: repo.ID, RuleName: "branch2", CanPush: false}
		require.NoError(t, git_model.UpdateProtectBranch(t.Context(), repo, rule, git_model.WhitelistOptions{}))
		defer func() { require.NoError(t, git_model.DeleteProtectedBranch(t.Context(), repo, rule.ID)) }()
		ctx, resp := apply(t, 2, 3, fix, branch2Head)
		refused(t, resp, ctx, "repo.editor.cannot_commit_to_protected_branch:branch2")
	})

	t.Run("#157 AC4 every viewer's page can tell whether an applied commit still exists", func(t *testing.T) {
		ctx, _ := contexttest.MockContext(t, "user2/repo1/pulls/3/files")
		contexttest.LoadUser(t, ctx, 4) // cannot push, but still sees the marker (#157 AC1)
		contexttest.LoadRepo(t, ctx, repo.ID)
		contexttest.LoadGitRepo(t, ctx)
		defer ctx.Repo.GitRepo.Close()
		prepareSuggestionApply(ctx, unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 3}))
		exists, ok := ctx.Data["SuggestionCommitExists"].(func(string) bool)
		require.True(t, ok)
		assert.True(t, exists(branch2Head))
		assert.False(t, exists("0000000000000000000000000000000000000001")) // gone after a force-push and gc
	})

	t.Run("#157 AC2 an applied suggestion is refused as already applied", func(t *testing.T) {
		applied := comment(t, "And change for branch2", "```suggestion\nAnd a change for branch2\n```")
		_, err := db.GetEngine(t.Context()).ID(applied).Cols("suggestion_applied_by_id", "suggestion_applied_commit").
			Update(&issues_model.Comment{SuggestionAppliedByID: 2, SuggestionAppliedCommit: masterHead})
		require.NoError(t, err)
		ctx, resp := apply(t, 2, 3, applied, branch2Head)
		refused(t, resp, ctx, "repo.diff.suggestion.already_applied")
	})

	t.Run("AC5 a closed pull request", func(t *testing.T) {
		_, err := db.GetEngine(t.Context()).ID(3).Cols("is_closed").Update(&issues_model.Issue{IsClosed: true})
		require.NoError(t, err)
		ctx, resp := apply(t, 2, 3, fix, branch2Head)
		refused(t, resp, ctx, "repo.diff.suggestion.pull_closed")
	})
}

// The batch POST's refusals before anything is applied (#214), against fixture pull request 2 (user2/repo1 #3,
// issue 3). user2 can push. The mock locale returns message keys and their arguments, not their text.
func TestApplySuggestions(t *testing.T) {
	unittest.PrepareTestEnv(t)
	const branch2Head = "985f0301dba5e7b34be866819cd15ad3d8f508ee"
	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	insert := func(t *testing.T, c *issues_model.Comment) string {
		require.NoError(t, db.Insert(t.Context(), c))
		return strconv.FormatInt(c.ID, 10)
	}
	codeComment := func(content string, reviewID int64) *issues_model.Comment {
		return &issues_model.Comment{
			Type: issues_model.CommentTypeCode, IssueID: 3, PosterID: 4, TreePath: "README.md", Line: 5, ReviewID: reviewID,
			Patch: "@@ -4,1 +4,2 @@\n \n+And change for branch2", Content: content,
		}
	}
	fix := insert(t, codeComment("```suggestion\nAnd a change for branch2\n```", 0))
	draft := &issues_model.Review{Type: issues_model.ReviewTypePending, ReviewerID: 4, IssueID: 3} // user4's, unpublished
	require.NoError(t, db.Insert(t.Context(), draft))

	batch := func(t *testing.T, ids ...string) (*context.Context, *httptest.ResponseRecorder) {
		ctx, resp := contexttest.MockContext(t, "user2/repo1/pulls/3/files/reviews/comments/apply")
		contexttest.LoadUser(t, ctx, 2)
		contexttest.LoadRepo(t, ctx, repo.ID)
		ctx.SetPathParam("index", "3")
		ctx.Req.Form = url.Values{"comment_ids": ids}
		web.SetForm(ctx, &forms.ApplySuggestionForm{HeadCommitID: branch2Head})
		ApplySuggestions(ctx)
		return ctx, resp
	}
	refused := func(t *testing.T, ctx *context.Context, resp *httptest.ResponseRecorder, message string) {
		assert.Equal(t, http.StatusBadRequest, ctx.Resp.WrittenStatus())
		assert.Equal(t, message, test.ParseJSONError(resp.Body.Bytes()).ErrorMessage)
	}

	// AC2: one message, with no location, for anything that isn't a suggestion the doer can see
	for name, id := range map[string]string{
		"not a number":                  "abc",
		"no such comment":               "999999",
		"a comment on another PR":       "4", // fixture: a code comment on issue 2
		"a conversation comment":        insert(t, &issues_model.Comment{Type: issues_model.CommentTypeComment, IssueID: 3, PosterID: 4, Content: "hi"}),
		"another user's pending review": insert(t, codeComment("```suggestion\ndraft\n```", draft.ID)),
	} {
		t.Run("#214 AC2 "+name, func(t *testing.T) {
			ctx, resp := batch(t, fix, id)
			refused(t, ctx, resp, "repo.diff.suggestion.batch_not_found")
		})
	}

	t.Run("#214 AC1 a visible comment with no suggestion is named", func(t *testing.T) {
		ctx, resp := batch(t, fix, insert(t, codeComment("no suggestion here", 0)))
		refused(t, ctx, resp, "repo.diff.suggestion.not_applicable_at:README.md:5")
	})

	t.Run("#159 AC14 more than 50 IDs are refused before any is looked up", func(t *testing.T) {
		ids := make([]string, files_service.MaxSuggestionBatch+1)
		for i := range ids {
			ids[i] = "abc"
		}
		ctx, resp := batch(t, ids...)
		refused(t, ctx, resp, "repo.diff.suggestion.batch_too_large:50")
	})
}

// What the commit itself can refuse, which only a git hook or a race reaches, so these call the error handler
// directly. The page shows the message with textContent, so it must be plain text (#179 review).
func TestApplySuggestionError(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		message string
	}{
		{"a pre-receive hook's message stays text", &git.ErrPushRejected{Message: "<b>denied</b> by policy"}, "repo.editor.push_rejected\n<b>denied</b> by policy"},
		{"a hook rejection without a message", &git.ErrPushRejected{}, "repo.editor.push_rejected_no_message"},
		{"AC6 a protection rule the pre-check doesn't cover, like signed commits", files_service.ErrUserCannotCommit{UserName: "user2"}, "repo.editor.cannot_commit_to_protected_branch:branch2"},
		{"AC6 a protected file pattern", pull_service.ErrFilePathProtected{Path: "README.md"}, "repo.editor.cannot_commit_to_protected_branch:branch2"},
		{"AC4 someone pushed while the commit was made", &git.ErrPushOutOfDate{}, "repo.diff.suggestion.head_moved"},
		// #159: a batch's own refusals, and the suggestion it stopped at named inside the message (#159 AC3, #214 AC4)
		{"#159 AC12 an empty batch", files_service.ErrSuggestionBatchEmpty, "repo.diff.suggestion.batch_empty"},
		{"#159 AC14 a batch over the limit", files_service.ErrSuggestionBatchTooLarge, "repo.diff.suggestion.batch_too_large:50"},
		{"#159 AC13 a suggestion twice", files_service.ErrSuggestionBatchDuplicate, "repo.diff.suggestion.batch_duplicate"},
		{"#159 AC2 #214 AC3 overlapping suggestions, both named", files_service.ErrSuggestionsOverlap{First: &issues_model.Comment{TreePath: "docs/a.md", Line: 7}, Second: &issues_model.Comment{TreePath: "docs/b.md", Line: 2}}, "repo.diff.suggestion.batch_overlap_at:docs/a.md:7,docs/b.md:2"},
		{"#159 AC3 the outdated suggestion is named", files_service.ErrSuggestionAt{Comment: &issues_model.Comment{TreePath: "docs/a.md", Line: 7}, Err: files_service.ErrSuggestionOutdated}, "repo.diff.suggestion.outdated_at:docs/a.md:7"},
		{"#214 AC1 a batch's comment with no suggestion is named", files_service.ErrSuggestionAt{Comment: &issues_model.Comment{TreePath: "docs/a.md", Line: 7}, Err: files_service.ErrSuggestionNotApplicable}, "repo.diff.suggestion.not_applicable_at:docs/a.md:7"},
		{"a single Apply's outdated message has no name", files_service.ErrSuggestionOutdated, "repo.diff.suggestion.outdated"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, resp := contexttest.MockContext(t, "user2/repo1/pulls/3/files/reviews/comments/apply")
			applySuggestionError(ctx, "branch2", c.err)
			assert.Equal(t, http.StatusBadRequest, ctx.Resp.WrittenStatus())
			parsed := test.ParseJSONError(resp.Body.Bytes())
			assert.Equal(t, c.message, parsed.ErrorMessage)
			assert.Equal(t, "text", parsed.RenderFormat)
		})
	}
}

// Expanding lines on a pull request's Files tab gives revealed suggestions the same Apply data as a reload (#211).
// Fixture pull request 2 is user2/repo1 #3, head branch2.
func TestExcerptBlobSuggestionApply(t *testing.T) {
	unittest.PrepareTestEnv(t)
	const branch2Head = "985f0301dba5e7b34be866819cd15ad3d8f508ee" // tests/gitea-repositories-meta/user2/repo1.git
	expand := func(t *testing.T, doerID int64, pullIndex string) *context.Context {
		ctx, _ := contexttest.MockContext(t, "user2/repo1/blob_excerpt/"+branch2Head+"?last_left=0&last_right=0&left=7&right=7&path=README.md"+pullIndex)
		contexttest.LoadUser(t, ctx, doerID)
		contexttest.LoadRepo(t, ctx, 1)
		contexttest.LoadGitRepo(t, ctx)
		t.Cleanup(func() { ctx.Repo.GitRepo.Close() })
		ctx.SetPathParam("sha", branch2Head)
		ExcerptBlob(ctx)
		require.Equal(t, http.StatusOK, ctx.Resp.WrittenStatus())
		return ctx
	}

	t.Run("AC1 someone who can push gets the PR's head commit and apply link", func(t *testing.T) {
		ctx := expand(t, 2, "&pull_issue_index=3")
		assert.Equal(t, branch2Head, ctx.Data["SuggestionApplyHeadCommitID"])
		assert.Equal(t, "/user2/repo1/pulls/3/files/reviews/comments", ctx.Data["SuggestionApplyLink"])
	})

	t.Run("AC2 someone who cannot push gets no head commit", func(t *testing.T) {
		assert.NotContains(t, expand(t, 4, "&pull_issue_index=3").Data, "SuggestionApplyHeadCommitID")
	})

	t.Run("AC5 an Expand outside a pull request loads no suggestion data", func(t *testing.T) {
		assert.NotContains(t, expand(t, 2, "").Data, "SuggestionCommitExists")
	})
}
