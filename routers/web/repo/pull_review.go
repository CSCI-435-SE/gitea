// Copyright 2018 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	pull_model "gitea.dev/models/pull"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/git"
	"gitea.dev/modules/json"
	"gitea.dev/modules/log"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/context/upload"
	"gitea.dev/services/forms"
	issue_service "gitea.dev/services/issue"
	pull_service "gitea.dev/services/pull"
	files_service "gitea.dev/services/repository/files"
	user_service "gitea.dev/services/user"
)

const (
	tplDiffConversation     templates.TplName = "repo/diff/conversation"
	tplConversationOutdated templates.TplName = "repo/diff/conversation_outdated"
	tplTimelineConversation templates.TplName = "repo/issue/view_content/conversation"
	tplNewComment           templates.TplName = "repo/diff/new_comment"
)

// RenderNewCodeCommentForm will render the form for creating a new review comment
func RenderNewCodeCommentForm(ctx *context.Context) {
	issue := GetActionIssue(ctx)
	if ctx.Written() {
		return
	}
	if !issue.IsPull {
		return
	}
	currentReview, err := issues_model.GetCurrentReview(ctx, ctx.Doer, issue)
	if err != nil && !issues_model.IsErrReviewNotExist(err) {
		ctx.ServerError("GetCurrentReview", err)
		return
	}
	ctx.Data["PageIsPullFiles"] = true
	ctx.Data["Issue"] = issue
	ctx.Data["CurrentReview"] = currentReview
	pullHeadCommitID, err := ctx.Repo.GitRepo.GetRefCommitID(issue.PullRequest.GetGitHeadRefName())
	if err != nil {
		ctx.ServerError("GetRefCommitID", err)
		return
	}
	ctx.Data["AfterCommitID"] = pullHeadCommitID
	ctx.Data["IsAttachmentEnabled"] = setting.Attachment.Enabled
	if startLine, line := ctx.FormInt64("start_line"), ctx.FormInt64("line"); startLine > 0 && startLine < line {
		ctx.Data["RangeStartLine"], ctx.Data["RangeEndLine"] = startLine, line
	}
	upload.AddUploadContext(ctx, "comment")
	ctx.HTML(http.StatusOK, tplNewComment)
}

// CreateCodeComment will create a code comment including an pending review if required
func CreateCodeComment(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.CodeCommentForm)
	issue := GetActionIssue(ctx)
	if ctx.Written() {
		return
	}
	if !issue.IsPull {
		return
	}

	if ctx.HasError() {
		ctx.Flash.Error(ctx.GetErrMsg())
		ctx.Redirect(fmt.Sprintf("%s/pulls/%d/files", ctx.Repo.RepoLink, issue.Index))
		return
	}

	signedLine := form.Line
	if form.Side == "previous" {
		signedLine *= -1
	}

	startLine := form.StartLine
	if startLine == form.Line {
		startLine = 0 // a one-line range is a normal single-line comment
	}

	var attachments []string
	if setting.Attachment.Enabled {
		attachments = form.Files
	}

	comment, err := pull_service.CreateCodeComment(ctx,
		ctx.Doer,
		ctx.Repo.GitRepo,
		issue,
		signedLine,
		startLine,
		form.Content,
		form.TreePath,
		!form.SingleReview,
		form.Reply,
		form.LatestCommitID,
		attachments,
	)
	if errors.Is(err, pull_service.ErrCodeCommentRangeInvalid) {
		ctx.JSONError(ctx.Tr("repo.diff.comment.range_invalid"))
		return
	} else if err != nil {
		ctx.ServerError("CreateCodeComment", err)
		return
	}

	if comment == nil {
		log.Trace("Comment not created: %-v #%d[%d]", ctx.Repo.Repository, issue.Index, issue.ID)
		ctx.Redirect(fmt.Sprintf("%s/pulls/%d/files", ctx.Repo.RepoLink, issue.Index))
		return
	}

	log.Trace("Comment created: %-v #%d[%d] Comment[%d]", ctx.Repo.Repository, issue.Index, issue.ID, comment.ID)

	renderConversation(ctx, comment, form.Origin)
}

