import { describe, expect, it } from 'vitest';
import { applyEvent, applySnapshot, emptyState, moveToken, newId, rejectPending } from './state';

describe('table state', () => {
	it('creates unique UUIDs without secure-context-only browser APIs', () => {
		const first = newId();
		const second = newId();
		expect(first).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
		expect(second).not.toBe(first);
	});

	it('loads snapshots and applies every room change in order', () => {
		const s = emptyState();
		applySnapshot(s, { rev: 0, tokens: {}, fog: [] });
		const changes = [
			['map.set', { url: '/map.svg', width: 100, height: 80, grid: 10 }],
			['token.add', { id: 't', name: 'A', x: 5, y: 5, hidden: true }],
			['token.move', { id: 't', x: 15, y: 15 }],
			['token.update', { id: 't', hidden: false }],
			['fog.add', { id: 'f', mode: 'reveal', shape: 'poly', points: [[0, 0], [1, 1]] }],
			['fog.add', { id: 'g', mode: 'hide', shape: 'rect', points: [[0, 0], [10, 10]] }]
		] as const;
		for (const [i, [type, payload]] of changes.entries()) expect(applyEvent(s, { type, payload, rev: i + 1 })).toBe(true);
		expect(s.map?.url).toBe('/map.svg'); expect(s.tokens.t.hidden).toBe(false); expect(s.fog.map((f) => f.id)).toEqual(['f', 'g']);
		expect(applyEvent(s, { type: 'token.remove', payload: { id: 't' }, rev: 7 })).toBe(true);
		expect(applyEvent(s, { type: 'fog.clear', payload: {}, rev: 8 })).toBe(true);
		expect(s.tokens.t).toBeUndefined(); expect(s.fog).toEqual([]);
		expect(applyEvent(s, { type: 'token.add', payload: { id: 'secret', name: 'Hidden', x: 2, y: 2, hidden: true }, rev: 9 })).toBe(true);
		expect(applyEvent(s, { type: 'token.remove', payload: { id: 'secret' }, rev: 10 })).toBe(true);
		expect(s.tokens.secret).toBeUndefined();
	});
	it('flags revision gaps and restores rejected local moves', () => {
		const s = emptyState(); applySnapshot(s, { rev: 2, tokens: { t: { id: 't', name: 'A', x: 1, y: 2, hidden: false } } });
		expect(applyEvent(s, { type: 'map.set', payload: {}, rev: 4 })).toBe(false); expect(s.needsSync).toBe(true);
		moveToken(s, 't', 20, 30); rejectPending(s); expect(s.tokens.t).toMatchObject({ x: 1, y: 2 });
	});
});
