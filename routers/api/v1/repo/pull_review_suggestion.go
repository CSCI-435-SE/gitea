// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"fmt"
	"net/http"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/modules/git"
	api "gitea.dev/modules/structs"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	pull_service "gitea.dev/services/pull"
	files_service "gitea.dev/services/repository/files"
)

// ApplyPullReviewSuggestion commits a review comment's suggestion to the pull request's head branch (#160)
func ApplyPullReviewSuggestion(ctx *context.APIContext) {
	// swagger:operation POST /repos/{owner}/{repo}/pulls/comments/{id}/suggestion/apply repository repoApplyPullReviewSuggestion
	// ---
	// summary: Apply a review comment's suggestion as a commit on the pull request's head branch
	// consumes:
	// - application/json
	// produces:
	// - application/json
	// parameters:
	// - name: owner
	//   in: path
	//   description: owner of the repo
	//   type: string
	//   required: true
	// - name: repo
	//   in: path
	//   description: name of the repo
	//   type: string
	//   required: true
	// - name: id
	//   in: path
	//   description: id of the review comment
	//   type: integer
	//   format: int64
	//   required: true
	// - name: body
	//   in: body
	//   required: true
	//   schema:
	//     "$ref": "#/definitions/ApplyPullReviewSuggestionOptions"
	// responses:
	//   "201":
	//     "$ref": "#/responses/AppliedPullReviewSuggestion"
	//   "400":
	//     "$ref": "#/responses/error"
	//   "403":
	//     "$ref": "#/responses/forbidden"
	//   "404":
	//     "$ref": "#/responses/notFound"
	//   "409":
	//     "$ref": "#/responses/conflict"
	//   "422":
	//     "$ref": "#/responses/validationError"
	//   "423":
	//     "$ref": "#/responses/repoArchivedError"
	form := web.GetForm(ctx).(*api.ApplyPullReviewSuggestionOptions)
	comment := getPullReviewCommentToResolve(ctx) // 404 outside this repo, 400 unless a code comment on a pull request
	if comment == nil {
		return
	}
	// someone else's pending review is invisible through the API, so don't confirm it exists
	if err := comment.LoadReview(ctx); err != nil {
		ctx.APIErrorInternal(err)
		return
	}
	if comment.Review != nil && comment.Review.Type == issues_model.ReviewTypePending && comment.Review.ReviewerID != ctx.Doer.ID {
		ctx.APIErrorNotFound()
		return
	}
	if err := comment.Issue.LoadPullRequest(ctx); err != nil {
		ctx.APIErrorInternal(err)
		return
	}

	commitSHA, err := files_service.ApplySuggestion(ctx, ctx.Doer, comment.Issue.PullRequest, comment, form.HeadSHA, form.Message)
	if err != nil {
		applyPullReviewSuggestionError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, &api.AppliedPullReviewSuggestion{CommitSHA: commitSHA})
}

// ApplyPullReviewSuggestions commits several review comments' suggestions as one commit on the pull request's head
// branch, or nothing if any of them can't be applied (#203)
func ApplyPullReviewSuggestions(ctx *context.APIContext) {
	// swagger:operation POST /repos/{owner}/{repo}/pulls/{index}/suggestions/apply repository repoApplyPullReviewSuggestions
	// ---
	// summary: Apply several review comments' suggestions as one commit on the pull request's head branch
	// consumes:
	// - application/json
	// produces:
	// - application/json
	// parameters:
	// - name: owner
	//   in: path
	//   description: owner of the repo
	//   type: string
	//   required: true
	// - name: repo
	//   in: path
	//   description: name of the repo
	//   type: string
	//   required: true
	// - name: index
	//   in: path
	//   description: index of the pull request
	//   type: integer
	//   format: int64
	//   required: true
	// - name: body
	//   in: body
	//   required: true
	//   schema:
	//     "$ref": "#/definitions/ApplyPullReviewSuggestionsOptions"
	// responses:
	//   "201":
	//     "$ref": "#/responses/AppliedPullReviewSuggestion"
	//   "403":
	//     "$ref": "#/responses/forbidden"
	//   "404":
	//     "$ref": "#/responses/notFound"
	//   "409":
	//     "$ref": "#/responses/conflict"
	//   "422":
	//     "$ref": "#/responses/validationError"
	//   "423":
	//     "$ref": "#/responses/repoArchivedError"
	form := web.GetForm(ctx).(*api.ApplyPullReviewSuggestionsOptions)
	if len(form.CommentIDs) > files_service.MaxSuggestionBatch { // before loading them, so a long list can't cost a query per ID
		applyPullReviewSuggestionError(ctx, files_service.ErrSuggestionBatchTooLarge)
		return
	}
	pr, err := issues_model.GetPullRequestByIndex(ctx, ctx.Repo.Repository.ID, ctx.PathParamInt64("index"))
	if err != nil {
		ctx.APIErrorAuto(err)
		return
	}

	// every ID must be a code comment on this pull request that the doer can see, or it doesn't exist here (AC5);
	// checked before the service, which would answer these with ErrSuggestionNotApplicable's 422
	const notOnPull = "comment %d is not a review comment on this pull request"
	comments := make([]*issues_model.Comment, 0, len(form.CommentIDs))
	for _, id := range form.CommentIDs {
		comment, err := issues_model.GetCommentByID(ctx, id)
		if issues_model.IsErrCommentNotExist(err) {
			ctx.APIErrorNotFound(fmt.Sprintf(notOnPull, id))
			return
		} else if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
		if comment.IssueID != pr.IssueID || comment.Type != issues_model.CommentTypeCode {
			ctx.APIErrorNotFound(fmt.Sprintf(notOnPull, id))
			return
		}
		if err := comment.LoadReview(ctx); err != nil {
			ctx.APIErrorInternal(err)
			return
		}
		if comment.Review != nil && comment.Review.Type == issues_model.ReviewTypePending && comment.Review.ReviewerID != ctx.Doer.ID {
			ctx.APIErrorNotFound(fmt.Sprintf(notOnPull, id))
			return
		}
		comments = append(comments, comment)
	}

	commitSHA, err := files_service.ApplySuggestions(ctx, ctx.Doer, pr, comments, form.HeadSHA, form.Message)
	if err != nil {
		applyPullReviewSuggestionError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, &api.AppliedPullReviewSuggestion{CommitSHA: commitSHA})
}

