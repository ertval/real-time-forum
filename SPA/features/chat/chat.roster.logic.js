// SPA/features/chat/chat.roster.logic.js
//
// Pure state transitions for the live roster. Each helper takes the current
// entries array and returns a NEW array (immutable updates via array-by-copy),
// so the page layer can diff/re-render without worrying about shared mutation.

function entryId(entry) {
	return Number(entry?.user_id ?? 0);
}

// Projects the store's presence slice (`core/state/presence.js`) onto the
// roster rows. Presence itself is NOT owned here any more (issue #76): this is
// only the render-time mapping from "set of online ids" to per-row is_online.
export function withPresence(entries, onlineIds) {
	if (!Array.isArray(entries)) {
		return [];
	}

	const online = onlineIds instanceof Set ? onlineIds : new Set();
	return entries.map((entry) => ({ ...entry, is_online: online.has(entryId(entry)) }));
}

// Whether a user id already has a row. Drives the refetch that admits users who
// registered after this roster was loaded (issue #50).
export function hasEntry(entries, userId) {
	const target = Number(userId ?? 0);
	return Array.isArray(entries) && entries.some((entry) => entryId(entry) === target);
}

// Roster preview text for a live DM frame: the trimmed body, or a "[image]"
// glyph for an image-only message (empty body + image attachment). Mirrors the
// C05 roster SQL so a live update and a refetch render the same preview.
export function previewForMessage(message) {
	const body = String(message?.body ?? '').trim();
	if (body.length > 0) {
		return body;
	}
	const imageUrl = message?.image_url;
	return typeof imageUrl === 'string' && imageUrl.length > 0 ? '[image]' : '';
}

// Message activity (sent or received) moves the conversation partner to the top
// of the roster and refreshes their last-message preview — mirroring the
// backend C05 ordering (most-recent-message first) without a refetch.
export function moveToTopForMessage(entries, otherUserId, preview) {
	if (!Array.isArray(entries)) {
		return [];
	}

	const target = Number(otherUserId ?? 0);
	const index = entries.findIndex((entry) => entryId(entry) === target);
	if (index === -1) {
		return entries.slice();
	}

	const updated = {
		...entries[index],
		last_message_preview:
			typeof preview === 'string' && preview.length > 0
				? preview
				: entries[index].last_message_preview,
	};

	return [updated, ...entries.slice(0, index), ...entries.slice(index + 1)];
}
