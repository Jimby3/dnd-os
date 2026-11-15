// Player capabilities a DM can set. Keep in step with `Known` in backend/room/perms.go.
export const capabilities = [
	['token.move', 'Move tokens'],
	['token.edit', 'Rename, resize, and set conditions on own tokens'],
	['token.create', 'Duplicate and delete own tokens'],
	['dice.roll', 'Roll dice'],
	['combat', 'Use combat tracker'],
	['map.measure', 'Measure distances'],
	['map.pointer', 'Point at the map'],
	['drawing', 'Draw on the map'],
	['quest.status', 'Change quest status'],
	['chat', 'Send chat messages'],
	['chat.private', 'Send private messages']
] as const;