// prepareSuggestionApply tells the comment templates whether the viewer may apply suggestions on this pull
// request (#156), and which head commit the page shows (AC4). Comment-specific checks happen in the template.
func prepareSuggestionApply(ctx *context.Context, issue *issues_model.Issue) {
	// every viewer sees an applied suggestion's marker; its commit is linked only while it exists (#157 AC4).
	// The base repository holds a fork PR's commits under its refs/pull/<index>/head.
	ctx.Data["SuggestionCommitExists"] = func(sha string) bool {
		return ctx.Repo.GitRepo != nil && ctx.Repo.GitRepo.IsObjectExist(sha)
	}
	if err := issue.LoadPullRequest(ctx); err != nil {
		log.Error("LoadPullRequest: %v", err)
		return
	}
	headCommitID, err := files_service.CanApplySuggestions(ctx, ctx.Doer, issue.PullRequest)
	if err != nil {
		if !errors.Is(err, files_service.ErrSuggestionPermission) && !errors.Is(err, files_service.ErrSuggestionPullClosed) {
			log.Error("CanApplySuggestions: %v", err) // the page still renders, just without Apply buttons
		}
		return
	}
	ctx.Data["SuggestionApplyHeadCommitID"] = headCommitID
	ctx.Data["SuggestionApplyLink"] = fmt.Sprintf("%s/pulls/%d/files/reviews/comments", ctx.Repo.RepoLink, issue.Index)
	ctx.Data["SuggestionBatchMax"] = files_service.MaxSuggestionBatch // #159 AC14
}

// ApplySuggestion commits a review comment's suggestion to the pull request's head branch (#156)
func ApplySuggestion(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.ApplySuggestionForm)
	issue := GetActionIssue(ctx)
	if ctx.Written() {
		return
	}
	if !issue.IsPull {
		ctx.NotFound(nil)
		return
	}
	if ctx.HasError() {
		ctx.JSONError(ctx.GetErrMsg())
		return
	}
	comment, err := issues_model.GetCommentByID(ctx, ctx.PathParamInt64("id"))
	if issues_model.IsErrCommentNotExist(err) {
		ctx.NotFound(err)
		return
	} else if err != nil {
		ctx.ServerError("GetCommentByID", err)
		return
	}
	if err := issue.LoadPullRequest(ctx); err != nil {
		ctx.ServerError("LoadPullRequest", err)
		return
	}

	_, err = files_service.ApplySuggestion(ctx, ctx.Doer, issue.PullRequest, comment, form.HeadCommitID, form.Message)
	if err != nil {
		applySuggestionError(ctx, issue.PullRequest.HeadBranch, err)
		return
	}
	ctx.JSONOK() // the page reloads to show the new commit
}

// ApplySuggestions commits several review comments' suggestions as one commit on the pull request's head
// branch (#159). The batch lives only in the page, which posts its comment IDs.
func ApplySuggestions(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.ApplySuggestionForm)
	issue := GetActionIssue(ctx)
	if ctx.Written() {
		return
	}
	if !issue.IsPull {
		ctx.NotFound(nil)
		return
	}
	if ctx.HasError() {
		ctx.JSONError(ctx.GetErrMsg())
		return
	}
	ids := ctx.FormStrings("comment_ids")
	if len(ids) > files_service.MaxSuggestionBatch { // before loading them, so a long list can't cost a query per ID
		applySuggestionError(ctx, "", files_service.ErrSuggestionBatchTooLarge)
		return
	}
	// anything that isn't a suggestion the doer can see gets the same message, so it reveals nothing (#214 AC2)
	notFound := func() { ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.batch_not_found")) }
	commentIDs := make([]int64, 0, len(ids))
	for _, idText := range ids {
		id, err := strconv.ParseInt(idText, 10, 64)
		if err != nil {
			notFound()
			return
		}
		commentIDs = append(commentIDs, id)
	}
	if err := issue.LoadPullRequest(ctx); err != nil {
		ctx.ServerError("LoadPullRequest", err)
		return
	}
	comments, err := issues_model.GetCommentsByIDs(ctx, commentIDs)
	if err != nil {
		ctx.ServerError("GetCommentsByIDs", err)
		return
	}
	if err := comments.LoadReviews(ctx); err != nil {
		ctx.ServerError("LoadReviews", err)
		return
	}
	// the API handler's check (#203 AC5): only the doer's visible code comments on this pull request reach the
	// service, so a location in its errors can't come from another pull request or someone's draft
	if len(comments) != len(commentIDs) || slices.ContainsFunc(comments, func(c *issues_model.Comment) bool {
		return c.IssueID != issue.ID || c.Type != issues_model.CommentTypeCode ||
			(c.Review != nil && c.Review.Type == issues_model.ReviewTypePending && c.Review.ReviewerID != ctx.Doer.ID)
	}) {
		notFound()
		return
	}

	_, err = files_service.ApplySuggestions(ctx, ctx.Doer, issue.PullRequest, comments, form.HeadCommitID, form.Message)
	if err != nil {
		applySuggestionError(ctx, issue.PullRequest.HeadBranch, err)
		return
	}
	ctx.JSONOK()
}

