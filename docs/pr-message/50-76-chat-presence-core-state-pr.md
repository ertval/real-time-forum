# 50 / 76: Chat Live Presence & the `core/state` Proxy Layer
<!-- Filename: docs/pr-message/50-76-chat-presence-core-state-pr.md -->

This PR resolves Gitea issues **#50** (BUG — chat live presence, roster visibility, history & previews) and **#76** (ARCH — reconcile `core/state` with SDS §7.0 / README), both derived from `docs/audit-reports/deduplicated-audit-report-2026-07-14.md`.

Closes #50
Closes #76

The two issues are fixed together because they share one root cause. `SPA/core/state/` was `.gitkeep`-only, so every slice kept its own private copy of application state — and presence, living only as `is_online` flags inside the roster's own entries array, was invisible to the open conversation. Building the mandated store (#76) gives presence a single home; the conversation and the roster then subscribe to it, which is exactly what #50's two open items needed.

Five of #50's seven items had already landed with #51/#52; this PR verifies each and adds the regression coverage they were missing, rather than re-fixing them.

## Summary of Changes

### 1. `core/state` — the mandated Proxy layer (#76)

- **`core/state/store.js` (new)**: `createStore()` returns a `Proxy` whose `set` trap notifies subscribers, so a plain assignment *is* the write API — a slice can never forget to call a setter. Offers `get` / `set` / `subscribe` / `reset`, per-key and global subscriptions, and `Object.is` change gating so a repeated presence frame does not repaint the roster on every ping. Deliberately flat: no deep reactivity, no computed values; values are immutable and swapped wholesale.
- **`core/state/app-state.js` (new)**: the single application instance, plus `resetAppState()` and an `onAppStateReset()` hook registry so slices holding a cache the store cannot see (an in-flight request) still have one reset entry point.
- **`core/state/session.js` (new)**: owns `isAuthenticated` and the signed-in user id. `create-app.js` no longer keeps the auth flag in a closure, and — more usefully — `chat.roster.page.js` and `chat.conversation.page.js` no longer resolve `GET /users/me` independently, each with its own cache. That was **two identical requests on every page load**. A failed lookup is also no longer cached forever: the in-flight slot is cleared so the next caller retries instead of being stuck with an unknown identity.
- **`core/state/presence.js` (new)**: owns the set of online user ids and the single bridge that translates the socket's `presence.snapshot` / `presence.update` frames into store writes. Both chat slices call `ensurePresenceBridge()`, guarded by a `WeakSet`, so presence works whichever mounts first.
- **`core/api/session.api.js` (new)**: `fetchCurrentUserId` moved out of `features/chat/chat.conversation.api.js`. It is a session endpoint, not a chat one, and `core/state/session.js` must not reach into a feature slice to reuse it.
- **`chat.roster.logic.js`**: `applySnapshot` / `setPresence` removed — presence reconciliation now belongs to the store. What remains is the roster-specific render-time projection, `withPresence(entries, onlineIds)`, plus a new `hasEntry` predicate. No dead code left behind.

### 2. Chat — open conversation follows live presence (#50, item 1)

- **`chat.conversation.page.js`**: the open thread froze `isOnline` at whatever the roster row carried when it was clicked. A partner coming online left the composer disabled, and one going offline left it invitingly enabled, until the user reselected them. It now subscribes to the presence store and patches in place — header badge, then the composer — instead of re-rendering the whole conversation and destroying the message list.
- **Typed text survives** the composer swap; a pending image attachment does not (its file input dies with the markup, and it must not be carried into an offline thread anyway), so its object URL is explicitly revoked.
- **Two races closed**:
  - Presence is seeded from the roster row **before** history is awaited, so a frame landing while the fetch is in flight wins over the click-time snapshot rather than being clobbered by it.
  - `seedPresenceFromRoster` now defers to a `presence.snapshot` once one has arrived. The `GET /chats` payload reflects the backend registry at query time; a snapshot is complete and authoritative, so the older REST payload can no longer resurrect a user who has since gone offline.
- **`chat.conversation.views.js`**: `renderComposer` output is wrapped in a `[data-conversation-composer-region]` block so it can be replaced on its own, the presence badge gained a `[data-conversation-presence]` hook, and `presenceClassName()` is now shared by the initial render and the live patch so the two cannot drift.

