# A-65: ARCH / CI / Roster Hygiene

This PR resolves Gitea issues **#51, #65, #67, #68** (Track A — CI, ARCH, and chat-roster hygiene derived from the deduplicated audit report).

Closes #51
Closes #65
Closes #67
Closes #68

## Summary of Changes

### 1. Backend test coverage (#67)
- `internal/ws/connection_manager_test.go`: added `TestConcurrentAddRemove`, a goroutine stress test that hammers `Hub.Add`/`Remove` and asserts the presence map settles empty — only meaningful under `-race`.
- `internal/middleware/auth_test.go` (new): table-driven unit test for the `Auth` chokepoint (valid / expired / invalid / missing cookie) driven against an in-memory SQLite DB with hand-inserted session rows.
- `Makefile` / `.github/workflows/ci.yml`: added a real `-race` gate. Previously no target ran `-race`, so the concurrency test above could not fail. `make test-race` covers the packages carrying concurrent state and runs from `make test` and CI; `./internal/tests` is excluded because it goes from 37s to ~351s under `-race` (`make test-race-all` runs the full sweep, currently clean).

### 2. Roster → profile link (#68)
- `SPA/features/chat/chat.roster.views.js`: each roster entry now renders two **sibling** controls — the DM-open row (`[data-roster-user-id]`) and a dedicated profile link (`a.chat-roster__profile[data-link]` → `/profile/<id>`), satisfying the A07/D01 gate ("profile accessible from the chat roster").
  The link must not nest inside the row: a nested `a[data-link]` is claimed by both the roster's click handler and the global router handler in `core/app/create-app.js`, so clicking a username opened the DM and then immediately routed away to the profile. Keeping them siblings means `closest()` resolves each click to exactly one handler, and it lifts the focusable anchor out of the `role="button"` subtree that ARIA forbids.
- `SPA/tests/e2e/chat.test.js` (new): the two-context Playwright suite #68 asks for — real-time DM delivery, presence transition, roster reorder, offline-composer disable, and throttled history scroll, plus roster-link and form-login guards. Auth runs through the rendered forms, not `page.request.post`.
- Audit traceability: corrected `docs/audit-reports/audit-e2e-coverage-2026-04-18.md` (stale `file:///` path + "Not Started" rows) and `docs/audit-reports/D07-final-acceptance-validation-2026-06-20.md` (over-citation of `chat.roster.logic.test.js` for *initial* roster ordering — that test only covers live reorder).

### 3. Stale docs / architecture reconciliation (#65)
- `README.md`, `architecture.md`, `docs/SDS.md §7.0` reconciled to implemented reality: chat is complete (not "In Progress / Proxy ready"), OAuth helpers are retained-but-not-primary, and there is no `Proxy`-based global state.
- `SPA/tests/unit/docs-consistency.test.js` (new) pins the resolved wording so the stale claims cannot silently return.

### 4. Chat roster visibility bug (#51)
- Already fixed on `main` by commit `070e9aa`, which added the identical `.chat-panel[hidden] { display: flex }` override at `@media (min-width: 861px)`. This branch had independently re-added the same rule at `1024px`, which conflicted with `main` and would have regressed 861–1023px viewports.
- Resolved by keeping `main`'s 861px breakpoint and carrying over this branch's explanatory comment. No behavioural change beyond what `main` already ships; `A04-03` was already green on `main`.

## Verification Gate Satisfaction
- `make build` → exit 0
- `make test` (Go + `-race` + Vitest + Playwright E2E) → exit 0
- `bun x biome check .` → exit 0
- `bun run policy` → exit 0
- Merges cleanly into `main`.
