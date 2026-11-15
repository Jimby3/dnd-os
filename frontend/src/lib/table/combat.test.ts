import { describe, expect, it } from 'vitest';
import { initiativeMod, stripOrder } from './combat';
import type { CombatEntry } from './state';

const sheet = (data: object) => ({ owner_account_id: 'p1', data });
const entries = (n: number) =>
	Array.from({ length: n }, (_, i) => ({ id: `e${i}`, name: `E${i}`, init: 20 - i }) as CombatEntry);

describe('initiativeMod', () => {
	it('uses the sheet bonus when set', () =>
		expect(initiativeMod(sheet({ initiative_bonus: 5, abilities: { dexterity: 8 } }))).toBe(5));
	it('falls back to the Dexterity modifier', () => {
		expect(initiativeMod(sheet({ abilities: { dexterity: 15 } }))).toBe(2);
		expect(initiativeMod(sheet({ abilities: { dexterity: 7 } }))).toBe(-2);
	});
	it('gives 0 with no sheet', () => expect(initiativeMod()).toBe(0));
});

describe('stripOrder', () => {
	it('shows every entry of a short order from the current turn', () => {
		const { shown, more } = stripOrder({ round: 1, active: 'e1', entries: entries(3) });
		expect(shown.map((e) => e.id)).toEqual(['e1', 'e2', 'e0']);
		expect(more).toBe(0);
	});
	it('shows six and counts the rest of a long order', () => {
		const { shown, more } = stripOrder({ round: 1, active: '', entries: entries(9) });
		expect(shown.map((e) => e.id)).toEqual(['e0', 'e1', 'e2', 'e3', 'e4', 'e5']);
		expect(more).toBe(3);
	});
});
