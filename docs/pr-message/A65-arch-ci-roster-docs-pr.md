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

### 2. Roster → profile link (#68)
- `SPA/features/chat/chat.roster.views.js`: the roster username now renders as `<a data-link class="profile-link" href="/profile/<id>">` (HTML-escaped), satisfying the A07/D01 gate ("profile accessible from the chat roster"). Added a Vitest asserting the link.
- Audit traceability: corrected `docs/audit-reports/audit-e2e-coverage-2026-04-18.md` (stale `file:///` path + "Not Started" rows) and `docs/audit-reports/D07-final-acceptance-validation-2026-06-20.md` (over-citation of `chat.roster.logic.test.js` for *initial* roster ordering — that test only covers live reorder).

### 3. Stale docs / architecture reconciliation (#65)
- `README.md`, `architecture.md`, `docs/SDS.md §7.0` reconciled to implemented reality: chat is complete (not "In Progress / Proxy ready"), OAuth helpers are retained-but-not-primary, and there is no `Proxy`-based global state.
- `SPA/tests/unit/docs-consistency.test.js` (new) pins the resolved wording so the stale claims cannot silently return.

### 4. Chat roster visibility bug (#51)
- `SPA/features/shell/shell.css`: on wide viewports (≥1024px) both the roster and conversation panels stay visible at all times (overrides the `hidden` single-slot toggle); narrow/mobile widths keep the single-slot experience. This also repairs the previously-failing `A04-03` E2E acceptance test.

## Verification Gate Satisfaction
- `make build` → exit 0
- `make test` (Go + Vitest + Playwright E2E) → exit 0 (the pre-existing red `A04-03` is now green)
- `bun x biome check .` → exit 0
- `bun run policy` → exit 0
- PR audit: `docs/audit-reports/pr-audit-ekaramet-A-65-arch-ci-roster-docs.md` → **PASS**
