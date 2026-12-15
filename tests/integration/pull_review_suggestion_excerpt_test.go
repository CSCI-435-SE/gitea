// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/modules/timeutil"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Suggestions revealed by "Expand" on the Files tab get the same Apply data as after a reload (#211). Uses
// fixture pull request user2/repo1 #3 (head branch2), whose README.md has "And change for branch2" on line 5.
func TestPullReviewSuggestionExcerpt(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, u *url.URL) {
		const branch2Head = "985f0301dba5e7b34be866819cd15ad3d8f508ee" // tests/gitea-repositories-meta/user2/repo1.git
		comment := func(t *testing.T, applied bool) int64 {
			c := &issues_model.Comment{
				Type: issues_model.CommentTypeCode, IssueID: 3, PosterID: 4, TreePath: "README.md", Line: 5,
				Patch:   "@@ -1,3 +1,6 @@\n # repo1\n \n-Description for repo1\n+Description for repo1\n+\n+And change for branch2",
				Content: "```suggestion\nAnd a change for branch2\n```",
			}
			if applied { // kept its line and added one below it, so it is not outdated (#211 AC3)
				c.Content = "```suggestion\nAnd change for branch2\nand another\n```"
				c.SuggestionAppliedByID, c.SuggestionAppliedCommit, c.SuggestionAppliedUnix = 2, branch2Head, timeutil.TimeStampNow()
			}
			require.NoError(t, db.Insert(t.Context(), c))
			return c.ID
		}
		suggestion := comment(t, false)
		applied := comment(t, true)

		// the Expand link of the collapsed lines 1-6, as RenderBlobExcerptButtons builds it, plus the PR's index
		excerptURL := "/user2/repo1/blob_excerpt/" + branch2Head + "?last_left=0&last_right=0&left=7&right=7&left_hunk_size=0&right_hunk_size=0&path=README.md&style=unified&direction="
		expand := func(t *testing.T, session *TestSession, pullIndex string) *HTMLDoc {
			req := NewRequest(t, "GET", excerptURL+pullIndex)
			if session == nil {
				return NewHTMLParser(t, MakeRequest(t, req, http.StatusOK).Body)
			}
			return NewHTMLParser(t, session.MakeRequest(t, req, http.StatusOK).Body)
		}
		markup := func(t *testing.T, doc *HTMLDoc, commentID int64) *goquery.Selection {
			sel := doc.Find(fmt.Sprintf("#issuecomment-%d .render-content.markup", commentID))
			require.Equal(t, 1, sel.Length(), "the comment is revealed")
			return sel
		}
		suggestionAttrs := func(sel *goquery.Selection) map[string]string {
			attrs := map[string]string{}
			for _, a := range sel.Nodes[0].Attr {
				attrs[a.Key] = a.Val
			}
			return attrs
		}

		owner := loginUser(t, "user2")

		t.Run("AC1 someone who can push gets Apply and the batch toggle with the PR's head", func(t *testing.T) {
			sel := markup(t, expand(t, owner, "&pull_issue_index=3"), suggestion)
			assert.Equal(t, fmt.Sprintf("/user2/repo1/pulls/3/files/reviews/comments/%d/apply", suggestion), sel.AttrOr("data-suggestion-apply-url", ""))
			assert.Equal(t, branch2Head, sel.AttrOr("data-suggestion-apply-head", ""))
			assert.Equal(t, "/user2/repo1/pulls/3/files/reviews/comments/apply", sel.AttrOr("data-suggestion-batch-url", ""))
		})

		t.Run("AC4 the revealed comment carries the same Apply data as the Files tab", func(t *testing.T) {
			filesTab := NewHTMLParser(t, owner.MakeRequest(t, NewRequest(t, "GET", "/user2/repo1/pulls/3/files"), http.StatusOK).Body)
			assert.Equal(t, suggestionAttrs(markup(t, filesTab, suggestion)), suggestionAttrs(markup(t, expand(t, owner, "&pull_issue_index=3"), suggestion)))
		})

		t.Run("AC3 an applied suggestion that is not outdated links its commit", func(t *testing.T) {
			doc := expand(t, owner, "&pull_issue_index=3")
			markup(t, doc, applied)
			marker, err := doc.Find(fmt.Sprintf("#issuecomment-%d template.markup-suggestion-applied", applied)).Html()
			require.NoError(t, err)
			assert.Contains(t, marker, fmt.Sprintf(`href="/user2/repo1/commit/%s"`, branch2Head))
		})

		t.Run("AC2 someone who cannot push gets neither", func(t *testing.T) {
			sel := markup(t, expand(t, loginUser(t, "user4"), "&pull_issue_index=3"), suggestion)
			assert.NotEmpty(t, sel.AttrOr("data-suggestion-original", ""))
			assert.False(t, sel.Is("[data-suggestion-apply-url]"))
			assert.False(t, sel.Is("[data-suggestion-batch-url]"))
		})

		t.Run("AC2 a signed-out viewer gets neither", func(t *testing.T) {
			sel := markup(t, expand(t, nil, "&pull_issue_index=3"), suggestion)
			assert.False(t, sel.Is("[data-suggestion-apply-url]"))
		})

		t.Run("AC5 an Expand outside a pull request shows no comments", func(t *testing.T) {
			doc := expand(t, owner, "")
			assert.Zero(t, doc.Find(".comment").Length())
			assert.Zero(t, doc.Find("[data-suggestion-apply-url]").Length())
		})

		t.Run("AC2 a closed pull request gets neither", func(t *testing.T) { // last: it closes the fixture PR
			_, err := db.GetEngine(t.Context()).ID(3).Cols("is_closed").Update(&issues_model.Issue{IsClosed: true})
			require.NoError(t, err)
			sel := markup(t, expand(t, owner, "&pull_issue_index=3"), suggestion)
			assert.False(t, sel.Is("[data-suggestion-apply-url]"))
		})
	})
}
