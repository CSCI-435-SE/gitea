// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/git"
	"gitea.dev/modules/gitrepo"
	"gitea.dev/modules/queue"
	api "gitea.dev/modules/structs"
	issue_service "gitea.dev/services/issue"
	pull_service "gitea.dev/services/pull"
	repo_service "gitea.dev/services/repository"
	files_service "gitea.dev/services/repository/files"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A bot posting a review through the existing API gets suggestions with no API change (#160 AC1).
func TestAPIPullReviewSuggestionRenders(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, u *url.URL) {
		const (
			commentedLine = "\treturn err" // line 2 of the head README, written below
			replacement   = "\treturn nil"
			suggestion    = "```suggestion\n" + replacement + "\n```"
		)

		user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
		repo, err := repo_service.CreateRepositoryDirectly(t.Context(), user2, user2, repo_service.CreateRepoOptions{
			Name:             "test_api_suggestion",
			Readme:           "Default",
			AutoInit:         true,
			ObjectFormatName: git.Sha1ObjectFormat.Name(),
			DefaultBranch:    "master",
		}, true)
		require.NoError(t, err)

		_, err = files_service.ChangeRepoFiles(t.Context(), repo, user2, &files_service.ChangeRepoFilesOptions{
			NewBranch: "suggestion-branch",
			Files: []*files_service.ChangeRepoFile{{
				Operation:     "update",
				TreePath:      "README.md",
				ContentReader: strings.NewReader("# Title\n" + commentedLine + "\n"),
			}},
		})
		require.NoError(t, err)

		session := loginUser(t, "user2")
		testPullCreate(t, session, "user2", "test_api_suggestion", false, "master", "suggestion-branch", "API suggestion PR")
		pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{BaseRepoID: repo.ID, HeadBranch: "suggestion-branch"})
		require.NoError(t, pr.LoadIssue(t.Context()))

		token := getTokenForLoggedInUser(t, session, auth_model.AccessTokenScopeWriteRepository)
		req := NewRequestWithJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/repos/user2/test_api_suggestion/pulls/%d/reviews", pr.Issue.Index), &api.CreatePullReviewOptions{
			Event: api.ReviewStateComment,
			Body:  "lint bot",
			Comments: []api.CreatePullReviewComment{
				{Path: "README.md", Body: suggestion, NewLineNum: 2},
				{Path: "README.md", Body: suggestion, OldLineNum: 1}, // old side: stays a plain code block
			},
		}).AddTokenAuth(token)
		review := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), &api.PullReview{})
		assert.Equal(t, api.ReviewStateComment, review.State)
		assert.Equal(t, 2, review.CodeCommentsCount)

		req = NewRequestf(t, http.MethodGet, "/api/v1/repos/user2/test_api_suggestion/pulls/%d/reviews/%d/comments", pr.Issue.Index, review.ID).AddTokenAuth(token)
		comments := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), []*api.PullReviewComment{})
		require.Len(t, comments, 2)
		for _, c := range comments {
			assert.Equal(t, suggestion, c.Body) // stored verbatim, no API-side rewriting
		}

		pages := map[string]string{ // repo/diff/comments.tmpl and view_content/conversation.tmpl
			"files tab":        fmt.Sprintf("/user2/test_api_suggestion/pulls/%d/files", pr.Issue.Index),
			"conversation tab": fmt.Sprintf("/user2/test_api_suggestion/pulls/%d", pr.Issue.Index),
		}
		for name, link := range pages {
			t.Run(name, func(t *testing.T) {
				doc := NewHTMLParser(t, session.MakeRequest(t, NewRequest(t, http.MethodGet, link), http.StatusOK).Body)
				assert.Equal(t, 2, doc.Find(".render-content.markup code.language-suggestion").Length())

				markup := doc.Find(".render-content.markup[data-suggestion-original]")
				require.Equal(t, 1, markup.Length()) // only the new-side comment
				assert.Equal(t, commentedLine, markup.AttrOr("data-suggestion-original", ""))
				assert.Equal(t, "Suggested change", markup.AttrOr("data-suggestion-label", ""))
				assert.Equal(t, replacement+"\n", markup.Find("code.language-suggestion").Text())
			})
		}
	})
}

