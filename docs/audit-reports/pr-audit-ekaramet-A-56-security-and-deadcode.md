# 🛡️ PR Audit: `ekaramet/A-56-security-and-deadcode`
**Date**: 2026-07-18 | **Audit Mode**: `TICKET`

## 🏁 Final Verdict
# PASS (in-scope gates green; one pre-existing e2e failure documented, out of batch scope)

---

## 📝 Ticket Compliance & Evidence
### 🎯 Ticket Scope: `A-56`, `A-57`, `A-62`
- **Affected Audit IDs**: SEC-COOKIE, SEC-TIMEOUT, SEC-AGE, SEC-HEADERS, DEAD-WS, DEAD-BE-VALIDATOR
- **Affected Requirements**: Secure session transport, server hardening (Slowloris), input bounds, defense-in-depth headers, dead-code elimination.

#### ✅ Deliverables & Verification
- ✅ **Deliverable (A-56)**: Session cookies now set `Secure` conditionally on TLS (direct `r.TLS` or `X-Forwarded-Proto: https`). Six set-cookie sites updated (`handlers/users.go`, `middleware/auth.go`, `handlers/oauth_helpers.go`). Covered by `internal/middleware/cookie_test.go`.
- ✅ **Deliverable (A-56)**: HTTP server timeouts (`ReadTimeout`/`WriteTimeout`/`IdleTimeout`) added to both entrypoints via `newServer`. Covered by `cmd/backend/server_test.go`, `cmd/frontend/server_test.go`.
- ✅ **Deliverable (A-56)**: Upper bound on registration `age` (`maxUserAge = 120`). Covered by `internal/db/users_helpers_test.go`.
- ✅ **Deliverable (A-57)**: `X-Frame-Options: DENY` + `X-Content-Type-Options: nosniff` emitted by the frontend server via `withSecurityHeaders`. Covered by `cmd/frontend/server_test.go`.
- ✅ **Deliverable (A-57)**: Inline `onclick` removed from profile error markup; replaced with `data-back` + delegated listener. Global `error`/`unhandledrejection` handlers installed (`core/bootstrap/error-handler.js`). Covered by `SPA/tests/unit/core/bootstrap/error-handler.test.js`.
- ✅ **Deliverable (A-62)**: `ws.Hub` test-only surface (`SetCallbacks`, `GetOnlineUserIDs`, `GetConnectionCount`, `onConnect`/`onDisconnect` fields) removed. `cmd/frontend/backend_validator.go` deleted; the live `backendBaseURL` symbol was preserved (moved to `route_helpers.go`) since `routes.go` depends on it. `internal/ws/connection_manager_test.go` rewritten to cover the supported API.

---

## 🔍 Detailed Findings
### 🚫 Critical Blockers
1. None.

### ⚠️ Warnings & Improvements
1. **Pre-existing e2e failure (out of scope)**: Playwright `A04-03: chat layout keeps stable roster and active regions` (`SPA/tests/e2e/tickets.test.js:398`) fails with a `chat-panel--conversation` element `hidden`. This asserts behavior for **issue #51** (chat roster hidden while a conversation is open), which is NOT in this batch. The diff touches no chat/roster/shell files; the failure is unrelated to these changes.
2. **Google Fonts CDN** (A-57, Low): left as-is. Full CSP + font allowlisting belongs to the D09 track; shell-A hardening (headers, inline-handler removal, global error handler) is complete.

### 🚀 Path to Pass
> 1. No code changes required for this batch. Resolve issue #51 separately to clear the e2e `A04-03` failure.

---

## 🛠️ Technical Metadata & Verification Gates
### ⚙️ Automated Gate Summary
- ✅: `make build` (exit=0)
- ⚠️: `make test` (Go + Vitest PASS; Playwright e2e 1 pre-existing failure — `A04-03`/issue #51, out of scope)
- ✅: `bun x biome check .` (exit=0, 149 files)
- ✅: `bun run policy` (exit=0; 336 Vitest tests)

### ✅ Architectural Consistency Checks
- ✅: **Ticket Traceability**: A-56/A-57/A-62 identified; all exist in `docs/ticket-tracker.md`.
- ✅: **Vanilla Protocol**: No frameworks introduced (only `error-handler.js`, vanilla DOM).
- ✅: **SPA Integrity**: No new HTML files; single `SPA/index.html` shell preserved.
- ✅: **Layering Defense**: `db` layer untouched for SQL; handlers call `db`/`middleware`; no `database/sql` in handlers.
- ✅: **Naming Standard**: `error-handler.js` under `core/bootstrap/`; view logic follows `{feature}.views.js`.
- ✅: **Real-time Req**: WebSocket chat/presence path unchanged (`ws.go` still fires `BroadcastPresenceUpdate` directly).
- ✅: **Auth Security**: `HttpOnly` retained on all session cookies; `Secure` now conditional on TLS.
- ✅: **Mapping Coverage**: Changes map to SEC/DEAD audit items; no requirement drift.

### 📦 Contextual Information
- **Base Branch**: `main`
- **Audit ID Registry**: A-56, A-57, A-62
- **Report Artifact**: `docs/audit-reports/pr-audit-ekaramet-A-56-security-and-deadcode.md`
