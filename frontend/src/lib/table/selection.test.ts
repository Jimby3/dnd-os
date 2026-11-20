import { describe, expect, it } from 'vitest';
import { conditionBadge, inBox, toggleCondition, tokenActions } from './selection';
import { applyEvent, emptyState, type Token } from './state';

const tok = (id: string, extra: Partial<Token> = {}): Token => ({
	id,
	name: id,
	x: 0,
	y: 0,
	hidden: false,
	...extra
});

describe('tokenActions', () => {
	it('gives the DM every action on one token', () => {
		const a = tokenActions([tok('a')], 'dm', 'dm1', {});
		expect(a).toMatchObject({
			rename: true,
			size: true,
			hp: true,
			hide: true,
			lock: true,
			remove: true,
			details: true
		});
	});
	it('drops single-token actions for a multi-selection', () => {
		const a = tokenActions([tok('a'), tok('b')], 'dm', 'dm1', {});
		expect(a).toMatchObject({ rename: false, hp: false, details: false, size: true, remove: true });
	});
	it('lets a player act only on owned tokens, without DM actions', () => {
		const a = tokenActions([tok('a', { ownerAccountId: 'p1' }), tok('b')], 'player', 'p1', {});
		expect(a.targets.map((t) => t.id)).toEqual(['a']);
		expect(a).toMatchObject({
			rename: false,
			size: true,
			conditions: true,
			hide: false,
			lock: false,
			hp: false
		});
		expect(tokenActions([tok('b')], 'player', 'p1', {}).targets).toEqual([]);
	});
	it('gives an owner light and auras, and gives vision to the DM only', () => {
		const owned = tok('a', { ownerAccountId: 'p1' });
		expect(tokenActions([owned], 'player', 'p1', {})).toMatchObject({
			light: true,
			aura: true,
			vision: false
		});
		expect(tokenActions([owned], 'dm', 'dm1', {})).toMatchObject({ light: true, aura: true, vision: true });
		expect(tokenActions([owned], 'player', 'p1', { 'token.edit': false })).toMatchObject({
			light: false,
			aura: false
		});
	});
	it('follows the token.edit and token.create permissions', () => {
		const a = tokenActions([tok('a', { ownerAccountId: 'p1' })], 'player', 'p1', {
			'token.edit': false,
			'token.create': false
		});
		expect(a).toMatchObject({
			rename: false,
			size: false,
			conditions: false,
			duplicate: false,
			remove: false
		});
	});
});

describe('toggleCondition', () => {
	it('adds a condition when one token lacks it', () => {
		const u = toggleCondition([tok('a', { conditions: ['prone'] }), tok('b')], 'prone');
		expect(u).toEqual([
			{ id: 'a', conditions: ['prone'] },
			{ id: 'b', conditions: ['prone'] }
		]);
	});
	it('removes it when every token has it', () => {
		const u = toggleCondition([tok('a', { conditions: ['prone', 'blinded'] })], 'prone');
		expect(u).toEqual([{ id: 'a', conditions: ['blinded'] }]);
	});
});

describe('inBox', () => {
	it('selects token centres inside the box in any drag direction, and skips locked tokens', () => {
		const tokens = [
			tok('a', { x: 5, y: 5 }),
			tok('b', { x: 50, y: 50 }),
			tok('c', { x: 6, y: 6, locked: true })
		];
		expect(inBox(tokens, { x: 10, y: 10 }, { x: 0, y: 0 })).toEqual(['a']);
	});
});

describe('conditionBadge', () => {
	it('shortens names and counts the rest', () => {
		expect(conditionBadge([])).toBe('');
		expect(conditionBadge(['prone'])).toBe('Prone');
		expect(conditionBadge(['prone', 'blinded'])).toBe('Prone +1');
		expect(conditionBadge(['prone', 'blinded', 'charmed', 'stunned', 'deafened'])).toBe('Prone +4');
	});
});

describe('tokens.* events', () => {
	it('moves, updates, duplicates, and removes several tokens', () => {
		const s = emptyState();
		s.tokens = { a: tok('a'), b: tok('b') };
		s.pending = { a: tok('a'), b: tok('b') };
		applyEvent(s, { type: 'tokens.move', rev: 1, payload: { moves: [{ id: 'a', x: 70, y: 140 }] } });
		expect(s.tokens.a).toMatchObject({ x: 70, y: 140 });
		expect(Object.keys(s.pending)).toEqual(['b']);
		applyEvent(s, {
			type: 'tokens.update',
			rev: 2,
			payload: { updates: [{ id: 'b', conditions: ['prone'] }] }
		});
		expect(s.tokens.b.conditions).toEqual(['prone']);
		applyEvent(s, { type: 'tokens.duplicate', rev: 3, payload: { tokens: [tok('c')] } });
		expect(Object.keys(s.tokens)).toEqual(['a', 'b', 'c']);
		applyEvent(s, { type: 'tokens.remove', rev: 4, payload: { ids: ['a', 'c'] } });
		expect(Object.keys(s.tokens)).toEqual(['b']);
		applyEvent(s, { type: 'tokens.remove', rev: 5, payload: { ids: ['b'] } });
		expect(s.pending).toEqual({});
	});
});
