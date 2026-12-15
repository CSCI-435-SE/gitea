// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package feed

import (
	"cmp"
	"slices"
	"strconv"

	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	access_model "gitea.dev/models/perm/access"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unit"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/optional"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/timeutil"
	"gitea.dev/modules/translation"
	"gitea.dev/services/context"
	feed_service "gitea.dev/services/feed"
)

// UserDeadlinesICalLink is the path of a user's personal deadline feed, without the calendar token
func UserDeadlinesICalLink(u *user_model.User) string {
	return u.HomeLink() + "/-/deadlines.ics"
}

// UserDeadlinesICal serves the deadlines of the issues and pull requests assigned to the user, across repositories
func UserDeadlinesICal(ctx *context.Context) {
	// only the owner's own calendar token opens it: never a browser session, nor anyone else's token, a site admin's included
	if !signedInByCalendarToken(ctx) || ctx.Doer.ID != ctx.ContextUser.ID {
		ctx.NotFound(nil)
		return
	}
	now := timeutil.TimeStampNow()
	issues, repos, err := assignedICalIssues(ctx, ctx.Doer, parseICalState(ctx.FormString("state")), now)
	if err != nil {
		ctx.ServerError("assignedICalIssues", err)
		return
	}
	icalRepos := make(map[int64]feed_service.ICalRepo, len(repos))
	for id, repo := range repos {
		icalRepos[id] = feed_service.ICalRepo{FullName: repo.FullName(), URL: repo.HTMLURL(ctx)}
	}
	writeICal(ctx, feed_service.IssuesICal(feed_service.ICalOptions{
		Name:     translation.NewLocale(ctx.Doer.Language).TrString("user.ical.deadlines_of", ctx.Doer.Name), // private, so the owner's language
		Domain:   setting.Domain,
		Location: setting.DefaultUILocation,
		Now:      now.AsTime(),
		Repos:    icalRepos,
	}, issues))
}

// assignedICalIssues returns at most ICalMaxItems issues and pull requests assigned to the user with a deadline,
// closest to now first, from the repositories whose issues or pull requests the user can still read
func assignedICalIssues(ctx *context.Context, doer *user_model.User, isClosed optional.Option[bool], now timeutil.TimeStamp) (issues_model.IssueList, map[int64]*repo_model.Repository, error) {
	repoIDs, err := issues_model.GetRepoIDsWithAssignedDeadlines(ctx, doer.ID, isClosed)
	if err != nil {
		return nil, nil, err
	}
	repos, err := repo_model.GetRepositoriesMapByIDs(ctx, repoIDs)
	if err != nil {
		return nil, nil, err
	}
	// assignee rows outlive lost access (a team losing the repository or a unit), so permission is checked on every fetch
	var issueRepoIDs, pullRepoIDs []int64
	for _, id := range repoIDs {
		repo, ok := repos[id]
		if !ok {
			continue
		}
		perm, err := access_model.GetDoerRepoPermission(ctx, repo, doer)
		if err != nil {
			return nil, nil, err
		}
		if perm.CanRead(unit.TypeIssues) {
			issueRepoIDs = append(issueRepoIDs, id)
		}
		if perm.CanRead(unit.TypePullRequests) {
			pullRepoIDs = append(pullRepoIDs, id)
		}
	}

	var issues issues_model.IssueList
	for _, q := range []struct {
		repoIDs []int64
		isPull  bool
	}{{issueRepoIDs, false}, {pullRepoIDs, true}} {
		if len(q.repoIDs) == 0 {
			continue // empty RepoIDs filters by no repository, which would leak rows from unreadable ones
		}
		found, err := issues_model.Issues(ctx, &issues_model.IssuesOptions{
			Paginator:             &db.ListOptions{Page: 1, PageSize: ICalMaxItems},
			RepoIDs:               q.repoIDs,
			AssigneeID:            strconv.FormatInt(doer.ID, 10),
			IsClosed:              isClosed,
			IsPull:                optional.Some(q.isPull),
			HasDeadline:           optional.Some(true),
			SortType:              "closestdeadline",
			DeadlineReferenceUnix: int64(now),
		})
		if err != nil {
			return nil, nil, err
		}
		issues = append(issues, found...)
	}
	sortByClosestDeadline(issues, now)
	return issues[:min(len(issues), ICalMaxItems)], repos, nil
}

// sortByClosestDeadline orders as the "closestdeadline" query does, so the merged list keeps the same rows on ties
func sortByClosestDeadline(issues issues_model.IssueList, now timeutil.TimeStamp) {
	distance := func(issue *issues_model.Issue) int64 {
		d := int64(issue.DeadlineUnix - now)
		return max(d, -d)
	}
	slices.SortFunc(issues, func(a, b *issues_model.Issue) int {
		return cmp.Or(cmp.Compare(distance(a), distance(b)), cmp.Compare(a.ID, b.ID))
	})
}
