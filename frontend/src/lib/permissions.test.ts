import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';
import {
	choiceOf,
	permissions,
	resetPlayer,
	setChoice,
	setDefault,
	summary,
	type Perms
} from './permissions';

const empty: Perms = { defaults: {}, overrides: {} };

test('every capability in backend Known has a row, and no extra rows', () => {
	const go = readFileSync(new URL('../../../backend/room/perms.go', import.meta.url), 'utf8');
	const known = [...go.matchAll(/^\s*Cap\w+\s*=\s*"([^"]+)"/gm)].map((match) => match[1]);
	expect(known.length).toBeGreaterThan(0);
	expect(permissions.map((permission) => permission.key).sort()).toEqual(known.sort());
});

test('summary names the exceptions', () => {
	expect(summary(empty, 'a')).toBe('Follows defaults');
	const denied = setChoice(setChoice(empty, 'a', 'dice.roll', 'deny'), 'a', 'chat', 'deny');
	expect(summary(denied, 'a')).toBe('Deny: Roll dice, Group chat');
	expect(summary(setChoice(denied, 'a', 'combat', 'allow'), 'a')).toBe(
		'Deny: Roll dice, Group chat · Allow: Combat tracker'
	);
});

test('Default removes the override key and drops an empty account', () => {
	const denied = setChoice(empty, 'a', 'chat', 'deny');
	expect(denied.overrides).toEqual({ a: { chat: false } });
	expect(choiceOf(denied, 'a', 'chat')).toBe('deny');
	expect(setChoice(denied, 'a', 'chat', 'default').overrides).toEqual({});
	expect(resetPlayer(denied, 'a').overrides).toEqual({});
});

test('setDefault keeps chat keys', () => {
	expect(setDefault(empty, 'chat', false).defaults).toEqual({ chat: false });
});