// applySuggestionError answers a refused Apply. Messages are plain text (TrString), since the page shows them
// with textContent: hook output must never become HTML.
func applySuggestionError(ctx *context.Context, headBranch string, err error) {
	var errProtected files_service.ErrSuggestionProtectedBranch
	var errPushRejected *git.ErrPushRejected
	var errOverlap files_service.ErrSuggestionsOverlap
	location := func(c *issues_model.Comment) string { return fmt.Sprintf("%s:%d", c.TreePath, c.Line) }
	// a batch names the suggestion it stopped at (#159 AC3) inside the sentence (#214 AC4); a single Apply has no
	// ErrSuggestionAt and keeps its messages
	at, isAt := errors.AsType[files_service.ErrSuggestionAt](err)
	tr := func(key string) string {
		if isAt {
			return ctx.Locale.TrString(key+"_at", location(at.Comment))
		}
		return ctx.Locale.TrString(key)
	}
	switch {
	case errors.Is(err, files_service.ErrSuggestionNotApplicable) && isAt:
		ctx.JSONError(tr("repo.diff.suggestion.not_applicable")) // #214 AC1: the handler let only visible comments through
	case errors.Is(err, files_service.ErrSuggestionNotApplicable):
		ctx.NotFound(err)
	case errors.Is(err, files_service.ErrSuggestionPermission):
		ctx.HTTPError(http.StatusForbidden) // AC2
	case errors.Is(err, files_service.ErrSuggestionPullClosed):
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.pull_closed")) // AC5
	case errors.Is(err, files_service.ErrSuggestionHeadMoved), git.IsErrPushOutOfDate(err):
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.head_moved")) // AC4
	case errors.Is(err, files_service.ErrSuggestionOutdated):
		ctx.JSONError(tr("repo.diff.suggestion.outdated")) // AC3
	case errors.Is(err, files_service.ErrSuggestionAlreadyApplied):
		ctx.JSONError(tr("repo.diff.suggestion.already_applied")) // #157 AC2, #159 AC10
	case errors.Is(err, files_service.ErrSuggestionNoChange):
		ctx.JSONError(tr("repo.diff.suggestion.no_change")) // AC10
	case errors.Is(err, files_service.ErrSuggestionBatchEmpty):
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.batch_empty")) // #159 AC12
	case errors.Is(err, files_service.ErrSuggestionBatchTooLarge):
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.batch_too_large", files_service.MaxSuggestionBatch)) // #159 AC14
	case errors.Is(err, files_service.ErrSuggestionBatchDuplicate):
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.batch_duplicate")) // #159 AC13
	case errors.As(err, &errOverlap): // #159 AC2, naming the pair in request order (#214 AC3)
		ctx.JSONError(ctx.Locale.TrString("repo.diff.suggestion.batch_overlap_at", location(errOverlap.First), location(errOverlap.Second)))
	case errors.As(err, &errProtected):
		ctx.JSONError(ctx.Locale.TrString("repo.editor.cannot_commit_to_protected_branch", errProtected.Branch)) // AC6, the web editor's message
	case files_service.IsErrUserCannotCommit(err), pull_service.IsErrFilePathProtected(err):
		// what the AC6 pre-check doesn't cover: required signed commits and protected file patterns
		ctx.JSONError(ctx.Locale.TrString("repo.editor.cannot_commit_to_protected_branch", headBranch))
	case errors.As(err, &errPushRejected):
		if errPushRejected.Message == "" {
			ctx.JSONError(ctx.Locale.TrString("repo.editor.push_rejected_no_message"))
		} else {
			ctx.JSONError(ctx.Locale.TrString("repo.editor.push_rejected") + "\n" + errPushRejected.Message) // a pre-receive hook
		}
	default:
		ctx.ServerError("ApplySuggestion", err)
	}
}

