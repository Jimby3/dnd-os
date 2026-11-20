import type { SheetDetails, SheetModifier } from '#lib/table/state.ts';

// Display helpers for sheet rolls. The server builds every roll, so nothing here derives a modifier.

export type RollAction = {
	selector: string;
	label: string;
	expression: string;
	modifiers: SheetModifier[];
	modes: ('' | 'adv' | 'dis')[];
	unavailable?: string;
	hit_dice?: Record<string, number>;
	state?: 'stable' | 'dead';
};
export type RollCatalog = {
	revision: number;
	campaign_id: string | null;
	actions: RollAction[];
	private_rolls: boolean;
};
export type RollGroup = { title: string; prefix: string; actions: RollAction[] };

const checks = [
	['ability/', 'Ability checks'],
	['save/', 'Saving throws'],
	['skill/', 'Skills'],
	['initiative', 'Initiative']
];
const actions = [
	['attacks/', 'Attacks'],
	['spells/', 'Spells'],
	['equipment/', 'Equipment'],
	['features/', 'Features'],
	['proficiencies/', 'Proficiencies'],
	['resources/', 'Resources']
];

export const sign = (n: number) => (n < 0 ? `−${-n}` : `+${n}`);
export const total = (action: RollAction) => action.modifiers.reduce((n, m) => n + m.value, 0);

const group = (list: RollAction[], groups: string[][]): RollGroup[] =>
	groups
		.map(([prefix, title]) => ({ title, prefix, actions: list.filter((a) => a.selector.startsWith(prefix)) }))
		.filter((g) => g.actions.length);

export const checkGroups = (list: RollAction[]) => group(list, checks);
export const actionGroups = (list: RollAction[]) => group(list, actions);

/** Joins the Hit Dice to spend as notation, smallest die first: `{10:1,8:2}` is `2d8+1d10`. */
export const hitDiceExpression = (counts: Record<string, number>) =>
	Object.entries(counts)
		.filter(([, n]) => n > 0)
		.sort(([a], [b]) => Number(a) - Number(b))
		.map(([s, n]) => `${n}d${s}`)
		.join('+');

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** The health change of a Hit Dice or death-save roll as one sentence, or '' for other rolls. */
export function healthOutcome(details: SheetDetails) {
	const health = details.health;
	if (!health) return '';
	if (health.kind === 'hit_dice')
		return `Healed ${health.hp_gained} HP, ${health.hp_before} to ${health.hp_after}. Hit Dice left: ${health.hit_dice || 'none'}.`;
	const counters = `${count(health.death_save_successes, 'success', 'successes')}, ${count(health.death_save_failures, 'failure', 'failures')}.`;
	switch (health.outcome) {
		case 'revived':
			return 'Natural 20: back up with 1 HP.';
		case 'stable':
			return 'Stable.';
		case 'dead':
			return 'Dead.';
		case 'success':
			return `Success. ${counters}`;
		default:
			return `Failure. ${counters}`;
	}
}
