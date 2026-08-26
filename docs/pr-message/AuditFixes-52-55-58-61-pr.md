# Audit Fixes: Gitea issues #52, #55, #58, #61
<!-- Filename: docs/pr-message/AuditFixes-52-55-58-61-pr.md -->

Resolves four findings from the deduplicated codebase audit
(`docs/audit-reports/deduplicated-audit-report-2026-07-14.md`): a chat-data
bug cluster (#52), WebSocket robustness hardening (#55), backend layering /
auth-convention drift (#58), and removal of the dead OAuth backend (#61).
Grouped into one branch (mirroring `ekaramet/A-54…`, which bundled #54+#64).

## Summary of Changes

### 1. #52 — Chat data bugs
- **History pagination dead-end (fixed):** `fetchConversation` previously
  returned `{ messages: [], hasMore: false }` for *every* failure, so the first
  transient error froze scroll-up loading forever. It now returns an explicit
  `ok` flag; `loadOlderHistory` treats `ok: false` as retryable (leaves
  `hasMore` intact) and only ends paging on a genuine empty success.
- **Orphaned `isLoading` on conversation switch (fixed):** the switch-abandon
  guard now resets the captured state's `isLoading` before bailing.
- **Blank roster preview for image-only DMs (fixed, C+D):** `GetChatRoster`'s
  `latest` CTE now selects `image_path` and falls back to an `[image]` glyph
  when the newest DM is image-only (empty body — which the schema CHECK
  permits). The live path mirrors this via a new `previewForMessage` helper.

### 2. #55 — WebSocket hardening (`internal/handlers/ws.go`)
- **Per-pump panic recovery (fixed, Medium):** `readPump`/`writePump` run in
  their own goroutines where the HTTP `Recoverer` can't reach them. Each pump
  now recovers so a panic drops only that connection instead of crashing the
  process.
- **Origin allowlist (fixed, Low):** `CheckOrigin` no longer returns `true`
  unconditionally. `checkWSOrigin` allows an absent Origin (native clients),
  same-origin requests, and the configured `FRONTEND_URL`; everything else is
  rejected. Defense-in-depth atop `SameSite=Lax` + the in-handler session check.
- **`/ws` bypasses the `Auth` wrapper (Low):** left as-is by design — the
  handler re-validates the cookie via `GetSessionByToken`; wrapping it would
  double-validate. Documented, not changed.
- **Server→client frame drops on a full buffer (Low):** left as-is — the drop
  is documented, intentional back-pressure policy (same as Hub broadcasts) with
  no untrusted trigger today. Not changed to avoid altering delivery semantics.

### 3. #58 — Backend layering & auth-convention drift
- **AGENTS.md middleware doc corrected:** removed the stale `OptionalAuth`
  (deleted in C08) and fixed the order to the actual runtime flow
  (Recoverer → Logger → CORS; `Auth` per-route).
- **`Authorization: Bearer` fallback removed:** auth is now cookie-only, as the
  design specifies. No test relied on Bearer (all use `Cookie: session_token`).
- **ctx-first bootstrap funcs:** `InitDB`/`ApplyQASeeds` now take
  `ctx context.Context` first and thread it through Ping/Exec/Begin; all callers
  updated.

### 4. #61 — Remove retained OAuth backend
- Deleted the four `/auth/google[/callback]` + `/auth/github[/callback]` route
  registrations and the unreferenced `oauth_google.go`, `oauth_github.go`,
  `oauth_helpers.go`, and `internal/auth/oauth.go` (now-empty `internal/auth`
  package removed). OAuth DB tables retained per SDS §8. The SPA never surfaced
  these routes (a `create-app` test already asserts their absence).

## Verification Gate Satisfaction

These are audit-driven fixes rather than a track ticket; the acceptance bar is
the four issues' stated fixes, each addressed above (or explicitly left with a
by-design rationale for the two Low `#55` consistency nits).

## Testing & Validation Verified

### Automated Test Suite
- [x] `go build ./...` — clean
- [x] `go vet ./...` — clean
- [x] `go test ./...` — all packages pass (incl. `internal/tests`, ~28s)
- [x] `gofmt -l` on all changed Go files — clean
- [x] `npx vitest run` — 35 files, 338 tests pass
- [x] `npx biome check` on changed frontend files — clean

### New / updated tests
- `internal/handlers/ws_origin_test.go` — Origin gate matrix + default origin.
- `internal/tests/auth_errors_test.go` — a valid token via `Bearer` is rejected;
  the same token via cookie still authenticates.
- `internal/db/messages_test.go` — image-only roster preview → `[image]`;
  updated the Scan-error synthetic schema to include `image_path`.
- `chat.conversation.api.test.js` — new `ok`-bearing contract.
- `chat.conversation.history.test.js` — a transient older-history failure does
  not permanently block scroll-up (the core #52 regression).
- `chat.roster.logic.test.js` — `previewForMessage` body/image/empty cases.

## Key Files Impacted
- `internal/handlers/ws.go`, `internal/handlers/ws_origin_test.go`
- `internal/middleware/auth.go`
- `internal/db/db.go`, `internal/db/messages.go`
- `internal/router/router.go` (+ deleted `internal/auth/oauth.go`, `oauth_*.go`)
- `cmd/backend/server.go`, `cmd/qa-seed/main.go`
- `SPA/features/chat/chat.conversation.api.js`, `chat.conversation.page.js`
- `SPA/features/chat/chat.roster.logic.js`, `chat.roster.page.js`
- `AGENTS.md`