// A token that can push applies a suggestion through the API; everything else commits nothing (#160 AC2, AC3).
// The subtests share one pull request and run in order.
func TestAPIPullReviewApplySuggestion(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, u *url.URL) {
		user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2}) // owns the repository, so can push
		user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4}) // the lint bot: can review, cannot push
		repo, err := repo_service.CreateRepositoryDirectly(t.Context(), user2, user2, repo_service.CreateRepoOptions{
			Name:             "test_api_apply_suggestion",
			Readme:           "Default",
			AutoInit:         true,
			ObjectFormatName: git.Sha1ObjectFormat.Name(),
			DefaultBranch:    "master",
		}, true)
		require.NoError(t, err)
		_, err = files_service.ChangeRepoFiles(t.Context(), repo, user2, &files_service.ChangeRepoFilesOptions{
			NewBranch: "suggestion-branch",
			Files: []*files_service.ChangeRepoFile{{
				Operation:     "update",
				TreePath:      "README.md",
				ContentReader: strings.NewReader("# Title\n\treturn err\n"),
			}},
		})
		require.NoError(t, err)

		ownerSession := loginUser(t, "user2")
		testPullCreate(t, ownerSession, "user2", "test_api_apply_suggestion", false, "master", "suggestion-branch", "API apply PR")
		pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{BaseRepoID: repo.ID, HeadBranch: "suggestion-branch"})
		require.NoError(t, pr.LoadIssue(t.Context()))
		repoAPI := "/api/v1/repos/user2/test_api_apply_suggestion"

		ownerToken := getTokenForLoggedInUser(t, ownerSession, auth_model.AccessTokenScopeWriteRepository)
		ownerReadToken := getTokenForLoggedInUser(t, ownerSession, auth_model.AccessTokenScopeReadRepository)
		botToken := getTokenForLoggedInUser(t, loginUser(t, "user4"), auth_model.AccessTokenScopeWriteRepository)

		gitRepo, err := gitrepo.OpenRepository(t.Context(), repo)
		require.NoError(t, err)
		defer gitRepo.Close()
		headCommit := func(t *testing.T) *git.Commit {
			commit, err := gitRepo.GetBranchCommit("suggestion-branch")
			require.NoError(t, err)
			return commit
		}

		// the bot reviews line 2 through the existing reviews API, as AC1 does
		suggest := func(t *testing.T, body string) int64 {
			req := NewRequestWithJSON(t, http.MethodPost, fmt.Sprintf("%s/pulls/%d/reviews", repoAPI, pr.Issue.Index), &api.CreatePullReviewOptions{
				Event:    api.ReviewStateComment,
				Comments: []api.CreatePullReviewComment{{Path: "README.md", Body: body, NewLineNum: 2}},
			}).AddTokenAuth(botToken)
			review := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), &api.PullReview{})
			req = NewRequestf(t, http.MethodGet, "%s/pulls/%d/reviews/%d/comments", repoAPI, pr.Issue.Index, review.ID).AddTokenAuth(botToken)
			comments := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), []*api.PullReviewComment{})
			require.Len(t, comments, 1)
			return comments[0].ID
		}
		apply := func(t *testing.T, token string, commentID int64, opts *api.ApplyPullReviewSuggestionOptions, status int) *httptest.ResponseRecorder {
			req := NewRequestWithJSON(t, http.MethodPost, fmt.Sprintf("%s/pulls/comments/%d/suggestion/apply", repoAPI, commentID), opts)
			if token != "" {
				req.AddTokenAuth(token)
			}
			return MakeRequest(t, req, status)
		}

		useNil := suggest(t, "```suggestion\n\treturn nil\n```")
		startHead := headCommit(t).ID.String()
		atStart := &api.ApplyPullReviewSuggestionOptions{HeadSHA: startHead}

		t.Run("no token is refused", func(t *testing.T) {
			apply(t, "", useNil, atStart, http.StatusUnauthorized)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("AC2 a read:repository token is refused", func(t *testing.T) {
			apply(t, ownerReadToken, useNil, atStart, http.StatusForbidden)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("AC3 a token without push access to the head branch gets 403", func(t *testing.T) {
			apply(t, botToken, useNil, atStart, http.StatusForbidden)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("AC3 a stale head_sha gets 409", func(t *testing.T) {
			baseHead, err := gitRepo.GetBranchCommitID("master")
			require.NoError(t, err)
			apply(t, ownerToken, useNil, &api.ApplyPullReviewSuggestionOptions{HeadSHA: baseHead}, http.StatusConflict)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("a missing head_sha gets 422", func(t *testing.T) {
			apply(t, ownerToken, useNil, &api.ApplyPullReviewSuggestionOptions{}, http.StatusUnprocessableEntity)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("a comment that doesn't exist gets 404", func(t *testing.T) {
			apply(t, ownerToken, 999999, atStart, http.StatusNotFound)
		})

		t.Run("#203 AC11 a comment with no suggestion block gets 422", func(t *testing.T) {
			resp := apply(t, ownerToken, suggest(t, "looks good"), atStart, http.StatusUnprocessableEntity)
			assert.Equal(t, "the comment has no suggestion to apply", DecodeJSON(t, resp, &struct {
				Message string `json:"message"`
			}{}).Message)
			assert.Equal(t, startHead, headCommit(t).ID.String())
		})

		t.Run("AC2 a token that can push commits the suggestion and gets the commit SHA", func(t *testing.T) {
			resp := apply(t, ownerToken, useNil, atStart, http.StatusCreated)
			applied := DecodeJSON(t, resp, &api.AppliedPullReviewSuggestion{})
			commit := headCommit(t)
			assert.Equal(t, commit.ID.String(), applied.CommitSHA)
			require.Equal(t, 1, commit.ParentCount())
			parent, err := commit.ParentID(0)
			require.NoError(t, err)
			assert.Equal(t, startHead, parent.String())

			blob, err := commit.GetBlobByPath("README.md")
			require.NoError(t, err)
			content, err := blob.GetBlobContent(1024)
			require.NoError(t, err)
			assert.Equal(t, "# Title\n\treturn nil\n", content)
			// no message given: S3's default, crediting the reviewer (#156 AC1)
			coAuthor := fmt.Sprintf("Co-authored-by: %s <%s>", user4.GitName(), user4.GetEmail())
			assert.Equal(t, "Apply suggestion from @user4 on README.md\n\n"+coAuthor, strings.TrimSpace(commit.MessageRaw))
		})

		t.Run("AC3 an outdated suggestion gets 409", func(t *testing.T) {
			before := headCommit(t).ID.String()
			outdated := suggest(t, "```suggestion\n\treturn errors.New(\"x\")\n```") // written against "\treturn nil"
			_, err := files_service.ChangeRepoFiles(t.Context(), repo, user2, &files_service.ChangeRepoFilesOptions{
				OldBranch: "suggestion-branch",
				Files: []*files_service.ChangeRepoFile{{
					Operation:     "update",
					TreePath:      "README.md",
					ContentReader: strings.NewReader("# Title\n\treturn nil // changed\n"),
				}},
			})
			require.NoError(t, err)
			changed := headCommit(t).ID.String()
			require.NotEqual(t, before, changed)
			apply(t, ownerToken, outdated, &api.ApplyPullReviewSuggestionOptions{HeadSHA: changed}, http.StatusConflict)
			assert.Equal(t, changed, headCommit(t).ID.String())
		})

		t.Run("a closed pull request gets 409", func(t *testing.T) {
			before := headCommit(t).ID.String()
			pending := suggest(t, "```suggestion\n\treturn nil // closed\n```")
			require.NoError(t, issue_service.CloseIssue(t.Context(), pr.Issue, user2, ""))
			apply(t, ownerToken, pending, &api.ApplyPullReviewSuggestionOptions{HeadSHA: before}, http.StatusConflict)
			assert.Equal(t, before, headCommit(t).ID.String())
		})
	})
}

// #203: a token that can push applies several suggestions in one commit and reads back their applied state.
// The subtests share one pull request and run in order.
func TestAPIPullReviewApplySuggestions(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, u *url.URL) {
		user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2}) // owns the repository, so can push
		user4 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4}) // the lint bot: can review, cannot push
		user5 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 5}) // keeps a pending review
		repo, err := repo_service.CreateRepositoryDirectly(t.Context(), user2, user2, repo_service.CreateRepoOptions{
			Name:             "test_api_apply_suggestions",
			Readme:           "Default",
			AutoInit:         true,
			ObjectFormatName: git.Sha1ObjectFormat.Name(),
			DefaultBranch:    "master",
		}, true)
		require.NoError(t, err)
		for branch, content := range map[string]string{"batch-branch": "# Title\nl2\nl3\nl4\nl5\nl6\nl7\n", "other-branch": "# Other\n"} {
			_, err = files_service.ChangeRepoFiles(t.Context(), repo, user2, &files_service.ChangeRepoFilesOptions{
				NewBranch: branch,
				Files:     []*files_service.ChangeRepoFile{{Operation: "update", TreePath: "README.md", ContentReader: strings.NewReader(content)}},
			})
			require.NoError(t, err)
		}

		ownerSession := loginUser(t, "user2")
		testPullCreate(t, ownerSession, "user2", "test_api_apply_suggestions", false, "master", "batch-branch", "API batch PR")
		testPullCreate(t, ownerSession, "user2", "test_api_apply_suggestions", false, "master", "other-branch", "Other PR")
		pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{BaseRepoID: repo.ID, HeadBranch: "batch-branch"})
		require.NoError(t, pr.LoadIssue(t.Context()))
		require.NoError(t, pr.Issue.LoadRepo(t.Context())) // CreateCodeComment needs it
		otherPR := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{BaseRepoID: repo.ID, HeadBranch: "other-branch"})
		require.NoError(t, otherPR.LoadIssue(t.Context()))
		repoAPI := "/api/v1/repos/user2/test_api_apply_suggestions"

		ownerToken := getTokenForLoggedInUser(t, ownerSession, auth_model.AccessTokenScopeWriteRepository)
		ownerReadToken := getTokenForLoggedInUser(t, ownerSession, auth_model.AccessTokenScopeReadRepository)
		botToken := getTokenForLoggedInUser(t, loginUser(t, "user4"), auth_model.AccessTokenScopeWriteRepository)

		gitRepo, err := gitrepo.OpenRepository(t.Context(), repo)
		require.NoError(t, err)
		defer gitRepo.Close()
		headCommit := func(t *testing.T) *git.Commit {
			commit, err := gitRepo.GetBranchCommit("batch-branch")
			require.NoError(t, err)
			return commit
		}
		readme := func(t *testing.T) string {
			blob, err := headCommit(t).GetBlobByPath("README.md")
			require.NoError(t, err)
			content, err := blob.GetBlobContent(1024)
			require.NoError(t, err)
			return content
		}

		// the bot reviews a line through the existing reviews API, returning the review and comment IDs
		suggestOn := func(t *testing.T, index, line int64, body string) (int64, int64) {
			req := NewRequestWithJSON(t, http.MethodPost, fmt.Sprintf("%s/pulls/%d/reviews", repoAPI, index), &api.CreatePullReviewOptions{
				Event:    api.ReviewStateComment,
				Comments: []api.CreatePullReviewComment{{Path: "README.md", Body: body, NewLineNum: line}},
			}).AddTokenAuth(botToken)
			review := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), &api.PullReview{})
			req = NewRequestf(t, http.MethodGet, "%s/pulls/%d/reviews/%d/comments", repoAPI, index, review.ID).AddTokenAuth(botToken)
			comments := DecodeJSON(t, MakeRequest(t, req, http.StatusOK), []*api.PullReviewComment{})
			require.Len(t, comments, 1)
			return review.ID, comments[0].ID
		}
		suggest := func(t *testing.T, line int64, body string) int64 {
			_, id := suggestOn(t, pr.Issue.Index, line, body)
			return id
		}
		reviewComments := func(t *testing.T, reviewID int64) []*api.PullReviewComment {
			req := NewRequestf(t, http.MethodGet, "%s/pulls/%d/reviews/%d/comments", repoAPI, pr.Issue.Index, reviewID).AddTokenAuth(ownerToken)
			return DecodeJSON(t, MakeRequest(t, req, http.StatusOK), []*api.PullReviewComment{})
		}
		apply := func(t *testing.T, token string, opts *api.ApplyPullReviewSuggestionsOptions, status int) string {
			req := NewRequestWithJSON(t, http.MethodPost, fmt.Sprintf("%s/pulls/%d/suggestions/apply", repoAPI, pr.Issue.Index), opts)
			if token != "" {
				req.AddTokenAuth(token)
			}
			resp := MakeRequest(t, req, status)
			if status == http.StatusCreated {
				// the push updates the pull request in the background; let it finish before the next request (#159's MySQL flake)
				require.NoError(t, queue.GetManager().FlushAll(t.Context(), 5*time.Second))
				return DecodeJSON(t, resp, &api.AppliedPullReviewSuggestion{}).CommitSHA
			}
			return DecodeJSON(t, resp, &struct {
				Message string `json:"message"`
			}{}).Message
		}

		// AC3: a multi-line suggestion (S6a) over lines 2-3, which the API can't create, and a single-line one on line 5
		multiComment, err := pull_service.CreateCodeComment(t.Context(), user4, gitRepo, pr.Issue, 3, 2, "```suggestion\nA\n```", "README.md", false, 0, headCommit(t).ID.String(), nil)
		require.NoError(t, err)
		multi := multiComment.ID
		singleReview, single := suggestOn(t, pr.Issue.Index, 5, "```suggestion\nL5\n```")
		startHead := headCommit(t).ID.String()
		batch := func(ids ...int64) *api.ApplyPullReviewSuggestionsOptions {
			return &api.ApplyPullReviewSuggestionsOptions{CommentIDs: ids, HeadSHA: startHead}
		}
		refused := func(t *testing.T, token string, opts *api.ApplyPullReviewSuggestionsOptions, status int) string {
			message := apply(t, token, opts, status)
			assert.Equal(t, startHead, headCommit(t).ID.String()) // nothing committed
			return message
		}

		t.Run("AC7 no token gets 401", func(t *testing.T) {
			refused(t, "", batch(multi, single), http.StatusUnauthorized)
		})

		t.Run("AC7 a token without write:repository gets 403", func(t *testing.T) {
			refused(t, ownerReadToken, batch(multi, single), http.StatusForbidden)
		})

		t.Run("AC7 a user who cannot push to the head branch gets 403", func(t *testing.T) {
			refused(t, botToken, batch(multi, single), http.StatusForbidden)
		})

		t.Run("AC7 an archived repository gets 423", func(t *testing.T) {
			require.NoError(t, repo_model.SetArchiveRepoState(t.Context(), repo, true))
			defer func() { require.NoError(t, repo_model.SetArchiveRepoState(t.Context(), repo, false)) }()
			refused(t, ownerToken, batch(multi, single), http.StatusLocked)
		})

		t.Run("AC7 a stale head_sha gets 409", func(t *testing.T) {
			baseHead, err := gitRepo.GetBranchCommitID("master")
			require.NoError(t, err)
			refused(t, ownerToken, &api.ApplyPullReviewSuggestionsOptions{CommentIDs: []int64{multi, single}, HeadSHA: baseHead}, http.StatusConflict)
		})

		t.Run("AC4 an empty, too long or repeating comment_ids gets 422", func(t *testing.T) {
			refused(t, ownerToken, batch(), http.StatusUnprocessableEntity)
			tooMany := make([]int64, files_service.MaxSuggestionBatch+1)
			for i := range tooMany {
				tooMany[i] = single
			}
			refused(t, ownerToken, batch(tooMany...), http.StatusUnprocessableEntity)
			refused(t, ownerToken, batch(single, multi, single), http.StatusUnprocessableEntity)
		})

		t.Run("AC4 two suggestions on the same line get 422 naming both", func(t *testing.T) {
			sameLine := suggest(t, 5, "```suggestion\nfive\n```")
			message := refused(t, ownerToken, batch(single, sameLine), http.StatusUnprocessableEntity)
			assert.Contains(t, message, strconv.FormatInt(single, 10))
			assert.Contains(t, message, strconv.FormatInt(sameLine, 10))
		})

		t.Run("AC5 an ID that is not a code comment on this pull request gets 404", func(t *testing.T) {
			_, onOtherPR := suggestOn(t, otherPR.Issue.Index, 1, "```suggestion\n# Else\n```")
			plain, err := issue_service.CreateIssueComment(t.Context(), user4, repo, pr.Issue, "```suggestion\nx\n```", nil)
			require.NoError(t, err)
			pending, err := pull_service.CreateCodeComment(t.Context(), user5, gitRepo, pr.Issue, 7, 0, "```suggestion\nL7\n```", "README.md", true, 0, startHead, nil)
			require.NoError(t, err)
			for name, id := range map[string]int64{"unknown": 999999, "another PR's": onOtherPR, "not a code comment": plain.ID, "someone else's pending review": pending.ID} {
				t.Run(name, func(t *testing.T) {
					refused(t, ownerToken, batch(single, id), http.StatusNotFound)
				})
			}
		})

		t.Run("AC6 a comment with nothing to apply refuses the batch with 422 naming it", func(t *testing.T) {
			noSuggestion := suggest(t, 6, "looks good")
			message := refused(t, ownerToken, batch(single, noSuggestion), http.StatusUnprocessableEntity)
			assert.Contains(t, message, strconv.FormatInt(noSuggestion, 10))

			noChange := suggest(t, 6, "```suggestion\nl6\n```")
			message = refused(t, ownerToken, batch(single, noChange), http.StatusUnprocessableEntity)
			assert.Contains(t, message, strconv.FormatInt(noChange, 10))
		})

		t.Run("AC9 an unapplied suggestion reads back null and empty", func(t *testing.T) {
			comments := reviewComments(t, singleReview)
			require.Len(t, comments, 1)
			assert.Nil(t, comments[0].SuggestionAppliedBy)
			assert.Empty(t, comments[0].SuggestionAppliedCommit)
			assert.Nil(t, comments[0].SuggestionAppliedAt)
		})

		var commitSHA string
		t.Run("AC1 AC2 AC3 a multi-line and a single-line suggestion go into one commit with the default message", func(t *testing.T) {
			commitSHA = apply(t, ownerToken, batch(multi, single), http.StatusCreated)
			commit := headCommit(t)
			assert.Equal(t, commit.ID.String(), commitSHA)
			require.Equal(t, 1, commit.ParentCount())
			parent, err := commit.ParentID(0)
			require.NoError(t, err)
			assert.Equal(t, startHead, parent.String())
			assert.Equal(t, "# Title\nA\nl4\nL5\nl6\nl7\n", readme(t))
			// both suggestions are user4's, so one trailer (S6's default, #159)
			coAuthor := fmt.Sprintf("Co-authored-by: %s <%s>", user4.GitName(), user4.GetEmail())
			assert.Equal(t, "Apply 2 suggestions from code review\n\n"+coAuthor, strings.TrimSpace(commit.MessageRaw))
			for _, id := range []int64{multi, single} {
				c := unittest.AssertExistsAndLoadBean(t, &issues_model.Comment{ID: id})
				assert.Equal(t, commitSHA, c.SuggestionAppliedCommit)
				assert.Equal(t, user2.ID, c.SuggestionAppliedByID)
			}
		})

		t.Run("AC8 an applied suggestion reads back its applier, commit and time", func(t *testing.T) {
			comments := reviewComments(t, singleReview)
			require.Len(t, comments, 1)
			require.NotNil(t, comments[0].SuggestionAppliedBy)
			assert.Equal(t, user2.Name, comments[0].SuggestionAppliedBy.UserName)
			assert.Equal(t, commitSHA, comments[0].SuggestionAppliedCommit)
			require.NotNil(t, comments[0].SuggestionAppliedAt)
			assert.WithinDuration(t, time.Now(), *comments[0].SuggestionAppliedAt, time.Minute)
		})

		startHead = headCommit(t).ID.String()

		t.Run("AC6 an already applied suggestion refuses the batch with 409 naming it", func(t *testing.T) {
			fresh := suggest(t, 6, "```suggestion\nL7\n```") // lines moved up one: the multi-line suggestion took two
			message := refused(t, ownerToken, batch(fresh, single), http.StatusConflict)
			assert.Contains(t, message, strconv.FormatInt(single, 10))
		})

		t.Run("AC2 a given message is the commit subject", func(t *testing.T) {
			first := suggest(t, 3, "```suggestion\nL4\n```")
			second := suggest(t, 6, "```suggestion\nseven\n```")
			opts := batch(first, second)
			opts.Message = "chore: apply lint fixes"
			apply(t, ownerToken, opts, http.StatusCreated)
			coAuthor := fmt.Sprintf("Co-authored-by: %s <%s>", user4.GitName(), user4.GetEmail())
			assert.Equal(t, "chore: apply lint fixes\n\n"+coAuthor, strings.TrimSpace(headCommit(t).MessageRaw))
			assert.Equal(t, "# Title\nA\nL4\nL5\nl6\nseven\n", readme(t))
		})

		t.Run("AC10 a deleted applier reads back as the Ghost user", func(t *testing.T) {
			_, err := db.GetEngine(t.Context()).ID(single).Cols("suggestion_applied_by_id").Update(&issues_model.Comment{SuggestionAppliedByID: 999999})
			require.NoError(t, err)
			comments := reviewComments(t, singleReview)
			require.Len(t, comments, 1)
			require.NotNil(t, comments[0].SuggestionAppliedBy)
			assert.Equal(t, user_model.GhostUserID, comments[0].SuggestionAppliedBy.ID)
		})

		startHead = headCommit(t).ID.String()

		t.Run("AC6 an outdated suggestion refuses the batch with 409 naming it", func(t *testing.T) {
			outdated := suggest(t, 2, "```suggestion\nB\n```") // written against "A"
			_, err := files_service.ChangeRepoFiles(t.Context(), repo, user2, &files_service.ChangeRepoFilesOptions{
				OldBranch: "batch-branch",
				Files:     []*files_service.ChangeRepoFile{{Operation: "update", TreePath: "README.md", ContentReader: strings.NewReader("# Title\nA changed\nL4\nL5\nl6\nseven\n")}},
			})
			require.NoError(t, err)
			require.NoError(t, queue.GetManager().FlushAll(t.Context(), 5*time.Second)) // let the push invalidate comments
			startHead = headCommit(t).ID.String()
			fresh := suggest(t, 5, "```suggestion\nL6\n```") // after the push, so only the other one is outdated
			message := refused(t, ownerToken, batch(fresh, outdated), http.StatusConflict)
			assert.Contains(t, message, strconv.FormatInt(outdated, 10))
		})

		t.Run("AC7 a closed pull request gets 409", func(t *testing.T) {
			fresh := suggest(t, 5, "```suggestion\nsix\n```")
			other := suggest(t, 3, "```suggestion\nfour\n```")
			require.NoError(t, issue_service.CloseIssue(t.Context(), pr.Issue, user2, ""))
			refused(t, ownerToken, batch(fresh, other), http.StatusConflict)
		})
	})
}
