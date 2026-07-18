// SPA/core/bootstrap/error-handler.js
//
// Installs process-wide error surfacing so uncaught exceptions and unhandled
// promise rejections are logged instead of failing silently (issue #57).

export function installGlobalErrorHandler(windowRef) {
	if (!windowRef || typeof windowRef.addEventListener !== 'function') {
		return;
	}

	windowRef.addEventListener('error', (event) => {
		const message = event?.message ?? 'unknown error';
		const stack = event?.error?.stack;
		// eslint-disable-next-line no-console
		console.error('[global error]', message, stack ?? '');
	});

	windowRef.addEventListener('unhandledrejection', (event) => {
		const reason = event?.reason ?? 'unknown rejection';
		// eslint-disable-next-line no-console
		console.error('[unhandled rejection]', reason);
	});
}
