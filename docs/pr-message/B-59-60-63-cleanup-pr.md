# B-59/B-60/B-63: Cleanup Legacy Tree, Drafts Boundary, and Dead SPA Exports
<!-- Filename: docs/pr-message/B-59-60-63-cleanup-pr.md -->

This PR resolves the audit cleanup issues `#59` and `#63` by moving draft
image lookup SQL back into the repository layer and deleting unused SPA
exports/test-only lifecycle surface. The live SPA shell, `/static/uploads/`
mount, favicon, and error templates are preserved.

Closes #59
Closes #63

## Summary of Changes

### 1. Drafts Handler Boundary (`#59`)
- **Repository-layer draft lookup**: Added `DraftGetImageURLByID` under
  `internal/db/post_drafts.go` and updated the drafts handler to call that
  helper instead of issuing raw SQL from `internal/handlers`.
- **Stale fixture tests removed**: Deleted the two Go tests that read
  `web/templates/create-post.html` and `web/static/js/posts.js`, since those
  files belonged to the retired legacy MPA tree.

### 2. Legacy Web Tree Removal (`#60` — already landed on `main`)
Issue `#60` was closed by PR `#77` before this branch merged, so `main` already
carries these deletions and the merge resolves them as no-ops. Kept here as a
record of what this branch originally contained; this PR no longer claims the
issue.
- **Dead MPA assets deleted**: Removed legacy `web/templates/*`,
  `web/static/js/*`, `web/static/css/*`, `web/static/partials/*`,
  `web/static/sounds/*`, and unused legacy images.
- **Live static surface preserved**: Kept `/static/` support for
  `web/static/uploads/`, `web/static/favicon.ico`, and `web/errors/`.
- **Stale test/config pins removed**: Removed the E2E test that required
  deleted legacy assets to remain served and removed the stale Vitest
  `/static/js` alias.

### 3. Dead SPA Exports (`#63`)
- **Unused exports removed**: Deleted `ACTIVITY_DEFAULTS`,
  `getDefaultFeedState`, and the dead post-detail barrel re-export.
- **Unused disposal protocol removed**: Dropped the unused
  `createChatSocket()[Symbol.dispose]` method and its dedicated test.
- **Coverage kept active**: Restored the unrelated `A04-03` chat layout E2E
  test and fixed the desktop split-panel behavior it exposed, so this cleanup
  does not reduce live regression coverage.

### 4. Desktop Chat Layout Regression Guard
- **Split layout preserved on desktop**: The chat conversation controller now
  keeps both roster and active conversation panels visible on wide viewports,
  while preserving the existing single-panel swap behavior on narrow screens.
- **Empty conversation region reserved**: The authenticated shell renders a
  lightweight empty conversation prompt so the active chat region has a stable
  desktop footprint before a user is selected.
- **Unit coverage added**: Added a focused Vitest case proving the desktop
  split layout does not hide either chat panel during select/back flows.

## Verification Gate Satisfaction

This PR fully satisfies the verification gates for issues **#59** and
**#63**:
> - raw SQL for draft image lookup no longer lives in the handler layer
> - stale fixture tests that depended on deleted legacy files are removed
> - orphaned legacy web templates/assets are deleted while uploads/favicon/error
>   assets are preserved
> - stale `/static/js` Vitest alias and legacy asset E2E pin are removed
> - unused SPA exports, dead re-export, and unused dispose method are removed

## Testing & Validation Verified

### Automated Test Suite
- [x] `go test ./...` — PASS
- [x] `bun run policy` — PASS: Biome check and Vitest suite passing
- [x] `bun x biome check .` — PASS
- [x] `make build` — PASS: backend and frontend servers compile
- [x] `make test-e2e` — PASS: 20 Playwright tests passing, including active
  `A04-03`
- [x] `make fmt-check` — PASS (`gofmt` clean across `./cmd ./internal ./web`)
- [x] `git diff --check main...HEAD` — PASS after whitespace cleanup

### QA Checklist
- [x] Verified no remaining live imports or handlers point to
  `web/templates`, `web/static/js`, `web/static/css`, `web/static/partials`,
  or `web/static/sounds`.
- [x] Verified `web/static/uploads/.gitkeep`, `web/static/favicon.ico`, and
  `web/errors/*` remain tracked.
- [x] Verified `A04-03` remains an active E2E test instead of being skipped.
- [x] Verified wide chat layout keeps roster and active conversation regions
  visible across route changes.
- [x] Verified the drafts handler calls the db helper for image lookup.

### Manual E2E Verification
- [N/A] No manual browser verification was required; this PR is cleanup and
  boundary hygiene, with automated regression coverage preserved.

## Key Files Impacted
- `internal/db/post_drafts.go`
- `internal/handlers/drafts.go`
- `internal/tests/drafts_test.go`
- `SPA/features/chat/chat.conversation.page.js`
- `SPA/features/shell/shell.views.js`
- `SPA/tests/e2e/tickets.test.js`
- `SPA/tests/unit/features/chat/chat.conversation.page.test.js`
- `SPA/tests/integration/frontend_behavior.test.mjs`
- `SPA/core/realtime/chat-socket.js`
- `SPA/features/activity/activity.api.js`
- `SPA/features/feed/feed.state.js`
- `SPA/features/post/post.views.js`
- `vitest.config.ts`
- `web/templates/*`
- `web/static/{js,css,partials,sounds,img}/*`