// applyPullReviewSuggestionError answers a refused apply: 403 when the doer may not push, 409 when the
// pull request or the code moved on, 422 when the comment has nothing to apply. Nothing was committed.
func applyPullReviewSuggestionError(ctx *context.APIContext, err error) {
	var errProtected files_service.ErrSuggestionProtectedBranch
	var errPushRejected *git.ErrPushRejected
	var errOverlap files_service.ErrSuggestionsOverlap
	which := "" // a batch names the comment it stopped at (#203 AC6); the single endpoint has no ErrSuggestionAt
	if at, ok := errors.AsType[files_service.ErrSuggestionAt](err); ok {
		which = fmt.Sprintf(" (comment %d)", at.Comment.ID)
	}
	switch {
	case errors.Is(err, files_service.ErrSuggestionPermission):
		ctx.APIError(http.StatusForbidden, "you cannot push to the pull request's head branch")
	case errors.As(err, &errProtected):
		ctx.APIError(http.StatusForbidden, err.Error())
	case files_service.IsErrUserCannotCommit(err), pull_service.IsErrFilePathProtected(err):
		ctx.APIError(http.StatusForbidden, err.Error()) // signed commits or protected files, as the file API answers them
	case errors.As(err, &errPushRejected):
		ctx.APIError(http.StatusForbidden, errPushRejected.Message) // a pre-receive hook, as the file API answers it
	case errors.Is(err, files_service.ErrSuggestionHeadMoved), git.IsErrPushOutOfDate(err):
		ctx.APIError(http.StatusConflict, "head_sha is not the head of the pull request's branch")
	case errors.Is(err, files_service.ErrSuggestionOutdated):
		ctx.APIError(http.StatusConflict, "the suggestion is outdated: the code changed since it was written"+which)
	case errors.Is(err, files_service.ErrSuggestionPullClosed):
		ctx.APIError(http.StatusConflict, "the pull request is closed or merged, or its head branch is gone")
	case errors.Is(err, files_service.ErrSuggestionAlreadyApplied):
		ctx.APIError(http.StatusConflict, "the suggestion was already applied"+which) // #157 records it; 409 as #160's first AC3 asked
	case errors.Is(err, files_service.ErrSuggestionNotApplicable):
		ctx.APIError(http.StatusUnprocessableEntity, "the comment has no suggestion to apply"+which) // multi-line since #189 (#203 AC11)
	case errors.Is(err, files_service.ErrSuggestionNoChange):
		ctx.APIError(http.StatusUnprocessableEntity, "the suggestion makes no changes to the code"+which)
	case errors.Is(err, files_service.ErrSuggestionBatchEmpty):
		ctx.APIError(http.StatusUnprocessableEntity, "comment_ids is empty") // #203 AC4
	case errors.Is(err, files_service.ErrSuggestionBatchTooLarge):
		ctx.APIError(http.StatusUnprocessableEntity, fmt.Sprintf("comment_ids holds more than %d comments", files_service.MaxSuggestionBatch))
	case errors.Is(err, files_service.ErrSuggestionBatchDuplicate):
		ctx.APIError(http.StatusUnprocessableEntity, "comment_ids holds the same comment twice")
	case errors.As(err, &errOverlap):
		ctx.APIError(http.StatusUnprocessableEntity, fmt.Sprintf("the suggestions of comments %d and %d change the same line", errOverlap.First.ID, errOverlap.Second.ID))
	default:
		ctx.APIErrorInternal(err)
	}
}
