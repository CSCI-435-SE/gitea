# Final Report: Sprint 4

**Team Name:** GiCoffee

**Team member names:** Vishav Chopra (vvchopra), Carson Rackley (CarsonRackley), Arjun Bhat (arjunsb26), Aman Bhoot (ab-wm), Jack Donohue (Jack-Donohue), Ethan Turner (controlled-opposition)

**Project Name:** Gitea

**Project Link:** [https://github.com/CSCI-435-SE/gitea](https://github.com/CSCI-435-SE/gitea)

## Sprint Overview

Sprint 4 (Nov 24 – Dec 15) was the last sprint. Its goal was to finish the team feature, close the Sprint 3 carryovers and ship the final release. The work fell into three parts:

- **Finishing the team feature, code suggestions in pull request reviews (#151).** S9 (#203) added applying several suggestions through the API and showing their applied state there. Two bugs found while reviewing and testing the feature were fixed: suggestions revealed by "Expand" on the Files tab had no Apply button (#211), and a batch Apply answered "An error occurred" instead of naming the suggestion it refused (#214). #151 was closed on Dec 15.
- **The calendar feeds left over from Sprint 2's #36.** #101 added a revocable calendar token, so calendar apps can subscribe to private repositories' milestone, issue and pull request feeds. #102 built on it with one personal feed of every deadline assigned to the user, across all their repositories.
- **Hardening the test suites.** Three flaky tests or data races were fixed: the Vitest shortcut pairing (#171), the mocked clock under the race detector (#185), and a deadlock on MSSQL when a comment is posted during a push (#195). A race at integration test startup (#207): TODO.

8 of the 9 issues on the milestone are closed, each by a merged PR. #207: TODO.

**If #207 is not merged by the Dec 15, 11:59 PM deadline:** every TODO for #207 in this report means it was not done this sprint, and arjunsb26's session count (AI Tool Usage) is the number of logs in his Sprint 4 folder, 0 if it is empty. Its spec was reviewed on Dec 14 and its design revised on Dec 15, but the fix was not merged, so it carries over (Future Work). No other issue or PR depends on it, and the rest of this report stands as written.

## Sprint 3 Carryovers

| Sprint 3 item | What happened in Sprint 4 |
| --- | --- |
| #171 Shortcut tests fail when two test files share a Vitest worker (moved from Sprint 3) | Done in PR #206 |
| #185 `TestRepoCalendar` fails under the race detector | Done in PR #208 |
| #195 The MSSQL failure in S3's integration test | Done in PR #209 |
| #101 and #102, the private and personal calendar feeds | Both taken and done, in PR #205 and PR #210 |
| Add the Apply check where "Expand" reveals more of a file (#192 review) | Done as #211 (PR #213) |
| Link #61 and #62 in the code comments of the two WebKit Tab-order skips | Not done: `aria-menu.test.ts:44` and `menus.test.ts:54` still give the reason but no issue link |

## Sprint Backlog

### Sprint 4 GitHub Milestone Link

[https://github.com/CSCI-435-SE/gitea/milestone/5](https://github.com/CSCI-435-SE/gitea/milestone/5)

### Why we chose these issues

- **Carryovers first.** #171, #185 and #195 were recorded at the end of Sprint 3 and went into the backlog first, as the course rules require. #101 and #102 had waited since Sprint 2.
- **Finishing the team feature.** S9 (#203) covered the last part of #151 that wasn't built: applying several suggestions through the API, and the applied state on `GET` that #160 (S7) had moved to Sprint 4. #211 and #214 were bugs found in the feature during the sprint, and were added when they were found, as the Sprint 4 page allows.
- **The lower scope minimum.** Sprint 4 asks each CSCI 435 member for one medium issue or the same points, and any kind of issue counts. CarsonRackley reached it with two small hardening issues, and vvchopra and Jack-Donohue each took a second issue found during the sprint.
- **Hardening.** #207 was found by Jack-Donohue while checking #185 under the race detector, and was taken by arjunsb26.

### Table of Issues

Estimated points come from each issue's scope label, as in earlier sprints: small = 1, medium = 2.

| Issue Title | Issue Owner | Estimated Points | Scope | Status |
| --- | --- | --- | --- | --- |
| #101 Subscribe to private repository calendar feeds with a revocable calendar token | ab-wm | 2 | Medium | Done (PR #205) |
| #102 Subscribe to one personal deadline feed across all my repositories | vvchopra | 2 | Medium | Done (PR #210) |
| #211 Suggestions revealed by "Expand" on the Files tab have no Apply button | vvchopra | 1 | Small | Done (PR #213) |
| #203 S9. Apply several suggestions and read their applied state through the API | controlled-opposition | 2 | Medium | Done (PR #204) |
| #214 Batch Apply says "An error occurred" for a suggestion it can't apply, and loads each comment with its own queries | Jack-Donohue | 2 | Medium | Done (PR #215) |
| #185 Integration tests that mock the clock fail under the race detector | Jack-Donohue | 1 | Small | Done (PR #208) |
| #171 Shortcut tests fail when shortcut.test.ts and repo-issue-edit.test.ts share a Vitest worker | CarsonRackley | 1 | Small | Done (PR #206) |
| #195 TestPullReviewApplySuggestion fails intermittently on MSSQL | CarsonRackley | 1 | Small | Done (PR #209) |
| #207 Integration tests can fail under the race detector at startup | arjunsb26 | 1 | Small | TODO |
| #151 Code suggestions in pull request reviews | Team | — | Large (parent of S1–S9, #211, #214) | Done |

## Requirements & Design

### Were specs complete before coding started?

Yes. Every issue has a "Spec reviewed" comment from a teammate that says what was checked (each AC, the cases considered and the scope), posted before the PR's first commit:

- **#101** was reviewed by arjunsb26 on Nov 25 and re-reviewed twice on Nov 30, before PR #205's first commit that evening.
- **#102** was reviewed by Jack-Donohue on Dec 1 and re-reviewed on Dec 7, the day before PR #210's first commit.
- **#171** (ab-wm), **#185** (CarsonRackley) and **#195** (controlled-opposition) were reviewed on Dec 1, and their PRs started on Dec 3.
- **#203** was reviewed by ab-wm on the evening of Dec 1, before PR #204's first commit.
- **#211** was reviewed by CarsonRackley on Dec 14, with a re-review the same afternoon, before PR #213's first commit.
- **#214** was reviewed by controlled-opposition on Dec 14 and re-reviewed after Jack-Donohue's reply, an hour before PR #215's first commit.
- **#207** was reviewed by CarsonRackley on Dec 14 (changes needed), and arjunsb26 revised the design on Dec 15. Re-review: TODO.

**Surprises:**

- **Testing a spec's design before approving it.** For #207, running the proposed design showed that integration tests crash at startup: the fixtures hook ran before its loader existed. For #211, testing the one-line fix found a case AC3 didn't cover: a suggestion that keeps its line stays visible after Expand. Both were fixed in the spec, before any PR.
- **A review found a security gap.** Running #101's branch with `TWO_FACTOR_AUTH = enforced` showed that the calendar token got around the instance-wide 2FA requirement. ab-wm fixed it in the PR (08361a12c8) before it merged.
- **Flaky tests needed the right database to reproduce.** #195 only failed on MSSQL. Reproducing it on a local SQL Server showed a deadlock between a review submit and a push sync, not a timing problem in the test.

### Key design decisions

Every issue records at least one decision with two or more alternatives in its Design Decision section (D3).

- **#101:** The calendar token is stored encrypted with the instance's secret key, so the settings page can show it again, and as a hash that a feed request looks it up by. It is passed as a `calendar_token` URL parameter that nothing else in Gitea reads, and it is its own sign-in method that only the feed routes accept, so no other page can be opened with it.
- **#102:** The feed lives at `/{username}/-/deadlines.ics`, in Gitea's reserved `/-/` segment, because `deadlines.ics` is a valid repository name. The handler checks the user's permission on each repository with the same check the repository feeds use, then queries the rows, rather than trusting one joined query.
- **#203 (S9):** One new endpoint, `POST /repos/{owner}/{repo}/pulls/{index}/suggestions/apply`, calls S6's `ApplySuggestions`. The applied state is three flat fields on `PullReviewComment`, as #160 promised, rather than a nested object.
- **#211:** `ExcerptBlob` calls the same `prepareSuggestionApply` the Files tab uses, rather than a separate check for revealed lines.
- **#214:** A new `GetCommentsByIDs` loads the batch's comments in one query, in request order, rather than adding an ID filter to the shared `FindCommentsOptions`.
- **#171:** `initGlobalShortcut()` adds its listeners only once, rather than turning off Vitest's shared `document`.
- **#185:** The mocked time is an `atomic.Int64` of Unix seconds, keeping the `MockSet` and `MockUnset` signatures, rather than a mutex.
- **#195:** `SubmitReview` deletes the reviewer's review request before updating their review, the order `CreateReview` already uses, rather than retrying on deadlock.
- **#207:** The fixtures hook is added to each engine when `InitEngine` creates it, before any cron task can query, and the fixtures loader is an atomic pointer the hook skips while it is nil, rather than turning off run-at-start cron tasks in tests.

## Completed Issues

| Issue Title | Issue Owner | Parent | PR Link | PR Author | PR Reviewer(s) | PR Status | Description |
| --- | --- | --- | --- | --- | --- | --- | --- |
| #203 S9 Batch apply through the API | controlled-opposition | #151 | [#204](https://github.com/CSCI-435-SE/gitea/pull/204) | controlled-opposition | ab-wm | Merged | Applies several suggestions in one commit through the API, and API review comments show whether, by whom and in which commit a suggestion was applied |
| #101 Private calendar feeds | ab-wm | #36 | [#205](https://github.com/CSCI-435-SE/gitea/pull/205) | ab-wm | CarsonRackley | Merged | A revocable calendar token, created in user settings, lets calendar apps subscribe to private repositories' milestone, issue and pull request feeds |
| #171 Shortcut listeners added once | CarsonRackley | — | [#206](https://github.com/CSCI-435-SE/gitea/pull/206) | CarsonRackley | ab-wm | Merged | The global shortcut listeners are added only once, so a shortcut can't fire twice and the Vitest pairing no longer fails |
| #185 Mocked clock in an atomic | Jack-Donohue | — | [#208](https://github.com/CSCI-435-SE/gitea/pull/208) | Jack-Donohue | arjunsb26 | Merged | Tests that mock the clock no longer race with background readers under `-race` |
| #195 MSSQL deadlock | CarsonRackley | — | [#209](https://github.com/CSCI-435-SE/gitea/pull/209) | CarsonRackley | arjunsb26 | Merged | Submitting a review no longer deadlocks with a push sync on MSSQL, so a comment posted right after an Apply doesn't get a 500 |
| #102 Personal deadline feed | vvchopra | #36 | [#210](https://github.com/CSCI-435-SE/gitea/pull/210) | vvchopra | controlled-opposition | Merged | One calendar feed of every issue and pull request deadline assigned to the user, across the repositories they can read, opened with #101's token |
| #211 Apply on revealed lines | vvchopra | #151 | [#213](https://github.com/CSCI-435-SE/gitea/pull/213) | vvchopra | controlled-opposition | Merged | Suggestions revealed by "Expand" on the Files tab get Apply and Add to batch, for viewers who can push |
| #214 Batch Apply errors | Jack-Donohue | #151 | [#215](https://github.com/CSCI-435-SE/gitea/pull/215) | Jack-Donohue | ab-wm | Merged | A refused batch names the suggestion that stopped it, and the batch's comments load in bulk |
| #207 Fixtures hook at startup | arjunsb26 | — | TODO | TODO | TODO | TODO | The fixtures hook is on the engine before cron tasks start, so integration test startup has no data race |

Every code PR above has `Closes #<N>`, is on the `Sprint 4` milestone, has `## Test Evidence` and `## Tech Debt` sections, and was merged after a teammate approved its latest commit. Each has a rubric review that states what was checked (D4); on #205 that review requested changes, and the re-approval after the fix only said the changes looked good. CodeRabbit also commented on every code PR as an automated first pass.

Other PRs merged this sprint, outside the issue table:

- Course setup: #202 (Sprint 4 deliverables, rubrics and final presentation in the context docs)
- AI logs: #216, #217, #218
- This report

## Test Strategy

Tests were written against each acceptance criterion, with expected values taken from the criteria, the issue discussion or upstream behaviour, never from the code's output. Each PR's Test Evidence table maps every AC to its test and says which tests AI wrote.

- **Go unit tests:** #204, #205, #208, #209, #210, #213, #215, and #207's PR: TODO
- **Integration tests** through the full HTTP request path, on SQLite, MySQL, MSSQL and PostgreSQL in CI: #204, #205, #209, #210, #213, #215
- **Migration test:** #205 (the calendar token table)
- **Vitest:** #206
- **Race detector runs:** #208 ran the affected tests repeatedly under `-race`, as supporting evidence next to its unit test (below). #207: TODO.

Changes we couldn't fully test automatically:

- **Timing-dependent failures (#185, #195).** Clean CI runs alone don't prove a race or deadlock is gone. #185's unit test is reported by `-race` on every run without the fix, with repeated `-race` runs as supporting evidence. #195's deadlock was reproduced on a local SQL Server, and its integration test posts a review comment during a push sync.
- **#101's Copy button and confirmation dialogs** need a real browser clipboard and a person clicking through, so they were checked by hand in Chrome, as PR #205's Test Evidence records.
- **A real calendar app (#101, #102).** The tests check the iCalendar output and its headers, not how a particular calendar app shows it.

## Team Feature Status

The team feature is #151, code suggestions in pull request reviews: a reviewer suggests an exact change in a review comment, and the PR author applies it with one click. #151's own three criteria were a starting point. Its open questions were answered by the sub-issues S1–S9 and the two bug fixes, and their criteria are listed below, one row per criterion. The evidence for each is the row for that criterion in its PR's Test Evidence table.

| #151 acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given selected lines in a PR diff, when a reviewer adds a suggestion, then the comment shows the suggested change as a diff. | Works end to end | S1 (#154, PR #168), S2 (#155, PR #162), S5 (#158, PR #177) and S8 (#187, PR #198) |
| AC2: Given a suggestion, when the PR author applies it, then a commit with the change is added to the PR branch. | Works end to end | S3 (#156, PR #179), S6a (#189, PR #200), S6 (#159, PR #196), S7 and S9 in the API (PR #193, PR #204), and on revealed lines (#211, PR #213) |
| AC3: Given a user who can't push to the PR branch, when they try to apply a suggestion, then nothing is committed and they see why. | Works end to end | S3 AC2 (PR #179), S6 AC5 (PR #196), S7 AC3a (PR #193), #211 AC2 (PR #213) |

Two criteria moved between sub-issues: S6's AC15 (a range suggestion in a batch) moved to S6a, and S7's AC4 (the applied state on `GET`) moved to S9. Both are in the tables below.

<details>
<summary><b>S1 (#154)</b> Render `suggestion` blocks in review comments as a diff: 8 criteria, merged in PR #168</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a code comment on a new-side line whose body has one ```` ```suggestion ```` block, when the comment is shown in the Conversation or Files changed tab, then the block renders as a diff headed "Suggested change": the commented line as removed (red) and each line of the block as added (green), with indentation kept. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC1 |
| AC2: Given an empty ```` ```suggestion ```` block, when rendered, then it shows the commented line as removed and nothing added (a "delete this line" suggestion). | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC2 |
| AC3: Given a ```` ```suggestion ```` block in a plain issue or PR comment (not a code comment), when rendered, then it shows as an ordinary code block, not a diff. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC3 |
| AC4: Given a code comment with two or more suggestion blocks, when rendered, then each block renders as its own diff against the same commented line. (S3 decides whether to offer Apply.) | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC4 |
| AC5: Given suggestion content containing HTML such as `<script>alert(1)</script>`, when rendered, then it is shown as literal text and nothing is executed. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC5 |
| AC6: Given an outdated code comment (the branch moved and the comment is `Invalidated`), when rendered, then the diff is still shown against the line the reviewer originally commented on, next to the existing "Outdated" label. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC6 |
| AC7: Given a code comment on an old-side (deleted) line, or one whose stored diff context is missing, when rendered, then the suggestion block shows as an ordinary code block and the page has no errors. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC7 |
| AC8: Given a code comment with a suggestion is edited, when the edit is saved, then the updated block renders as a diff without reloading the page. | Works end to end | [PR #168](https://github.com/CSCI-435-SE/gitea/pull/168), Test Evidence row AC8 |

</details>

<details>
<summary><b>S2 (#155)</b> Add a "Suggest change" button to the diff comment form: 12 criteria, merged in PR #162</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given the code comment form opened on a new-side line (an added line, or an unchanged context line, including lines revealed by "expand"), in split or unified view, when the reviewer clicks "Suggest change", then the textarea contains a block made of a fence line ```` ```suggestion ````, the line's exact text (leading tabs and spaces kept, no `+` or space diff marker, no highlighting markup), and a closing fence. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC1 |
| AC2: Given the textarea already has text, when the reviewer clicks "Suggest change", then the block is inserted at the cursor (replacing any selected text), starts on a line of its own and is followed by a newline, and the text before and after it is kept. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC2 |
| AC3: Given the code comment form, when the reviewer clicks "Suggest change", then the textarea has focus and the cursor sits at the end of the line's text inside the block. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC3 |
| AC4: Given the line's text contains a run of N backticks with N ≥ 3 (for example ```` ```js ````), when the block is inserted, then both fences use N+1 backticks, so the block is not closed early. With fewer than 3 backticks in a row, the fences stay at 3. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC4 |
| AC5: Given an empty or whitespace-only line, when the block is inserted, then the block holds that line as is (an empty line or the same whitespace) between the fences. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC5 |
| AC6: Given the form opened on an old-side line (a deleted line, or the left column of a changed line in split view), when the form is shown, then the "Suggest change" button is not shown. If the customer's answer to question 5 on #151 allows old-side suggestions, this AC is updated before coding starts. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC6 |
| AC7: Given any markdown editor other than the code comment form (issue or PR conversation comment, review summary, editing an existing comment, a reply in an existing conversation), when it is shown, then it has no "Suggest change" button. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC7 |
| AC8: Given a visitor who is not signed in, or a repository that is archived, when the Files tab is shown, then there is no code comment form and so no button (behaviour unchanged, regression test). | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC8 |
| AC9: Given a merged or closed PR, when the reviewer opens the code comment form, then the button is shown and works as in AC1 (Gitea still allows code comments there). If the customer answers that suggestions on closed PRs should be blocked, this AC is updated before coding. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC9 |
| AC10: The button is a keyboard-focusable `<button>` with an accessible name and tooltip from a new locale key `repo.diff.comment.suggest_change` (English "Suggest change", added to `locale_en-US.json` only). | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC10 |
| AC11: Given a comment with a suggestion block, when it is submitted, then the stored comment content is exactly the textarea text (no server-side change to comment content). | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC11 |
| AC12: Given a block was already inserted, when the reviewer clicks "Suggest change" again, then a second block is inserted at the cursor and the first block is left as is. | Works end to end | [PR #162](https://github.com/CSCI-435-SE/gitea/pull/162), Test Evidence row AC12 |

</details>

<details>
<summary><b>S3 (#156)</b> Apply a single suggestion as a commit on the PR branch: 12 criteria, merged in PR #179</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a suggestion on a single line, in a review comment or a reply in its thread, and a user who can push to the head branch, when they apply it, then exactly one commit is added to the head branch that replaces only that line, exactly as #154's diff shows it (AC12). The form is prefilled with the default message "Apply suggestion from @<reviewer> on <file>" and can be edited: the commit uses the submitted message, or the default if the message is submitted empty. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC1 |
| AC2: Given a viewer who can't push to the head branch (read-only, or a fork PR without "Allow edits from maintainers"), when the PR is shown, then there is no Apply button, and a direct POST returns 403 and commits nothing (#151 AC3). A signed-out viewer sees no Apply button, and a direct POST redirects to sign-in and commits nothing. *Pending customer question 2 on #151; see Open Questions for the default.* | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC2 |
| AC3: Given the commented line's text at the current head differs from the line the suggestion was written against, or the file was deleted or renamed at head, or the line number is now past the end of the file, when someone applies it, then nothing is committed and they see "This suggestion is outdated: the code changed since it was written." | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC3 |
| AC4: Given the head branch moved between page load and Apply (someone pushed, or another suggestion was applied), when Apply is submitted with the old head SHA, then nothing is committed and they see "This branch has new commits since the page was loaded. Reload the page and try again." This holds whether or not the new commits touched the suggestion's file. The head SHA sent is the PR's head when the page loaded, even when the Files tab is showing a single earlier commit. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC4 |
| AC5: Given the PR is closed or merged, its head branch was deleted, or it was created with AGit flow (so it has no head branch), when the PR is shown, then there is no Apply button, and a direct POST commits nothing and returns 400 with "Suggestions can only be applied to an open pull request whose branch still exists." | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC5 |
| AC6: Given the head branch is protected against this user's push, when they apply, then nothing is committed and they see Gitea's existing message `Cannot commit to protected branch "<branch>".` (the same check and text as the web editor), not the raw pre-receive output. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC6 |
| AC7: Given a comment with zero or several suggestion blocks, or a comment on an old-side (deleted) line, which #154 AC7 renders as an ordinary code block, when shown, then there is no Apply button. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC7 |
| AC8: The commit's author and committer follow the customer's answer to question 1, and a test asserts them. *Pending customer question 1 on #151; see Open Questions for the default.* | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC8 |
| AC9: Given an outdated review comment (its code changed in a later push), when shown, then its suggestion has no Apply button. A POST from a page loaded before the change is handled by AC3/AC4. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC9 |
| AC10: Given a suggestion identical to the current line, when someone applies it, then no commit is made and they see "This suggestion makes no changes to the code." | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC10 |
| AC11: Given a file with CRLF line endings or no final newline, when a suggestion on it is applied, then the changed line keeps the file's line ending and the file's final-newline state is unchanged; no other byte of the file changes. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC11 |
| AC12: Given the suggestion block is empty, has one blank line, or has several lines, when it is applied, then the commit deletes the line, replaces it with a blank line, or replaces it with those lines in order, matching #154 AC2's diff. No line before or after it changes. | Works end to end | [PR #179](https://github.com/CSCI-435-SE/gitea/pull/179), Test Evidence row AC12 |

</details>

<details>
<summary><b>S4 (#157)</b> Record and show that a suggestion was applied: 10 criteria, merged in PR #192</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a suggestion was applied, when its comment is shown, then the suggestion's header shows "Applied by @<applier> in <short SHA>" and has no Apply button. The short SHA is Gitea's usual 10 characters, linked to `<base repo>/commit/<full SHA>`. This holds in the Conversation tab and in the Files tab whenever outdated comments are shown (the default). It holds for every viewer who can see the comment: signed out, without push access, and on a closed or merged PR. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC1 |
| AC2: Given an applied suggestion, when anyone POSTs Apply for it again, then nothing is committed and the response is 400 with "This suggestion has already been applied." This check runs right after S3's 404 checks (not applicable, or someone else's pending review) and before all of S3's other checks. So an applied suggestion gets this message even when the PR is closed, the head moved, the line is outdated or the user can't push. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC2 |
| AC3: Given an instance upgraded from a version without this feature, when existing review comments are shown, then they render as before, none is marked applied, and their suggestions can still be applied. A migration test checks that existing comment rows get the zero values. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC3 |
| AC4: Given the applying commit no longer exists in the base repository (force-pushed away and garbage-collected), when the comment is shown, then the marker still shows "Applied by" and the short SHA, unlinked. While the commit still exists, even after a force-push, it stays linked. For a fork PR, the link points at the base repository, which holds the PR's commits under `refs/pull/<index>/head`. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC4 |
| AC5: Given the comment is deleted after being applied, when the PR is viewed, then the commit stays on the branch and the Conversation and Files tabs render with no error. The timeline's "added 1 commit" entry is unchanged. Nothing else refers to the deleted comment. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC5 |
| AC6: Given a suggestion is applied, then its conversation stays as it was: an unresolved conversation is not resolved. *Pending customer question 3 on #151; see Open Questions.* | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC6 |
| AC7: Given the commit is pushed but saving the applied state fails, then Apply still reports success, because the commit is on the branch, and the error is logged. After the reload, the comment shows as Outdated without a marker. Applying it again is refused as outdated (S3 AC3) and commits nothing. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC7 |
| AC8: Given the applier's account is deleted later, when the comment is shown, then the marker reads "Applied by Ghost" with the SHA still shown, and nothing errors. This is Gitea's usual display for a deleted user. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC8 |
| AC9: Given the reviewer edits the comment after it was applied, even changing the suggestion, when it is shown, then the marker stays and there is no Apply button. To suggest something new, the reviewer posts a new comment. | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC9 |
| AC10: Given two people apply the same suggestion at the same time, then exactly one commit is made and the comment records that one commit. The other person gets S3's "This branch has new commits since the page was loaded" (S3 AC4). | Works end to end | [PR #192](https://github.com/CSCI-435-SE/gitea/pull/192), Test Evidence row AC10 |

</details>

<details>
<summary><b>S5 (#158)</b> Suggest a change across several lines: 15 criteria, merged in PR #177</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a reviewer clicks the number of new-side line 18 and shift-clicks the number of new-side line 22 in the same hunk, when they click `+` on line 22, then the comment form's header reads "Lines 18–22"; after posting, the comment's thread appears under line 22 with the header "Lines 18–22". | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC1 |
| AC2: Given a reviewer selects upward (clicks line 22, then shift-clicks line 18), when they click `+` on line 22, then the header reads "Lines 18–22" and the comment is saved for lines 18–22, the same as AC1. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC2 |
| AC3: Given a one-line selection (shift-clicking the line already selected, or clicking `+` with no selection), when the comment is posted, then it is an ordinary single-line comment with no "Lines" header. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC3 |
| AC4: Given the comment form for lines 18–22, when the reviewer clicks "Suggest change", then the inserted `suggestion` block contains lines 18 to 22 in order, with their indentation kept. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC4 |
| AC5: Given a code comment on lines 18–22 whose body has one `suggestion` block of three lines, when it is shown in the Files changed or Conversation tab, then the "Suggested change" diff shows lines 18 to 22 as five removed (red) lines in order, followed by the three block lines as added (green) lines. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC5 |
| AC6: Given a code comment on lines 18–22 with an empty `suggestion` block, when it is shown, then lines 18 to 22 show as removed and no line shows as added. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC6 |
| AC7: Given a code comment on lines 18–22, when a push changes the text of any one line from 18 to 22 (the first, one in the middle, or the last), then the comment is marked Outdated. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC7 |
| AC8: Given a code comment on lines 18–22, when a push changes only lines after line 22, then the comment is not marked Outdated. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC8 |
| AC9: Given a code comment on a range that ends on the file's last line, when a push deletes that last line, or deletes the file, then the comment is marked Outdated. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC9 |
| AC10: Given a reviewer has selected a line, when they shift-click a line that would make the range cross a hunk header or include expanded context lines, then no range is selected and they see "A comment can only cover lines on one side of a single hunk." | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC10 |
| AC11: Given a reviewer has selected an old-side (deleted) line, when they shift-click a new-side line (or the other way round), then no range is selected and they see the same message as AC10. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC11 |
| AC12: Given a direct POST to the code-comment endpoint whose start line is after its end line, is on the old side, or is not in the same hunk as the end line, when it is submitted, then the response is 400 with the AC10 message and no comment is saved. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC12 |
| AC13: Given single-line code comments created before this change, when they are shown and when a push changes their line, then they render and are marked Outdated exactly as before. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC13 |
| AC14: Given a keyboard user focuses the number of new-side line 18 and presses Enter, then focuses the number of line 22 and presses Shift+Enter, when they activate `+` on line 22, then the result is the same as AC1 ("Lines 18–22"). | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC14 |
| AC15: Given a range the server refuses when the form is submitted (for example, one picked while the diff ignores whitespace or shows a single commit, so its hunks differ from the full PR diff), when the reviewer submits the comment form, then they see the AC10 message, the form stays open with their text, and no comment is saved. | Works end to end | [PR #177](https://github.com/CSCI-435-SE/gitea/pull/177), Test Evidence row AC15 |

</details>

<details>
<summary><b>S6 (#159)</b> Apply several suggestions in one commit: 14 criteria, merged in PR #196</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given several selected suggestions, when applied, then one commit containing all of them is added and each is marked applied (S4) with that commit. The form is prefilled with "Apply <N> suggestions from code review" and can be edited, as in S3 AC1. Each reviewer other than the applier is credited as in S3 (customer question 1 default). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC1 |
| AC2: Given two suggestions on the same file whose line ranges share a line (a single-line suggestion's range is its one line; a range suggestion's is S5's start–end), when the user tries to add the second to the batch, then it is refused with "overlaps another suggestion in this batch". A direct POST with both gets 400 with the same message and nothing is committed. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC2 |
| AC3: Given one suggestion in the batch is outdated (S3 AC3, S6a AC3), when applied, then nothing is committed and the message is S3's "This suggestion is outdated: the code changed since it was written." followed by that suggestion's file and line (all or nothing). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC3 |
| AC4: Given suggestions were added to the batch but not applied, when the page is reloaded, then no batch bar is shown and every suggestion shows **Add to batch** again (the batch is not stored server-side). Checked by an E2E test, since there is no server state to assert. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC4 |
| AC5: Given a viewer who can't push to the head branch, then no suggestion shows **Add to batch**, and a direct POST returns 403 and commits nothing. A signed-out viewer sees no button, and a direct POST redirects to sign-in and commits nothing (S3 AC2). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC5 |
| AC6: Given the PR is closed or merged, its head branch was deleted, or it uses AGit flow, then no **Add to batch** button is shown, and a direct POST returns 400 with "Suggestions can only be applied to an open pull request whose branch still exists." and commits nothing (S3 AC5). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC6 |
| AC7: Given the head branch moved since the page loaded, when the batch is applied with the old head SHA, then nothing is committed and they see "This branch has new commits since the page was loaded. Reload the page and try again." (S3 AC4). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC7 |
| AC8: Given the head branch is protected against this user's push, when the batch is applied, then nothing is committed and they see `Cannot commit to protected branch "<branch>".` (S3 AC6). | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC8 |
| AC9: Given two suggestions in one file that change line counts differently (one replaces one line with three, one further down deletes its line), when applied together, then the committed file is the same as applying them one at a time, and no other line changes. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC9 |
| AC10: Given an already-applied suggestion (S4), then it has no **Add to batch** button (S4 AC1), and a direct POST that includes it returns 400 with "This suggestion has already been applied." (S4 AC2) followed by its file and line, and commits nothing. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC10 |
| AC11: Given a batch of one suggestion, when applied, then the commit's content and default message are the same as S3's **Apply suggestion** on that suggestion. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC11 |
| AC12: Given an empty batch, then the batch bar is hidden. A direct POST with no suggestions returns 400 and commits nothing. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC12 |
| AC13: Given a suggestion already in the batch, then its button reads **Remove from batch**, so it can't be added twice. A direct POST that lists the same suggestion twice returns 400 and commits nothing. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC13 |
| AC14: Given a batch of 50 suggestions, when the user tries to add another, then it is refused with "A batch can hold at most 50 suggestions." A direct POST with 51 returns 400 with the same message and commits nothing. - [ ] ~~AC15: Given a range suggestion (S5) and a single-line suggestion in the same file that don't overlap, when both are applied in one batch, then the commit applies each exactly as S6a AC1 and S3 AC1 would on their own.~~ Moved to #189 (S6a), which makes range suggestions applicable; the batch already handles ranges in its overlap check. | Works end to end | [PR #196](https://github.com/CSCI-435-SE/gitea/pull/196), Test Evidence row AC14 |

</details>

<details>
<summary><b>S7 (#160)</b> Create and apply suggestions through the API: 9 criteria, merged in PR #193</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a review created through the existing API with a suggestion block in a code comment, when viewed in the UI, then it renders as a suggestion (no API change needed; integration test proves it, PR #164). Applying it in the UI is S3 (#156). | Works end to end | [PR #164](https://github.com/CSCI-435-SE/gitea/pull/164), as PR #193 records |
| AC2: Given a token with `write:repository` whose user can push to the head branch, when it POSTs the apply endpoint with the branch's current `head_sha`, then one commit is created on the head branch and the response is 201 with that commit's SHA in `commit_sha`. With no `message`, the commit uses S3's default message ("Apply suggestion from @reviewer on path"). | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC2 |
| AC3a: Given a user who cannot push to the head branch, or a token without `write:repository`, when the endpoint is called, then it returns 403 and commits nothing. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3a |
| AC3b: Given a suggestion whose line has changed since it was written, when the endpoint is called, then it returns 409 with a message and commits nothing. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3b |
| AC3c: Given a `head_sha` that is not the head branch's current commit, when the endpoint is called, then it returns 409 with a message and commits nothing. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3c |
| AC3d: Given a closed or merged pull request, when the endpoint is called, then it returns 409 and commits nothing. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3d |
| AC3e: Given no token, when the endpoint is called, then it returns 401. Given a comment ID not in this repository, then 404. Given a comment with no single-line suggestion block, or no `head_sha`, then 422. Nothing is committed in any of these cases. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3e |
| AC3f: Given a suggestion that was already applied (recorded by S4, #157), when the endpoint is called, then it returns 409 and commits nothing. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC3f |
| AC5: Swagger is regenerated and the swagger and OpenAPI 3 checks pass. | Works end to end | [PR #193](https://github.com/CSCI-435-SE/gitea/pull/193), Test Evidence row AC5 |

</details>

<details>
<summary><b>S8 (#187)</b> Add the "Suggest change" button to reply forms in the Files tab: 10 criteria, merged in PR #198</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a conversation on a new-side line in the Files tab, in split or unified view, when the reviewer clicks Reply and then "Suggest change", then the reply textarea gets the same block S2 inserts for that line (#155 AC1 to AC5 and AC12: exact line text, fence length, insertion at the cursor, cursor placement, no second block nested in the first). The same holds when the reply form is opened by "Quote reply" on a Files tab comment, since that opens it through Reply, and on a resolved conversation once it is expanded. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC1 |
| AC2: Given a conversation on an old-side line (a deleted line, or the left column in split view), when the reviewer clicks Reply, then the reply form has no "Suggest change" button, matching #155 AC6. If the customer allows old-side suggestions (question 5 on #151), this AC follows whatever S2 changes to. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC2 |
| AC3: Given the Files tab shows outdated comments (`show-outdated=true`) and a conversation is marked Outdated, when the reviewer clicks Reply, then the reply form has no "Suggest change" button. The diff row under it shows the line as it is now, not the line the thread was written on, and S3 would refuse to apply the suggestion anyway (#156 AC3). | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC3 |
| AC4: Given the reviewer clicks Reply, then Cancel, then Reply again on the same conversation, when they click "Suggest change" once, then exactly one block is inserted. Reopening the form does not attach a second handler. The same holds after the reviewer submits a reply and clicks Reply again: the conversation is re-rendered with a new reply form, which shows the button and inserts exactly one block per click. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC4 |
| AC5: Given a reply form in the Conversation tab, or any editor S2's AC7 lists other than the Files tab reply form, when it is shown, then it has no "Suggest change" button. #155 AC7's test is updated so that only the Files tab reply case changes. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC5 |
| AC6: Given a reply with a suggestion block, when it is submitted, then the stored reply content is exactly the textarea text and the reply joins the same conversation (same review, path and line) as before this change. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC6 |
| AC7: Given a visitor who is not signed in, or an archived repository, when the Files tab is shown, then there is no Reply button and so no "Suggest change" button (behaviour unchanged, regression test). | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC7 |
| AC8: Given a conversation whose root comment covers several lines (S5 #158: the root comment's `RangeStartLine` is non-zero, and the conversation shows its "Lines X–Y" label), when the reviewer clicks Reply, then the reply form has no "Suggest change" button, since a one-line block would only cover the range's last line. A single-line conversation (`RangeStartLine` is 0) shows the button as in AC1. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC8 |
| AC9: The button in the reply form is the same keyboard-focusable `<button>` as in S2, with the same accessible name and tooltip (`repo.diff.comment.suggest_change`). No new locale key. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC9 |
| AC10: Given a conversation on a context line that is shown only after expanding a hidden section of the diff, in split or unified view, when the reviewer clicks Reply and then "Suggest change", then the block holds that line's text, as in AC1. | Works end to end | [PR #198](https://github.com/CSCI-435-SE/gitea/pull/198), Test Evidence row AC10 |

</details>

<details>
<summary><b>S6a (#189)</b> Apply a suggestion across several lines: 10 criteria, merged in PR #200</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a suggestion on lines L–M (S5) and a user who can push to the head branch, when they apply it, then exactly one commit is added that replaces lines L–M with the block's lines in order, matching S5 AC5's diff. No line before L or after M changes. The commit message follows S3 AC1 (default "Apply suggestion from @<reviewer> on <file>", editable). | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC1 |
| AC2: Given the block is empty or holds one blank line, when it is applied, then the commit deletes lines L–M, or replaces them with one blank line (S5 AC6, S3 AC12). | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC2 |
| AC3: Given any line in L–M (first, middle or last) differs at head from the line the suggestion was written against, or one of the lines S3 checks above the commented line (`[ui] CODE_COMMENT_LINES`, 4 by default) now differs above L (S3's check for code that moved onto identical text, like another `}`), or the file now has fewer than M lines, or it was deleted or renamed, when someone applies it, then nothing is committed and they see "This suggestion is outdated: the code changed since it was written." | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC3 |
| AC4: Given a range suggestion, then the Apply button is shown or hidden under the same conditions as a single-line one (S3 AC2, AC5, AC7, AC9), and a direct POST gets S3's responses: 403 for a user who can't push, 400 "Suggestions can only be applied to an open pull request whose branch still exists." for a closed or merged PR, 400 "This branch has new commits since the page was loaded. Reload the page and try again." for a stale head, and `Cannot commit to protected branch "<branch>".` for a protected branch. | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC4 |
| AC5: Given a file with CRLF line endings or no final newline, including a range that ends on the last line, when a range suggestion is applied, then the new lines use the file's line ending and the file's final-newline state is unchanged (S3 AC11). | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC5 |
| AC6: Given a range suggestion whose block equals lines L–M, when applied, then nothing is committed and they see "This suggestion makes no changes to the code." (S3 AC10). | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC6 |
| AC7: Given a single-line suggestion, then applying it behaves exactly as before: S3's `TestApplySuggestionToContent` cases keep their inputs, expected results and call unchanged and pass, as do S3's other tests. *Reworded after the spec review.* | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC7 |
| AC8: Given a range suggestion and a single-line suggestion in the same file that don't overlap, when both are applied in one batch (S6, #159), then the commit applies each exactly as AC1 and S3 AC1 would on their own. *Moved from #159 AC15.* | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC8 |
| AC9: Given a range comment whose original lines can't be read back from its stored snippet (S5's `RangeOriginalLines()` returns false), then no Apply button is shown, and a direct POST gets 404, as S3 AC7 does for a comment with no applicable suggestion. *Added after the spec review.* | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC9 |
| AC10: Given a suggestion posted as a reply in a range thread on lines L–M (S5 makes the reply inherit the range), when it is applied, then it replaces lines L–M, as AC1 does. *Added after the spec review.* | Works end to end | [PR #200](https://github.com/CSCI-435-SE/gitea/pull/200), Test Evidence row AC10 |

</details>

<details>
<summary><b>S9 (#203)</b> Apply several suggestions and read their applied state through the API: 12 criteria, merged in PR #204</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a token with `write:repository` whose user can push to the head branch, when it POSTs `comment_ids` (two or more suggestion comments on this PR) and the branch's current `head_sha`, then one commit with every suggestion is added to the head branch, the response is 201 with that commit's SHA in `commit_sha`, and each comment is recorded as applied by that commit (S4, #157). | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC1 |
| AC2: Given no `message`, then the commit uses S6's default message, "Apply N suggestions from code review", with one `Co-authored-by:` trailer per distinct reviewer, the same as the Files tab batch. Given a `message`, it is used as the subject instead. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC2 |
| AC3: Given a batch that holds a multi-line suggestion (S6a, #189) and a single-line suggestion in the same file that don't overlap, then both are applied in the one commit. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC3 |
| AC4: Given an empty `comment_ids`, more than 50 IDs, the same ID twice, or two suggestions that change the same line, then the endpoint returns 422 and commits nothing. The message for an overlap names both comment IDs. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC4 |
| AC5: Given an ID that is not a code comment on this pull request (another PR's comment, an unknown ID, or a comment in someone else's pending review), then 404 and nothing is committed. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC5 |
| AC6: Given one suggestion in the batch that is outdated, already applied, or has nothing to apply, then the whole batch is refused with the status the single endpoint gives for that case (409, 409, 422), the message names that comment's ID, and nothing is committed. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC6 |
| AC7: Given a stale `head_sha`, a closed or merged PR, a user who cannot push to the head branch, a token without `write:repository`, no token, or an archived repository, then the endpoint answers as the single endpoint does (409, 409, 403, 403, 401, 423) and commits nothing. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC7 |
| AC8: Given a review comment whose suggestion was applied, in the UI or the API, when it is read through `GET .../pulls/{index}/reviews/{id}/comments`, then it has `suggestion_applied_by` (the applier, as a user), `suggestion_applied_commit` (the SHA) and `suggestion_applied_at` (date-time). | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC8 |
| AC9: Given a review comment whose suggestion was not applied, or that has no suggestion, then `suggestion_applied_by` and `suggestion_applied_at` are `null` and `suggestion_applied_commit` is `""`. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC9 |
| AC10: Given an applier whose account was deleted, then `suggestion_applied_by` is the Ghost user, as the "Applied by" marker shows in the UI. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC10 |
| AC11: Given a comment with no suggestion block, when the single apply endpoint is called, then the 422 message reads "the comment has no suggestion to apply". It no longer says "single-line", which has been wrong since #189 made multi-line suggestions applicable. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC11 |
| AC12: Swagger is regenerated and the swagger and OpenAPI 3 checks pass. | Works end to end | [PR #204](https://github.com/CSCI-435-SE/gitea/pull/204), Test Evidence row AC12 |

</details>

<details>
<summary><b>#211</b> Suggestions revealed by "Expand" on the Files tab have no Apply button: 5 criteria, merged in PR #213</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: Given a user who can push to the head branch of an open pull request, when they expand a collapsed section that holds a code comment with a suggestion, then the revealed comment has the **Apply suggestion** button and the **Add to batch** toggle, and its Apply sends the pull request's current head commit (#156 AC4), the same as after a reload. | Works end to end | [PR #213](https://github.com/CSCI-435-SE/gitea/pull/213), Test Evidence row AC1 |
| AC2: Given a user who can't push to the head branch, a signed-out viewer, or a closed, merged or AGit pull request, when the same section is expanded, then the revealed comment has neither the Apply button nor the batch toggle (#156 AC2). | Works end to end | [PR #213](https://github.com/CSCI-435-SE/gitea/pull/213), Test Evidence row AC2 |
| AC3: Given an applied suggestion whose comment is still current (for example, the suggestion kept the original line and added one below it), when its section is expanded, then the "Applied by @user in `<sha>`" marker links the SHA to the commit, the same as after a reload (#157 AC4). An applied suggestion that made its comment outdated isn't shown on Expand at all (see Out of Scope). | Works end to end | [PR #213](https://github.com/CSCI-435-SE/gitea/pull/213), Test Evidence row AC3 |
| AC4: Given a revealed comment's Apply button, when the user applies it, then it commits the suggestion exactly as Apply does after a reload. | Works end to end | [PR #213](https://github.com/CSCI-435-SE/gitea/pull/213), Test Evidence row AC4 |
| AC5: Given an Expand outside a pull request (a commit, a compare page or a wiki diff), then the response is unchanged: no suggestion data is loaded, and no extra permission or branch lookup is made. | Works end to end | [PR #213](https://github.com/CSCI-435-SE/gitea/pull/213), Test Evidence row AC5 |

</details>

<details>
<summary><b>#214</b> Batch Apply says "An error occurred" for a suggestion it can't apply, and loads each comment with its own queries: 7 criteria, merged in PR #215</summary>

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: If a batch holds a visible comment whose suggestion can't be applied (for example, its `suggestion` block was edited out), the request returns 400 with `This comment has no suggestion to apply (<path>:<line>).` and nothing is committed. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC1 |
| AC2: If a batch holds an ID that isn't a number, names no comment, or names a comment that isn't visible (a comment on another pull request, a conversation comment with no file or line, or another user's pending-review comment), the request returns 400 with `A suggestion in this batch no longer exists. Reload the page and try again.` and nothing is committed. All of these cases get the same message, with no path or line, so the message reveals nothing about another pull request or someone's draft. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC2 |
| AC3: If two suggestions in a batch change the same line, the request returns 400 with `These suggestions change the same line: <path>:<line> and <path>:<line>.`, naming the two in request order. This is new: today the pair is in line order (Observed 2). The page's own overlap toast keeps its current message. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC3 |
| AC4: Every batch message that names a suggestion (outdated, already applied, makes no changes, AC1, AC3) takes its location as a `%s` argument of the locale string. The single-suggestion **Apply** messages and the page's toasts are unchanged. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC4 |
| AC5: The batch's comments, their reviews and their posters are loaded with one query each, whatever the batch size. (a) For 2 or 5 comments, `GetCommentsByIDs`, `LoadReviews` and `LoadPosters` together run 3 queries. (b) The service loads reviews and posters through those bulk loaders, so its per-suggestion checks (`suggestionEditFor`) run no queries once the comments are loaded. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC5 |
| AC6: The batch keeps request order: the commit message lists the suggestions in request order, and when several suggestions can't be applied, the first one in request order is named, as before. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC6 |
| AC7: A batch that lists the same comment ID twice is still refused with `A suggestion can only be in the batch once.` (#159 AC13). The loader returns one entry per requested ID, in request order, so a duplicate keeps both of its positions. | Works end to end | [PR #215](https://github.com/CSCI-435-SE/gitea/pull/215), Test Evidence row AC7 |

</details>

**What is left, and why:** nothing. Every criterion of #151 and its sub-issues was merged, with its test listed in its PR's Test Evidence.

## AI Tool Usage

Per member: tools used, sessions logged, a link to the AI log folder, and lessons learned.

Vishav Chopra

| **Vishav Chopra (vvchopra)** | |
| --- | --- |
| Tools Used | Claude Code Desktop |
| Total Sessions | 2 |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/vvchopra](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/vvchopra) |
| Lessons learned | Claude is able to see and diagnose so many different issues, ranging from tests, code bugs, overlooked assumptions, etc. Although I have prior experience with using Claude Code in these ways, it is notable just in how many ways it can help you. |

Carson Rackley

| **Carson Rackley (CarsonRackley)** | |
| --- | --- |
| Tools Used | Claude Code (Terminal) + Specstory |
| Total Sessions | 3 |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/CarsonRackley](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/CarsonRackley) |
| Lessons learned | Have prior experience, didn't have anything notable or unexpected. This sprint, having Claude run a spec's proposed design before approving it (#207) showed a startup crash that reading the spec wouldn't have caught. |

Arjun Bhat

| **Arjun Bhat (arjunsb26)** | |
| --- | --- |
| Tools Used | Claude Code (VS Code extension) + SpecStory |
| Total Sessions | TODO |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/arjunsb26](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/arjunsb26) |
| Lessons learned | Claude is a go-getter and very proactive, unprompted it will (for instance when I asked if new changes would break anything, it said it would be easier to test itself than explain and did exactly so) |

Aman Bhoot

| **Aman Bhoot (ab-wm)** | |
| --- | --- |
| Tools Used | Claude Code (Primarily Opus 5.5) via Claude-CLI |
| Total Sessions | 7 |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/ab-wm](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/ab-wm) |
| Lessons learned | N/A. Worked within expectation (prior experience). |

Jack Donohue

| **Jack Donohue (Jack-Donohue)** | |
| --- | --- |
| Tools Used | Claude Code CLI, Claude Code VSCode |
| Total Sessions | 4 |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/Jack-Donohue](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/Jack-Donohue) |
| Lessons learned | Is more capable of using sub agents than older versions. |

Ethan Turner

| **Ethan Turner (controlled-opposition)** | |
| --- | --- |
| Tools Used | Claude Code CLI, herdr |
| Total Sessions | 6 |
| Link to logs | [https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/controlled-opposition](https://github.com/CSCI-435-SE/gitea/tree/main/ai-logs/sprint4/controlled-opposition) |
| Lessons learned | With the introduction of Opus 5.5, implementing features was much faster and used less tokens. I did not hit session limits as I did in Sprint 0. |

## Release

### Tag Name

v1.27.3-csci435-s4

### Release Link

[https://github.com/CSCI-435-SE/gitea/releases/tag/v1.27.3-csci435-s4](https://github.com/CSCI-435-SE/gitea/releases/tag/v1.27.3-csci435-s4)

## Project Summary

Our Sprint 0 release, `v1.27.3-csci435-s0`, was upstream Gitea 1.27.3 with the course setup. Since then, the team closed 56 issues on the Sprint 1–4 milestones. The system can now do these things it couldn't before:

- **Code suggestions in reviews (Sprints 3–4, #151).** Reviewers suggest an exact change on one line or a range, from the comment form or a reply. The PR author applies one or several in a single commit from the Files tab or the API, and each suggestion records who applied it and in which commit.
- **Deadlines in calendars (Sprints 2 and 4, #36).** A repository calendar view of milestone and issue deadlines (#98), and iCalendar feeds for public repositories (#100), private ones with a revocable token (#101), and a personal feed across all of a user's repositories (#102).
- **Notifications (Sprints 1–3, #7).** Filtering by repository and type (#50), bulk actions (#51), grouping by repository (#117), sorting by reason or type (#52), and a tab badge with opt-in desktop notifications (#118).
- **Keyboard shortcuts (Sprint 2, #23).** A central shortcut registry with chords (#56), a help dialog (#57), GitHub's `g` and `c` shortcuts (#58, #59), `r` to quote a reply (#95), and a setting to turn character-key shortcuts off (#60).
- **Issue and pull request workflow.** Close reasons (#12, Sprint 1), sorting by due date (#34), burndown charts and projected finish dates for milestones (#14, #131), and pull requests that can't merge until the pull requests they depend on are merged (#20, Sprint 3).
- **Accessibility.** An accessible `<aria-menu>` component that replaced Fomantic menus across the navbar, footer, comment menus and many page menus (#61–#64, #108–#110), with a Playwright keyboard regression suite (#65).
- **Security.** Organisations can require two-factor authentication for members and collaborators (#35).

**What works better:** `main` now runs every test suite after each merge and on sprint tags (#181), and failed e2e tests keep a Playwright trace (#186). Three flaky tests and races were fixed this sprint (#171, #185, #195), and #207: TODO.

**What changed most:** the pull request review code (review comments in `models/issues`, applying suggestions in `services/repository/files` and `services/pull`, the Files tab in `routers/web/repo` and its templates and TypeScript), then notifications, the feed routes, and the frontend menus and shortcuts in `web_src/js`.

## Project Retrospective

### What worked well, and what we would do differently

Splitting large issues into small and medium sub-issues with one owner each worked from Sprint 1 (#12's close reasons) through Sprint 3 (#151's nine sub-issues). Spec reviews that answered the open questions before any code worked best when the reviewer ran the code: in Sprint 4, running a spec's design (#207) and a PR's branch (#205) found problems a read-through would have missed. Test Evidence tables that map every AC to a test made reviews faster. If we started again, we would make `main`'s CI run every suite in Sprint 0 rather than Sprint 3, because flaky tests went unnoticed until #182. We would also split each feature and review its specs in the first three days. We said this after Sprint 2 and Sprint 3, and still merged three PRs on the last day of Sprint 4.

### How our use of AI tools changed

In Sprint 0 we used Claude Code mostly to explore the codebase and set up the toolchain, and some of us hit session limits. In Sprints 1 and 2 it drafted much of our code and tests. By Sprints 3 and 4, with newer models, we used it more for checking than for writing: reproducing bugs on the right database, running tests under the race detector, driving a branch in the browser for a review, and testing a spec's design before approving it. We learned to do concept location ourselves and give it to the AI, to take expected values from the ACs and never from the code's output, and to check every claim in an AI-drafted review: one of our Sprint 4 spec reviews had a wrong claim that was corrected in the re-review. Logging every session with SpecStory from Sprint 0 made the AI Assistance comments easy to back up.

### What was hardest about a large, existing open-source project

Gitea is large: a Go backend in layers (`models`, `services`, `routers`), Go templates, a TypeScript and Vue frontend, and four databases in CI. At first, finding where a change belonged took longer than making it, and the context docs in `.claude-students/` and concept location were what helped. Our understanding grew with each feature: Sprint 1's issues each touched one layer, while the code suggestions feature crossed all of them, from markdown rendering and the diff view to commits, permissions and the API. Upstream's conventions (swagger generation, migrations, lint rules) and database-specific behaviour, such as #195's deadlock that only happened on MSSQL, were the hardest parts to learn.

### Advice for next year's team

1. Get the test suites running in WSL or Linux and make `main`'s CI run everything in the first week. You can't tell your bugs from upstream's without a green baseline.
2. Write and review every spec in the first three days of a sprint, and when you review one, run the code. Merge blocking PRs by mid-sprint.

## Deliverables Summary

| # | Deliverable | Status |
| --- | --- | --- |
| D1 | Sprint backlog | [Sprint 4 milestone](https://github.com/CSCI-435-SE/gitea/milestone/5), each issue assigned and scoped with a justification |
| D2 | Requirements specs, peer-reviewed | Every issue in the course format, each with a "Spec reviewed" comment that says what was checked, before its PR |
| D3 | Design decisions with at least two alternatives | In each issue's Design Decision section |
| D4 | PRs with Test Evidence and Tech Debt | 8 code PRs merged (#207: TODO), each approved on its latest commit with a review that says what was checked |
| D5 | AI logs | `ai-logs/sprint4/<username>/` for each member, linked from each issue's AI Assistance comment |
| D6 | Final report | This document |
| D7 | Final release | Tag `v1.27.3-csci435-s4` on the final `main` commit, with a GitHub release (Release, above) |
| D8 | Reflection survey | Submitted individually |
| D9 | Course evaluation | Confirmed individually on Blackboard by Dec 4 |

## Risks and Retrospective

### What worked

- **Spec reviews that ran the code.** #207's review found a startup crash in the proposed design, and #211's found a case its ACs had wrong, both before any PR.
- **Reviews that say what was checked.** Each code PR got a rubric review listing what the reviewer ran and checked, as the Sprint 4 rules ask. #205's review ran the branch locally and found the 2FA gap before it merged.
- **Carryovers closed early.** #171, #185 and #195 merged between Dec 9 and Dec 14, so `main`'s flaky failures from Sprint 3 were gone before the last merges.

### What slowed the team down

- **Late merges again.** #102, #211 and #214 merged on the evening of Dec 15, the due date, and #211 and #214 were only filed on Dec 14.
- **A thin re-approval.** #205's re-approval only said the changes looked good, without saying what was re-checked, which the Sprint 4 rules count against.
- **#207 waited.** It was filed on Dec 3, but its spec wasn't reviewed until Dec 14, and its first design had to be revised after that review.

### If there were a next sprint

- Split the remaining work and review its specs in the first three days, and merge blocking PRs by mid-sprint.
- Assign every hardening issue to an owner the day it is filed.

## Future Work

There is no Sprint 5. If work continued, this would come next:

- #207, if its PR was not merged by the deadline: implement the revised design (the fixtures hook added in `InitEngine`, and the loader as an atomic pointer).
- Link #61 and #62 in the code comments of the two WebKit Tab-order skips (`aria-menu.test.ts:44`, `menus.test.ts:54`).
