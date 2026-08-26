# B-53: Feed/Post Race Fixes, Reaction Guards, and CSS URL Escaping
<!-- Filename: docs/pr-message/B-53-feed-post-race-fixes-pr.md -->

This PR resolves Gitea issue `#53` by tightening the SPA feed, post form, and
reaction paths against client-side race conditions while fixing the audited
CSS-context escaping issue in post-card image rendering. The changes stay inside
the Track-B feed/post/reaction surface and preserve the existing backend API
contracts.

A review-discovered A04 layout regression is also fixed so the branch remains
green under the full Playwright ticket suite.

Closes #53

## Summary of Changes

### 1. Feed Request Sequencing
- **Generation guard**: Feed renders now carry a monotonically increasing
  request id so stale post-list responses cannot overwrite a newer category,
  page, or per-page selection.
- **State snapshots**: Each feed request renders from a snapshot of the state
  that issued it, avoiding mutated shared state when responses resolve out of
  order.
- **Regression coverage**: Added a focused feed page unit test that resolves two
  post requests out of order and verifies the last-issued request remains on
  screen.

### 2. Post Form Teardown Safety
- **Mounted guard**: Create/edit submit handlers now check that the form/root is
  still connected before applying success/error feedback or navigating after an
  awaited request.
- **Busy-state cleanup guard**: Detached forms are no longer mutated in the
  submit `finally` path.
- **Regression coverage**: Added a create-submit test proving an in-flight post
  creation does not navigate after the route has been torn down.

### 3. Reaction Re-entrancy and Scope Fixes
- **In-flight guard**: A reaction wrapper is marked pending while its request is
  active, so rapid repeated clicks cannot send duplicate mutations.
- **Optimistic UI with rollback**: Reaction buttons flip immediately, then
  revert if the user is unauthenticated, the request fails, or the async path
  throws; counts still update from the server response.
- **Scoped opposite lookup**: The opposite reaction button is resolved inside
  the current `.reactions` wrapper, not from the broader post/comment container.
- **Regression coverage**: Added tests for rapid clicks, scoped opposite lookup,
  failure rollback, unauthenticated rollback, and existing post/comment
  reaction flows.

### 4. CSS-Context Image URL Safety
- **Upload-path validation**: Post-card image rendering now accepts only
  `/static/uploads/...` paths before rendering image markup.
- **CSS URL escaping**: The ambient inline `background-image` path now uses a
  CSS-string escaper instead of HTML escaping.
- **Regression coverage**: Added post-card view tests proving valid upload
  images render and non-upload URLs are not injected into the CSS `url()`
  context.

### 5. Review Follow-up: A04 Chat Layout Stability
- **Desktop split layout**: The chat roster and active conversation regions stay
  visible together on desktop, satisfying the shared-shell layout contract.
- **Mobile swap preserved**: Small screens still swap between roster and open
  conversation with the existing back control.
- **Regression coverage**: Added a chat conversation page unit test that proves
  split layout keeps both panels visible through init, selection, and back.

## Verification Gate Satisfaction

This PR fully satisfies the audit gate for issue **#53**:
> - feed pagination/filter responses are sequenced so stale responses cannot
>   overwrite newer selections
> - in-flight post create/edit submits do not navigate after teardown
> - reaction clicks are guarded against re-entrancy
> - opposite reaction lookup is scoped to the current reaction wrapper
> - reaction behavior matches SDS §7.4.2 optimistic flip + rollback
> - post-card image URLs are handled safely for CSS `url()` context

## Testing & Validation Verified

### Automated Test Suite
- [x] `bun run policy` — PASS: Biome check clean, Vitest 37 files / 339 tests
  passing
- [x] `go test ./...` — PASS
- [x] `make build` — PASS: backend and frontend servers compile
- [x] `git diff --check` — PASS
- [x] `make test-e2e` — PASS: Playwright ticket suite 21/21 passing
- [x] Targeted Vitest for feed/post/reaction/post-card regressions — PASS

### QA Checklist
- [x] Feed stale response cannot overwrite a newer page/per-page render
- [x] Post creation does not navigate after form teardown
- [x] Rapid reaction clicks issue only one mutation while pending
- [x] Failed or unauthenticated reaction requests roll optimistic state back
- [x] Opposite reaction lookup stays within the current `.reactions` wrapper
- [x] Non-upload image URLs do not reach post-card CSS `url()` markup
- [x] Backend API contracts unchanged

## Key Files Impacted
- `SPA/features/chat/chat.conversation.page.js`
- `SPA/features/feed/feed.page.js`
- `SPA/features/post/post.page.js`
- `SPA/features/post/post.reactions.bindings.js`
- `SPA/features/post/post-card.views.js`
- `SPA/features/shell/shell.views.js`
- `SPA/tests/unit/features/chat/chat.conversation.page.test.js`
- `SPA/tests/unit/features/feed/feed.page.test.js`
- `SPA/tests/unit/features/post/post.page.test.js`
- `SPA/tests/unit/features/post/post.reactions.bindings.test.js`
- `SPA/tests/unit/features/post/post-card.views.test.js`