### 3. Chat — new users enter a loaded roster (#50, item 2)

- **`chat.roster.page.js`**: presence and dm frames name user ids, and the pure helpers deliberately leave unknown ids untouched, so a user who registered after the roster was fetched stayed invisible until a full page reload. An unknown id now schedules one **debounced** `fetchRoster()` (400 ms), so a snapshot listing several strangers costs one request, not one per stranger.
- **Loop-proofing**, which is most of the work here:
  - The viewer's own id is excluded — they are online but deliberately absent from their own roster, so treating them as a stranger would refetch forever.
  - Until `GET /users/me` resolves, the viewer's id is indistinguishable from a stranger's, so frames in that window are **deferred and replayed** once identity is known, rather than guessed at (guessing wrong cost a pointless refetch on every page load).
  - An id still missing after a refetch stays suppressed; only ids the refetch actually admitted become eligible again.
- A failed or empty refetch leaves the painted rows alone instead of wiping the roster.

### 4. Regression coverage for #50's already-fixed items

Verified in place, and pinned where nothing pinned them:

| # | Item | Status |
|---|------|--------|
| 3 | Roster + conversation side-by-side on wide viewports | Fixed by #51 — covered by `desktop split layout keeps both roster and conversation panels visible` |
| 4 | History dead-ends on a transient failure | Fixed by #52 (`older.ok`) — covered by `a transient older-history failure does not permanently block scroll-up` |
| 5 | Orphaned `isLoading` on conversation switch | Fixed by #52 — **was uncovered**; new test added |
| 6 | Blank roster preview for image-only DMs | Fixed by #52 — covered on both sides (`internal/db/messages_test.go` + `previewForMessage`) |
| 7 | Never-triggered `[Symbol.dispose]` in `chat-socket.js` | Already removed — **was uncovered**; new public-surface test added |

- **`chat.conversation.history.test.js`**: `switching conversations mid-load discards the in-flight batch and keeps paging alive` — holds an older-history request open, switches threads, then releases it, and asserts the abandoned batch never reaches the newly opened thread *and* that the new thread is not wedged as "loading".
- **`chat-socket.test.js`**: asserts the socket exposes exactly `open`/`close`/`send`/`isOpen` and carries no own symbols, so an unreachable `[Symbol.dispose]` cannot return (explicit resource management needs a `using` declaration, and the SPA has none).

### 5. Documentation reconciliation (#76)