// UpdateResolveConversation add or remove an Conversation resolved mark
func UpdateResolveConversation(ctx *context.Context) {
	origin := ctx.FormString("origin")
	action := ctx.FormString("action")
	commentID := ctx.FormInt64("comment_id")

	comment, err := issues_model.GetCommentByID(ctx, commentID)
	if err != nil {
		ctx.ServerError("GetIssueByID", err)
		return
	}

	if err = comment.LoadIssue(ctx); err != nil {
		ctx.ServerError("comment.LoadIssue", err)
		return
	}

	if comment.Issue.RepoID != ctx.Repo.Repository.ID {
		ctx.NotFound(errors.New("comment's repoID is incorrect"))
		return
	}

	var permResult bool
	if permResult, err = issues_model.CanMarkConversation(ctx, comment.Issue, ctx.Doer); err != nil {
		ctx.ServerError("CanMarkConversation", err)
		return
	}
	if !permResult {
		ctx.HTTPError(http.StatusForbidden)
		return
	}

	if !comment.Issue.IsPull {
		ctx.HTTPError(http.StatusBadRequest)
		return
	}

	if action == "Resolve" || action == "UnResolve" {
		err = issues_model.MarkConversation(ctx, comment, ctx.Doer, action == "Resolve")
		if err != nil {
			ctx.ServerError("MarkConversation", err)
			return
		}
	} else {
		ctx.HTTPError(http.StatusBadRequest)
		return
	}

	renderConversation(ctx, comment, origin)
}

func renderConversation(ctx *context.Context, comment *issues_model.Comment, origin string) {
	ctx.Data["PageIsPullFiles"] = origin == "diff"

	showOutdatedComments := origin == "timeline" || GetShowOutdatedComments(ctx)
	comments, err := issues_model.FetchCodeCommentsByLine(ctx, comment.Issue, ctx.Doer, comment.TreePath, comment.Line, showOutdatedComments)
	if err != nil {
		ctx.ServerError("FetchCodeCommentsByLine", err)
		return
	}
	if len(comments) == 0 {
		// if the comments are empty (deleted, outdated, etc), it's better to tell the users that it is outdated
		ctx.HTML(http.StatusOK, tplConversationOutdated)
		return
	}

	if err := comments.LoadAttachments(ctx); err != nil {
		ctx.ServerError("LoadAttachments", err)
		return
	}

	ctx.Data["IsAttachmentEnabled"] = setting.Attachment.Enabled
	upload.AddUploadContext(ctx, "comment")

	ctx.Data["comments"] = comments
	if ctx.Data["CanMarkConversation"], err = issues_model.CanMarkConversation(ctx, comment.Issue, ctx.Doer); err != nil {
		ctx.ServerError("CanMarkConversation", err)
		return
	}
	ctx.Data["Issue"] = comment.Issue
	if err = comment.Issue.LoadPullRequest(ctx); err != nil {
		ctx.ServerError("comment.Issue.LoadPullRequest", err)
		return
	}
	pullHeadCommitID, err := ctx.Repo.GitRepo.GetRefCommitID(comment.Issue.PullRequest.GetGitHeadRefName())
	if err != nil {
		ctx.ServerError("GetRefCommitID", err)
		return
	}
	ctx.Data["AfterCommitID"] = pullHeadCommitID
	prepareSuggestionApply(ctx, comment.Issue) // a newly posted suggestion gets its button without a reload
	ctx.Data["CanBlockUser"] = func(blocker, blockee *user_model.User) bool {
		return user_service.CanBlockUser(ctx, ctx.Doer, blocker, blockee)
	}

	switch origin {
	case "diff":
		ctx.HTML(http.StatusOK, tplDiffConversation)
	case "timeline":
		ctx.HTML(http.StatusOK, tplTimelineConversation)
	default:
		ctx.HTTPError(http.StatusBadRequest, "Unknown origin: "+origin)
	}
}

