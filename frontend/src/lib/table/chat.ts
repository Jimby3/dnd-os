import type { ChatMessage } from './state';

export type Member = { account_id: string; display_name: string; role: 'dm' | 'player' };

// Parse "/w name text". Returns null when the text is not a whisper.
// The name is the first word. It matches the start of one member's display name.
export function parseWhisper(
	text: string,
	members: Member[],
	selfId: string
): { to: string[]; text: string } | { error: string } | null {
	const match = /^\/w(?:\s+(\S+)(?:\s+([\s\S]*))?)?$/i.exec(text.trim());
	if (!match) return null;
	const [, name, body = ''] = match;
	if (!name) return { error: 'Use /w name message.' };
	const prefix = name.toLowerCase();
	const found = members.filter(
		(m) => m.account_id !== selfId && m.display_name.toLowerCase().startsWith(prefix)
	);
	if (!found.length) return { error: `No one at the table is named ${name}.` };
	const exact = found.filter((m) => m.display_name.toLowerCase() === prefix);
	if (found.length > 1 && exact.length !== 1) return { error: `More than one person matches ${name}.` };
	if (!body.trim()) return { error: 'Add a message after the name.' };
	return { to: [(exact[0] ?? found[0]).account_id], text: body.trim() };
}

// "Ana", "Ana, Ben", or "3 people". Empty means everyone.
export function recipientLabel(to: string[], members: Member[]): string {
	if (!to.length) return 'Everyone';
	if (to.length > 2) return `${to.length} people`;
	return to.map((id) => members.find((m) => m.account_id === id)?.display_name ?? 'Unknown').join(', ');
}

// A reply goes to the sender and the other recipients, never to yourself.
export function replyTargets(message: ChatMessage, selfId: string): string[] {
	return [...new Set([message.sender_account_id, ...message.to])].filter((id) => id !== selfId);
}
