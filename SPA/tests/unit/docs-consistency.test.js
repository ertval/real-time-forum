import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, test } from 'vitest';

const repoRoot = join(__dirname, '..', '..', '..');

function readDoc(relPath) {
	const raw = readFileSync(join(repoRoot, relPath), 'utf8');
	return raw.replace(/\r\n/g, '\n');
}

// Issue #65: docs/architecture claim states the code does not match. These
// assertions pin the resolved (post-fix) wording so the stale claims cannot
// silently return.
describe('docs reflect implemented reality (#65)', () => {
	test('README no longer claims chat is In Progress / Proxy ready', () => {
		const readme = readDoc('README.md');
		expect(readme).not.toContain('Proxy ready');
		expect(readme).not.toMatch(/Real-Time Chat[^\n]*In Progress/);
		expect(readme).toMatch(/Real-Time Chat[^\n]*Complete/);
	});

	test('architecture.md no longer lists chat as in active development', () => {
		const arch = readDoc('architecture.md');
		expect(arch).not.toContain('Chat and messaging areas are in active development');
	});
});

// Issue #76: `core/state/` was `.gitkeep`-only while the README advertised
// "Proxy-driven state", so #65 had settled the contradiction by deleting the
// claim from SDS § 7.0. The layer now exists, so these assertions pin the claim
// to the code that backs it — a doc-only reversal would fail the last test.
describe('core/state matches its documentation (#76)', () => {
	test('SDS §7.0 documents the implemented Proxy store', () => {
		const sds = readDoc('docs/SDS.md');
		expect(sds).not.toContain('no `Proxy` layer is implemented');
		expect(sds).toContain('Proxy-based reactive global state');
		expect(sds).toContain('state/store.js');
	});

	test('README keeps its Proxy-driven state claim', () => {
		const readme = readDoc('README.md');
		expect(readme).toContain('Proxy-driven state');
	});

	test('the claim is backed by a real Proxy in core/state', () => {
		const store = readDoc('SPA/core/state/store.js');
		expect(store).toContain('new Proxy(');
		expect(store).toContain('export function createStore');

		// The slices the SDS names must actually exist and read the shared store.
		for (const slice of ['SPA/core/state/session.js', 'SPA/core/state/presence.js']) {
			expect(readDoc(slice)).toContain("from './app-state.js'");
		}
	});
});
