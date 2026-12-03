---
scope: routers/web, routers/common, modules/web
verified-at: 061e93c0af
---

# routers/web — the HTML route table and page handlers

**Read when:** adding or changing a page, a form POST, or a guard on a web route.
**Not here:** the `ctx` value itself -> `services-context.md`; form structs -> `services-forms-and-convert.md`; `/api/v1` JSON endpoints -> `routers-api-v1.md`.

## Responsibilities

- `routers/web/web.go` — `Routes` assembles the middleware chain; `registerWebRoutes` declares
  every HTML route in nested `m.Group` blocks.
- `routers/web/{repo,user,org,admin,auth,explore,feed,events,misc,healthcheck,devtest,shared}/` —
  the handlers themselves. `events` is the server-sent-events endpoint; `devtest` is the
  `/devtest` component gallery.
- `routers/common/` — middleware and helpers shared with the API layer.
- `modules/web/` — a thin chi wrapper: `NewRouter`, `BeforeRouting`, `AfterRouting`, `Mount`,
  `Bind`, `GetForm`.

## Key files

| Path | What it holds |
| --- | --- |
| `routers/web/web.go` | `Routes`, `registerWebRoutes`, `verifyAuthWithOptions`, `newWebAuthMiddleware` |
| `routers/web/repo/issue.go` | a representative handler set, and the `templates.TplName` constants |
| `routers/common/pagetmpl.go` | `PageGlobalData` — data every template can rely on |
| `routers/common/middleware.go` | `MustInitSessioner` |
| `routers/common/blockexpensive.go`, `qos.go` | `BlockExpensive`, `QoS` load shedding |
| `routers/common/errpage.go` | the panic/error page renderer |
| `modules/web/router.go` | `Bind`, `GetForm` |
| `services/context/context_response.go` | `HTML`, and the dev-only `ctx.Data["TemplateName"]` |
| `templates/base/footer_content.tmpl` | prints that template name in the page footer |

## Conventions & invariants

- A handler is `func Foo(ctx *context.Context)` from `gitea.dev/services/context`. It puts data in
  `ctx.Data`, then calls `ctx.HTML(http.StatusOK, tplFoo)`.
- Not every handler renders a template: one backing a JS-driven widget on an otherwise-HTML page
  calls `ctx.JSON` instead, e.g. `routers/web/repo/issue_suggestions.go`. That stays in
  `routers/web`, distinct from the `/api/v1` JSON layer (`routers-api-v1.md`).
- `tplFoo` is a package-level `templates.TplName` constant whose value is a path under `templates/`
  without the extension — `tplIssues templates.TplName = "repo/issue/list"`.
- `ctx.Data` is the only channel from handler to template. A template cannot reach anything the
  handler did not put there.
- Sign-in guards are local variables built at the top of `registerWebRoutes` from
  `verifyAuthWithOptions`: `reqSignIn`, `reqSignOut`, `optSignIn`, `optExploreSignIn`. A new guard
  is declared there too, not in a subpackage.
- A web route accepts the browser session, the sign-in methods an administrator turns on for the
  whole instance (reverse-proxy auth, and SSPI on Windows), and only the other methods it opts into,
  by listing `webAuth.AllowBasic`, `webAuth.AllowOAuth2` or `webAuth.AllowCalendarToken` before its
  handler; `newWebAuthMiddleware` builds each request's method chain from those flags and settings.
  On such a route no method saves the sign-in to the session (`services-user-org-auth.md`).
- Repo pages get `context.RepoAssignment` (see `services-context.md`), which fills `ctx.Repo`;
  ref-scoped pages add `context.RepoRefByType`.
- A POST that takes a form is registered as
  `m.Post("/path", web.Bind(forms.XxxForm{}), handler)`; the handler reads it back with
  `web.GetForm(ctx)`.
- The middleware chain in `Routes` is, in order: `chi_middleware.GetHead`, optional gzip,
  `common.MustInitSessioner`, `context.Contexter`, the web auth middleware, `goGet`,
  `common.PageGlobalData`, then `common.BlockExpensive` and `common.QoS`.

## Recipes

**Add a page.**

1. Handler in the matching `routers/web/<area>/` file, signature `func(ctx *context.Context)`.
2. A `templates.TplName` constant beside the other constants in that file.
3. The template file at the matching path under `templates/`.
4. The route inside the right `m.Group` in `registerWebRoutes`, with the guards that group needs.
5. Any user-visible string as a key in `options/locale/locale_en-US.json` — never a literal.

**Add a form POST.** Do the above, plus a form struct in `services/forms/` and `web.Bind` on the
route. See `services-forms-and-convert.md`.

**Find the template behind a page you are looking at.** Outside production, `ctx.HTML` sets
`ctx.Data["TemplateName"]` and `templates/base/footer_content.tmpl` prints it in the page footer, so
a dev instance names its own template on every page. Failing that, grep the visible string in
`options/locale/locale_en-US.json` for its key, then grep that key under `templates/`. To go the
other way, from a template to its handler, grep for the `TplName` value — the template path without
the extension.

## Gotchas

- The static routes registered on `routes` *before* the `mid` slice is assembled (`/assets/*`,
  `/avatars/*`, `/favicon.ico`, `/api/healthz`) deliberately bypass session and auth middleware.
  Do not add an authenticated route there.
- `registerWebRoutes` is long. Find your group by URL prefix rather than reading top to bottom, and
  add the route to the group that already carries the guards you need instead of re-listing them.
- `ctx.HTML` after something has already written the response is a bug; `ctx.Written()` reports
  whether that happened.
- The issue page loads each comment type's linked data in one `if … else if` chain over
  `issue.Comments` (`routers/web/repo/issue_view.go`). A new type's loading goes there as its own
  branch; a type matched by an earlier branch never reaches a later one. That chain is also where
  linked data the viewer may not see is dropped: a close comment's duplicate target is cleared
  unless `ctx.Repo.Permission.CanReadIssuesOrPulls` allows its kind, so templates never show it.
- A pull request's merge box is assembled in Go, not in its template. `prepareMergeBox`
  (`routers/web/repo/issue_view.go`) fills `pullMergeBoxData` (`routers/web/repo/pull.go`), and
  `ViewPullMergeBox` reruns it to reload the box alone, so the box cannot use data the sidebar put in
  `ctx.Data`. Blocker messages go in `infoCommitBlockers`, which when present hide
  `infoProtectionBlockers`; the merge buttons are `MergeFormProps`, drawn by
  `web_src/js/components/PullRequestMergeForm.vue`. A blocker nobody may override gets its own flag,
  which `prepareMergeBoxFormProps` (`routers/web/repo/pull_merge_form.go`) reads to drop the merge
  styles, as with `isBlockedByDependencies` (set in `routers/web/repo/pull_merge_box.go`); joining
  `hasOverridableBlockers` would keep the buttons for anyone allowed to bypass branch protection and
  offer "(When checks succeed)" to the rest. If "Manually merged" is the only style left, the form
  opens it in "(When checks succeed)" mode for a viewer without `canMergeNow` (`onMounted`), so offer
  it then only when `canMergeNow` holds.
- A handler branch that only logs an error still redirects as if it worked. `NewComment`
  (`routers/web/repo/issue_comment.go`) shows a flash only for the close refusals it maps, so every
  refusal a person can cause needs its own `ctx.Flash.Error(ctx.Tr(...))`.

## Related

- `services-context.md` — what `ctx` carries and the response helpers
- `routers-api-v1.md` — the JSON side of the same handlers
- `architecture.md` — where routing sits in the dependency direction
