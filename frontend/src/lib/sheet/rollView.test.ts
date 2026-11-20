import { describe, expect, it } from 'vitest';
import type { SheetDetails } from '#lib/table/state.ts';
import {
	actionGroups,
	checkGroups,
	healthOutcome,
	hitDiceExpression,
	sign,
	total,
	type RollAction
} from './rollView.ts';

const action = (selector: string, values: number[] = []): RollAction => ({
	selector,
	label: selector,
	expression: '1d20',
	modifiers: values.map((value, i) => ({ label: `m${i}`, value })),
	modes: ['', 'adv', 'dis']
});
const catalog = [
	action('skill/stealth'),
	action('ability/str'),
	action('hit_dice'),
	action('attacks/0'),
	action('save/dex'),
	action('death_save'),
	action('initiative'),
	action('skill/arcana'),
	action('resources/0')
];
const health = (h: Partial<NonNullable<SheetDetails['health']>>): SheetDetails => ({
	sheet_id: 's',
	character_name: 'Mira',
	selector: 'death_save',
	label: 'Death save',
	modifiers: [],
	health: {
		kind: 'death_save',
		hp_before: 0,
		hp_after: 0,
		hp_gained: 0,
		death_save_successes: 1,
		death_save_failures: 2,
		...h
	}
});

describe('rollView', () => {
	it('signs and sums modifiers', () => {
		expect([sign(3), sign(0), sign(-2)]).toEqual(['+3', '+0', '−2']);
		expect(total(action('x', [2, 3, -1]))).toBe(4);
	});
	it('groups checks in order and drops empty groups', () => {
		const groups = checkGroups(catalog);
		expect(groups.map((g) => g.title)).toEqual(['Ability checks', 'Saving throws', 'Skills', 'Initiative']);
		expect(groups[2].actions.map((a) => a.selector)).toEqual(['skill/stealth', 'skill/arcana']);
		expect(actionGroups(catalog).map((g) => g.title)).toEqual(['Attacks', 'Resources']);
	});
	it('excludes hit dice and death save from the groups', () => {
		const all = [...checkGroups(catalog), ...actionGroups(catalog)].flatMap((g) =>
			g.actions.map((a) => a.selector)
		);
		expect(all).not.toContain('hit_dice');
		expect(all).not.toContain('death_save');
	});
	it('joins hit dice smallest first', () => {
		expect(hitDiceExpression({ 10: 1, 8: 2, 6: 0 })).toBe('2d8+1d10');
	});
	it('describes each health outcome', () => {
		expect(
			healthOutcome(health({ kind: 'hit_dice', hp_before: 3, hp_after: 10, hp_gained: 7, hit_dice: '1d8' }))
		).toBe('Healed 7 HP, 3 to 10. Hit Dice left: 1d8.');
		expect(healthOutcome(health({ kind: 'hit_dice', hp_gained: 0 }))).toBe(
			'Healed 0 HP, 0 to 0. Hit Dice left: none.'
		);
		expect(healthOutcome(health({ outcome: 'success' }))).toBe('Success. 1 success, 2 failures.');
		expect(healthOutcome(health({ outcome: 'failure' }))).toBe('Failure. 1 success, 2 failures.');
		expect(healthOutcome(health({ outcome: 'revived' }))).toBe('Natural 20: back up with 1 HP.');
		expect(healthOutcome(health({ outcome: 'stable' }))).toBe('Stable.');
		expect(healthOutcome(health({ outcome: 'dead' }))).toBe('Dead.');
		expect(healthOutcome({ ...health({}), health: undefined })).toBe('');
	});
});
