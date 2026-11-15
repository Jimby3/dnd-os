import { expect, test } from 'vitest';
import { inviteToken } from './invite';

test('inviteToken accepts a path, a full URL, and a bare token', () => {
	expect(inviteToken('/invite/abc_1-Z')).toBe('abc_1-Z');
	expect(inviteToken(' https://dnd.example/invite/abc?x=1 ')).toBe('abc');
	expect(inviteToken('abc')).toBe('abc');
});

test('inviteToken rejects garbage', () => {
	expect(inviteToken('')).toBeNull();
	expect(inviteToken('not a link')).toBeNull();
	expect(inviteToken('https://example.com/other')).toBeNull();
});
