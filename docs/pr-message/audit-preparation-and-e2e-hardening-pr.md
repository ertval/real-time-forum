# AUDIT-PREP: Adversarial Audit Verification, Hardening & Preparation Guide
<!-- Filename: docs/pr-message/audit-preparation-and-e2e-hardening-pr.md -->

This PR delivers a comprehensive adversarial verification against `docs/audit.md` (Functional Q1–Q18, Bonus Q1–Q6) and `docs/requirements.md`, strengthens the browser-level Playwright E2E test suite, and adds the authoritative `docs/audit-preparation-guide.md` covering all demonstration flows, code paths, and manual verification scripts.

## Summary of Changes

### 1. Adversarial Audit & Readiness Guide
- **Audit Preparation Guide (`docs/audit-preparation-guide.md`)**: Detailed question-by-question blueprints for every single audit question (Q1–Q18, Bonus Q1–Q6), system topology diagrams, deterministic test credentials, manual demonstration steps with browser URLs/selectors, code references, and a 5-minute quick auditor demonstration script.
- **PR Audit Report Artifact (`docs/audit-reports/pr-audit-asmyrogl-fix-final-issues.md`)**: Formal PR audit verdict and compliance breakdown satisfying `.github/prompts/pr-audit.prompt.md`.

### 2. Browser E2E Test Suite Hardening (`SPA/tests/e2e/chat.test.js`)
- **`D04-E2E-10: post creation and comment flow through browser UI`**: Validates end-to-end post creation via UI form (`#title`, `#body`, category selection, publish submit), verifies feed rendering, navigates to post detail, and posts an isolated comment.
- **`D04-E2E-11: invalid credentials rejection and login via email`**: Tests invalid credential rejection displaying the error banner (`[data-auth-error]`) and tests successful login using an email address combined with password.
- **`D04-E2E-12: sending image attachment in private message`**: Validates attaching an image in the chat composer (`[data-conversation-image-input]`), previewing thumbnail, sending over WebSocket, and verifying real-time recipient rendering of the image bubble.

### 3. Architecture & Constraint Verification
- **Zero Framework Leak**: 100% Vanilla JS ES2026+ using single shell `SPA/index.html`.
- **Zero Unauthorized Dependencies**: Strict conformance in `go.mod` (Go stdlib + `gorilla/websocket`, `mattn/go-sqlite3`, `bcrypt`, `google/uuid`).
- **Layering & Isolation**: Database functions accept `context.Context` without HTTP/JSON logic; handlers use repository methods without raw SQL; comments strictly isolated to post detail.

## Verification Gate Satisfaction

This PR fully satisfies the verification gate for the final audit readiness and acceptance criteria:
> "All functional audit items (Q1–Q18) and bonus items (Q1–Q6) from docs/audit.md are verifiable via automated test suites and reproducible step-by-step in manual browser walkthroughs. Full test umbrella passes cleanly."

## Testing & Validation Verified

### Automated Test Suite
- [x] `make test` — Passed: Backend unit/integration tests + data race detection (`-race`) + Vitest (469 tests) + Playwright (32 E2E specs).
- [x] `bun run policy` — Passed: Biome linting and Vitest test suite with 0 errors.
- [x] `bun x biome check .` — Passed: 122 files checked, 0 errors.
- [x] `bun x playwright test` — Passed: 32/32 tests passed across multi-browser contexts.

### QA Checklist
- [x] Backend Race Detection: `make test-race` passed clean.
- [x] Frontend Conformance: `bun x vitest run` passed 51 test suites (469 tests).
- [x] SPA Import Paths & CSP: `SPA/tests/unit/policy/csp-conformance.test.js` passed clean.

### Manual E2E Verification
- [x] **Real-time DM Delivery & Notifications**: Multi-browser context verification of WebSocket DM delivery without page refresh and unread count badges.
- [x] **Roster Sorting**: Tested ordering by last message timestamp DESC with alphabetical fallback for zero-message users.
- [x] **Throttled Pagination**: Verified 200ms scroll throttling loading 10 older messages at `scrollTop <= 80px` with anchor height delta preservation.
- [x] **Comment Isolation**: Confirmed comments are excluded from feed cards and load exclusively upon opening `/posts/:id`.
- [x] **All 7 Registration Fields**: Verified nickname, age, gender, first name, last name, email, and password in form and database.

## Key Files Impacted
- `docs/audit-preparation-guide.md`
- `docs/audit-reports/pr-audit-asmyrogl-fix-final-issues.md`
- `docs/pr-message/audit-preparation-and-e2e-hardening-pr.md`
- `SPA/tests/e2e/chat.test.js`

