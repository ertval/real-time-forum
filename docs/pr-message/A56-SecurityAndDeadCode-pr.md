# Track A: Resolve issues #56, #57, #62

## Summary
Security hardening, shell defense-in-depth, and dead-code elimination across the
backend and SPA. All changes are Low-risk hygiene/security items.

## Changes by issue

### #56 — Backend hardening
- **Secure cookies**: all six `Set-Cookie` sites (`handlers/users.go`,
  `middleware/auth.go`, `handlers/oauth_helpers.go`) now set `Secure`
  conditionally on TLS — directly via `r.TLS` or behind a TLS-offloading
  proxy via `X-Forwarded-Proto: https`. Plain-HTTP local dev stays
  usable; production/TLS forces the flag.
- **HTTP timeouts**: added `ReadTimeout`/`WriteTimeout`/`IdleTimeout` to
  both entrypoints via a `newServer` constructor (mitigates Slowloris).
- **Age bound**: `validateCreateUser` now rejects `age > 120` in addition
  to the existing `age <= 0` check.

### #57 — Frontend security headers & shell hardening
- **Response headers**: the frontend server emits `X-Frame-Options: DENY`
  and `X-Content-Type-Options: nosniff` via `withSecurityHeaders`.
  (Full CSP emission is tracked separately under D09.)
- **Inline handler removed**: the only `onclick=` in the SPA (profile
  "not found" back button) is replaced with a `data-back` attribute and a
  delegated listener.
- **Global error surfacing**: `core/bootstrap/error-handler.js` installs
  `error` / `unhandledrejection` listeners so failures are logged instead
  of failing silently.

### #62 — Backend dead code
- Removed the `ws.Hub` test-only surface (`SetCallbacks`,
  `GetOnlineUserIDs`, `GetConnectionCount`) and the unused
  `onConnect`/`onDisconnect` fields. Presence continues to be broadcast
  directly by `handlers/ws.go`.
- Deleted `cmd/frontend/backend_validator.go` (every exported symbol was
  unreferenced). The live `backendBaseURL` symbol it also defined was
  preserved by moving it to `route_helpers.go`, since `routes.go`
  depends on it.

## Verification
- `go test ./...` — 322 passed (incl. new `cookie_test`, `users_helpers_test`,
  `cmd/backend/server_test`, `cmd/frontend/server_test`, rewritten
  `connection_manager_test`).
- `bun x vitest run` — 336 passed (incl. new `error-handler.test.js`).
- `bun x biome check .` — clean.
- `bun run policy` — exit 0.
- `make build` — both servers compile.
- PR audit report: `docs/audit-reports/pr-audit-ekaramet-A-56-security-and-deadcode.md`.

## Note on CI
The single Playwright e2e failure (`A04-03: chat layout keeps stable
roster and active regions`) is **pre-existing and out of scope**: it asserts
behavior for issue #51 (chat roster visibility while a conversation is open),
which this batch does not touch. No chat/roster/shell files were modified.

Closes #56
Closes #57
Closes #62