// SubmitReview creates a review out of the existing pending review or creates a new one if no pending review exist
func SubmitReview(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.SubmitReviewForm)
	issue := GetActionIssue(ctx)
	if ctx.Written() {
		return
	}
	if !issue.IsPull {
		return
	}
	if ctx.HasError() {
		ctx.Flash.Error(ctx.GetErrMsg())
		ctx.JSONRedirect(fmt.Sprintf("%s/pulls/%d/files", ctx.Repo.RepoLink, issue.Index))
		return
	}

	reviewType := form.ReviewType()
	switch reviewType {
	case issues_model.ReviewTypeUnknown:
		ctx.ServerError("ReviewType", fmt.Errorf("unknown ReviewType: %s", form.Type))
		return

	// can not approve/reject your own PR
	case issues_model.ReviewTypeApprove, issues_model.ReviewTypeReject:
		if issue.IsPoster(ctx.Doer.ID) {
			var translated string
			if reviewType == issues_model.ReviewTypeApprove {
				translated = ctx.Locale.TrString("repo.issues.review.self.approval")
			} else {
				translated = ctx.Locale.TrString("repo.issues.review.self.rejection")
			}

			ctx.Flash.Error(translated)
			ctx.JSONRedirect(fmt.Sprintf("%s/pulls/%d/files", ctx.Repo.RepoLink, issue.Index))
			return
		}
	}

	var attachments []string
	if setting.Attachment.Enabled {
		attachments = form.Files
	}

	_, comm, err := pull_service.SubmitReview(ctx, ctx.Doer, ctx.Repo.GitRepo, issue, reviewType, form.Content, form.CommitID, attachments)
	if err != nil {
		if issues_model.IsContentEmptyErr(err) {
			ctx.Flash.Error(ctx.Tr("repo.issues.review.content.empty"))
			ctx.JSONRedirect(fmt.Sprintf("%s/pulls/%d/files", ctx.Repo.RepoLink, issue.Index))
		} else if errors.Is(err, pull_service.ErrSubmitReviewOnClosedPR) {
			ctx.Status(http.StatusUnprocessableEntity)
		} else {
			ctx.ServerError("SubmitReview", err)
		}
		return
	}
	ctx.JSONRedirect(fmt.Sprintf("%s/pulls/%d#%s", ctx.Repo.RepoLink, issue.Index, comm.HashTag()))
}

// DismissReview dismissing stale review by repo admin
func DismissReview(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.DismissReviewForm)
	comm, err := pull_service.DismissReview(ctx, form.ReviewID, ctx.Repo.Repository.ID, form.Message, ctx.Doer, true, true)
	if err != nil {
		if pull_service.IsErrDismissRequestOnClosedPR(err) {
			ctx.Status(http.StatusForbidden)
			return
		}
		ctx.ServerError("pull_service.DismissReview", err)
		return
	}

	ctx.Redirect(fmt.Sprintf("%s/pulls/%d#%s", ctx.Repo.RepoLink, comm.Issue.Index, comm.HashTag()))
}

// viewedFilesUpdate Struct to parse the body of a request to update the reviewed files of a PR
// If you want to implement an API to update the review, simply move this struct into modules.
type viewedFilesUpdate struct {
	Files         map[string]bool `json:"files"`
	HeadCommitSHA string          `json:"headCommitSHA"`
}

func UpdateViewedFiles(ctx *context.Context) {
	// Find corresponding PR
	issue, ok := getPullInfo(ctx)
	if !ok {
		return
	}
	pull := issue.PullRequest

	var data *viewedFilesUpdate
	err := json.NewDecoder(ctx.Req.Body).Decode(&data)
	if err != nil {
		log.Warn("Attempted to update a review but could not parse request body: %v", err)
		ctx.Resp.WriteHeader(http.StatusBadRequest)
		return
	}

	// Expect the review to have been now if no head commit was supplied
	if data.HeadCommitSHA == "" {
		data.HeadCommitSHA = pull.HeadCommitID
	}

	updatedFiles := make(map[string]pull_model.ViewedState, len(data.Files))
	for file, viewed := range data.Files {
		// Only unviewed and viewed are possible, has-changed can not be set from the outside
		state := pull_model.Unviewed
		if viewed {
			state = pull_model.Viewed
		}
		updatedFiles[file] = state
	}

	if _, err := pull_model.UpdateReviewState(ctx, ctx.Doer.ID, pull.ID, data.HeadCommitSHA, updatedFiles); err != nil {
		ctx.ServerError("UpdateReview", err)
	}
}