- **`docs/SDS.md §7.0`**: replaced "no `Proxy` layer is implemented" (the wording #65 settled on) with a description of the layer as built — `createStore()`, the single instance, and the `session` / `presence` slices.
- **`README.md`**: unchanged, and deliberately so. Its "Proxy-driven state" claim at line 71 was the last residual drift #65 missed — rather than delete it, this PR makes it true. The new docs-consistency test now holds it to that.
- **`architecture.md`** and **`AGENTS.md`**: `core/` now described as carrying the global state store.
- **`SPA/tests/unit/docs-consistency.test.js`**: the `#65` assertions are kept, and a new `#76` block pins the claim **to the code that backs it** — it asserts a real `new Proxy(` in `core/state/store.js` and that both slices read the shared instance. A doc-only reversal now fails the suite.

## Verification Gate Satisfaction

These are audit-derived issues rather than track tickets, so the gates are the issues' own stated fixes:

> **#76** — "implement a minimal `core/state` store (get/set/subscribe) and migrate session/auth/presence into it, or update SDS §7.0 + README to drop the Proxy requirement"

Taken in the **implement** direction: the store exists with `get`/`set`/`subscribe` (plus `reset`), and session, auth, and presence all live in it. SDS §7.0 and the README now describe that layer, and the docs-consistency test ties the claim to the code.

> **#50** — "Composer not reactive to presence … Subscribe the open conversation to PRESENCE_UPDATE/SNAPSHOT; `state.isOnline` is frozen at selection today."
> "New users never enter a loaded roster … Debounced `fetchRoster()` on a presence/dm event for an unknown userId."

Both implemented as specified, via the store rather than raw DOM listeners. The remaining five items are verified fixed and now carry regression tests.

## Testing & Validation Verified

### Automated Test Suite
- [x] `make test` — **PASS**: Go (all packages), `-race` gate, 417 Vitest tests across 47 files, 28 Playwright specs.
- [x] `bun run policy` — **PASS**: Biome clean over 118 files; 417/417 Vitest.
- [x] `bun x biome check .` — **PASS**: "Checked 118 files. No fixes applied."
- [x] `make build` — **PASS**: backend and frontend binaries build clean.
- [x] `make vet` — **PASS**: no findings.
- [x] `make test-race` — **PASS**: `internal/ws`, `internal/middleware`, `internal/handlers`, `internal/db` clean under `-race`.
- [x] Vitest coverage — statements 82.35%, branches 79.33%, functions 84.47%, lines 82.35%, all above the ratcheted thresholds in `vitest.config.ts` (75/73/78/75). Thresholds left untouched.

### QA Checklist
- [x] Confirmed each of #50's seven items against the current tree before writing code — five were already fixed by #51/#52 and were **not** re-implemented; the two open ones were reproduced from the cited line numbers (`chat.conversation.page.js:77` frozen `isOnline`; `chat.roster.logic.js:29,55` no-op on unknown ids).
- [x] `bun x vitest run SPA/tests/unit/core/state` — 39 tests over the three new state modules.
- [x] `bun x vitest run SPA/tests/unit/features/chat` — 129 tests over 12 files, including the two new suites (`chat.conversation.presence.test.js`, `chat.roster.admission.test.js`).
- [x] `make verify-infra` — **ALL PASSED**: build, run→stop process management, and API proxy.
- [x] `go test ./...` — all packages ok; no backend source changed by this PR.
- [x] Store isolation: `resetAppState()` wired into `beforeEach` for every suite that mounts a chat slice or `createApp`, so the new module-level singleton cannot leak identity or presence between cases.
- [x] Verified `renderComposer(true)` still emits neither `disabled` nor `data-conversation-offline` after the markup change, so the existing view contract is unchanged.

### Automated Behavioral Verification (E2E)
- [x] **New spec `D04-E2E-08`**: opens a conversation while the peer is online, closes the peer's browser context, and asserts the input, send button, offline note and presence badge all flip — with **no reload and no reselect**. This is the behaviour #50's first item describes; the pre-existing `D04-E2E-04` only proved the disabled state for a peer who was *already* offline at open time.
- [x] Existing chat specs re-verified unchanged: `D04-E2E-01` (real-time delivery), `D04-E2E-02` (presence transition), `D04-E2E-03` (roster reorder), `D04-E2E-04` (offline composer), `D04-E2E-05` (throttled history scroll), `D04-E2E-06` (roster DM vs profile link), `D04-E2E-07` (form login restores history).
- [x] Full Playwright suite run three times. One early run showed unrelated `failed to load post: sql: no rows in result set` flakes in `tickets.test.js` under parallel load; the two subsequent full runs were **28/28 green**, and no chat spec failed in any run.
- [x] Infrastructure check: process management and API proxy verified via `make verify-infra`.

## Key Files Impacted

**New — `core/state` layer (#76)**
- `SPA/core/state/store.js`
- `SPA/core/state/app-state.js`
- `SPA/core/state/session.js`
- `SPA/core/state/presence.js`
- `SPA/core/api/session.api.js`

**Chat fixes (#50)**
- `SPA/features/chat/chat.conversation.page.js`
- `SPA/features/chat/chat.conversation.views.js`
- `SPA/features/chat/chat.conversation.css`
- `SPA/features/chat/chat.roster.page.js`
- `SPA/features/chat/chat.roster.logic.js`
- `SPA/features/chat/chat.conversation.api.js`
- `SPA/core/app/create-app.js`

**Tests**
- `SPA/tests/unit/core/state/store.test.js`, `session.test.js`, `presence.test.js`
- `SPA/tests/unit/features/chat/chat.conversation.presence.test.js`
- `SPA/tests/unit/features/chat/chat.roster.admission.test.js`
- `SPA/tests/unit/core/api/session.api.test.js`
- `SPA/tests/unit/features/chat/chat.conversation.history.test.js`
- `SPA/tests/unit/core/realtime/chat-socket.test.js`
- `SPA/tests/unit/docs-consistency.test.js`
- `SPA/tests/e2e/chat.test.js`

**Docs**
- `docs/SDS.md`
- `architecture.md`
- `AGENTS.md`

`README.md` is intentionally *not* in this list: its Proxy claim needed code, not an edit.
