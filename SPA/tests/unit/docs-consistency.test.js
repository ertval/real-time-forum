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

	test('SDS §7.0 no longer claims Proxy-based global state', () => {
		const sds = readDoc('docs/SDS.md');
		expect(sds).not.toContain('Proxy-based reactivity');
	});
});