// UpdatePullReviewRequest add or remove review request
func UpdatePullReviewRequest(ctx *context.Context) {
	issues := getActionIssues(ctx)
	if ctx.Written() {
		return
	}

	reviewID := ctx.FormInt64("id")
	action := ctx.FormString("action")

	// TODO: Not support 'clear' now
	if action != "attach" && action != "detach" {
		ctx.Status(http.StatusForbidden)
		return
	}

	for _, issue := range issues {
		if err := issue.LoadRepo(ctx); err != nil {
			ctx.ServerError("issue.LoadRepo", err)
			return
		}

		if !issue.IsPull {
			log.Warn(
				"UpdatePullReviewRequest: refusing to add review request for non-PR issue %-v#%d",
				issue.Repo, issue.Index,
			)
			ctx.Status(http.StatusForbidden)
			return
		}
		if reviewID < 0 {
			// negative reviewIDs represent team requests
			if err := issue.Repo.LoadOwner(ctx); err != nil {
				ctx.ServerError("issue.Repo.LoadOwner", err)
				return
			}

			if !issue.Repo.Owner.IsOrganization() {
				log.Warn(
					"UpdatePullReviewRequest: refusing to add team review request for %s#%d owned by non organization UID[%d]",
					issue.Repo.FullName(), issue.Index, issue.Repo.ID,
				)
				ctx.Status(http.StatusForbidden)
				return
			}

			team, err := organization.GetTeamByID(ctx, -reviewID)
			if err != nil {
				ctx.ServerError("GetTeamByID", err)
				return
			}

			if team.OrgID != issue.Repo.OwnerID {
				log.Warn(
					"UpdatePullReviewRequest: refusing to add team review request for UID[%d] team %s to %s#%d owned by UID[%d]",
					team.OrgID, team.Name, issue.Repo.FullName(), issue.Index, issue.Repo.ID)
				ctx.Status(http.StatusForbidden)
				return
			}

			_, err = issue_service.TeamReviewRequest(ctx, issue, ctx.Doer, team, action == "attach")
			if err != nil {
				if issues_model.IsErrNotValidReviewRequest(err) {
					log.Warn(
						"UpdatePullReviewRequest: refusing to add invalid team review request for UID[%d] team %s to %s#%d owned by UID[%d]: Error: %v",
						team.OrgID, team.Name, issue.Repo.FullName(), issue.Index, issue.Repo.ID,
						err,
					)
					ctx.Status(http.StatusForbidden)
					return
				}
				ctx.ServerError("TeamReviewRequest", err)
				return
			}
			continue
		}

		reviewer, err := user_model.GetUserByID(ctx, reviewID)
		if err != nil {
			if user_model.IsErrUserNotExist(err) {
				log.Warn(
					"UpdatePullReviewRequest: requested reviewer [%d] for %-v to %-v#%d is not exist: Error: %v",
					reviewID, issue.Repo, issue.Index,
					err,
				)
				ctx.Status(http.StatusForbidden)
				return
			}
			ctx.ServerError("GetUserByID", err)
			return
		}

		_, err = issue_service.ReviewRequest(ctx, issue, ctx.Doer, &ctx.Repo.Permission, reviewer, action == "attach")
		if err != nil {
			if issues_model.IsErrNotValidReviewRequest(err) {
				log.Warn(
					"UpdatePullReviewRequest: refusing to add invalid review request for %-v to %-v#%d: Error: %v",
					reviewer, issue.Repo, issue.Index,
					err,
				)
				ctx.Status(http.StatusForbidden)
				return
			}
			if issues_model.IsErrReviewRequestOnClosedPR(err) {
				ctx.Status(http.StatusForbidden)
				return
			}
			ctx.ServerError("ReviewRequest", err)
			return
		}
	}

	ctx.JSONOK()
}
