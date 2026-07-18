import { afterEach, describe, expect, test, vi } from 'vitest';
import { installGlobalErrorHandler } from '../../../../core/bootstrap/error-handler.js';

function createMockWindow() {
	const listeners = {};
	return {
		listeners,
		addEventListener(type, cb) {
			if (!listeners[type]) {
				listeners[type] = [];
			}
			listeners[type].push(cb);
		},
		dispatch(type, event) {
			const cbs = listeners[type] ?? [];
			cbs.forEach((cb) => {
				cb(event);
			});
		},
	};
}

afterEach(() => {
	vi.restoreAllMocks();
});

describe('installGlobalErrorHandler', () => {
	test('registers error and unhandledrejection listeners', () => {
		const win = createMockWindow();
		installGlobalErrorHandler(win);

		expect(win.listeners.error).toBeDefined();
		expect(win.listeners.unhandledrejection).toBeDefined();
		expect(win.listeners.error).toHaveLength(1);
		expect(win.listeners.unhandledrejection).toHaveLength(1);
	});

	test('logs uncaught errors via console.error', () => {
		const win = createMockWindow();
		const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
		installGlobalErrorHandler(win);

		win.dispatch('error', { message: 'boom', error: { stack: 'stack-trace' } });
		expect(spy).toHaveBeenCalledWith('[global error]', 'boom', 'stack-trace');
	});

	test('logs unhandled rejections via console.error', () => {
		const win = createMockWindow();
		const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
		installGlobalErrorHandler(win);

		win.dispatch('unhandledrejection', { reason: 'nope' });
		expect(spy).toHaveBeenCalledWith('[unhandled rejection]', 'nope');
	});

	test('no-ops when window lacks addEventListener', () => {
		expect(() => installGlobalErrorHandler(null)).not.toThrow();
	});
});
