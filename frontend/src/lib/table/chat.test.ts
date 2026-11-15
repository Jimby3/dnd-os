import { describe, expect, it } from 'vitest';
import { parseWhisper, recipientLabel, replyTargets, type Member } from './chat';
import type { ChatMessage } from './state';

const members: Member[] = [
	{ account_id: 'me', display_name: 'Mia', role: 'player' },
	{ account_id: 'a', display_name: 'Ana', role: 'player' },
	{ account_id: 'b', display_name: 'Ben', role: 'player' },
	{ account_id: 'c', display_name: 'Anders', role: 'player' },
	{ account_id: 'd', display_name: 'Dee', role: 'dm' }
];

describe('parseWhisper', () => {
	it('ignores normal text', () => {
		expect(parseWhisper('hello /w Ben', members, 'me')).toBeNull();
		expect(parseWhisper('/whisper Ben hi', members, 'me')).toBeNull();
	});
	it('matches a unique prefix', () => {
		expect(parseWhisper('/w be  hi there', members, 'me')).toEqual({ to: ['b'], text: 'hi there' });
	});
	it('prefers an exact name over a longer prefix match', () => {
		expect(parseWhisper('/w Ana hi', members, 'me')).toEqual({ to: ['a'], text: 'hi' });
	});
	it('rejects an ambiguous prefix', () => {
		expect(parseWhisper('/w an hi', members, 'me')).toEqual({ error: 'More than one person matches an.' });
	});
	it('rejects an unknown name, yourself, and a missing message', () => {
		expect(parseWhisper('/w zed hi', members, 'me')).toHaveProperty('error');
		expect(parseWhisper('/w mia hi', members, 'me')).toHaveProperty('error');
		expect(parseWhisper('/w ben', members, 'me')).toHaveProperty('error');
		expect(parseWhisper('/w', members, 'me')).toHaveProperty('error');
	});
});

describe('recipientLabel', () => {
	it('names one or two, counts three or more', () => {
		expect(recipientLabel([], members)).toBe('Everyone');
		expect(recipientLabel(['a'], members)).toBe('Ana');
		expect(recipientLabel(['a', 'b'], members)).toBe('Ana, Ben');
		expect(recipientLabel(['a', 'b', 'c'], members)).toBe('3 people');
	});
});

describe('replyTargets', () => {
	const message = { sender_account_id: 'a', to: ['me', 'b'] } as ChatMessage;
	it('targets the sender and other recipients without self', () => {
		expect(replyTargets(message, 'me')).toEqual(['a', 'b']);
	});
	it('drops self when self sent it', () => {
		expect(replyTargets({ ...message, sender_account_id: 'me', to: ['a'] }, 'me')).toEqual(['a']);
	});
});
