import type { Token } from './state';

/** Views of the item menu: the main list, five submenus, and three small editors. */
export type MenuView =
	'main' | 'size' | 'conditions' | 'light' | 'vision' | 'aura' | 'name' | 'hp' | 'delete';
/** Actions the selection bar and the item menu share. The table page runs them. */
export type BarAction = 'hide' | 'lock' | 'duplicate' | 'remove' | 'details';

/** The 15 SRD 5e conditions. Keep in step with `conditions5e` in backend/room/state.go. */
export const conditions = [
	'blinded',
	'charmed',
	'deafened',
	'exhaustion',
	'frightened',
	'grappled',
	'incapacitated',
	'invisible',
	'paralyzed',
	'petrified',
	'poisoned',
	'prone',
	'restrained',
	'stunned',
	'unconscious'
] as const;

/** Token sizes in grid squares, with their 5e names. */
export const sizes = [
	[1, 'Medium'],
	[2, 'Large'],
	[3, 'Huge'],
	[4, 'Gargantuan']
] as const;

/**
 * What the user may do with the selected tokens. The server checks the same rules.
 * The DM acts on every token. A player acts only on tokens they own.
 */
export function tokenActions(
	selected: Token[],
	role: 'dm' | 'player',
	account: string,
	perms: Record<string, boolean>
) {
	const dm = role === 'dm',
		targets = dm ? selected : selected.filter((t) => account && t.ownerAccountId === account),
		edit = targets.length > 0 && (dm || perms['token.edit'] !== false),
		create = targets.length > 0 && (dm || perms['token.create'] !== false),
		one = targets.length === 1 && selected.length === 1;
	return {
		targets,
		rename: edit && one,
		size: edit,
		conditions: edit,
		// An owner sets light and auras on their token. Vision is for the DM.
		light: edit,
		aura: edit,
		vision: dm && targets.length > 0,
		hp: dm && one,
		hide: dm && targets.length > 0,
		lock: dm && targets.length > 0,
		duplicate: create,
		remove: create,
		details: dm && one
	};
}

/** `tokens.update` items that add a condition to every token, or remove it when all have it. */
export function toggleCondition(tokens: Token[], name: string) {
	const all = tokens.every((t) => t.conditions?.includes(name));
	return tokens.map((t) => ({
		id: t.id,
		conditions: all
			? (t.conditions ?? []).filter((c) => c !== name)
			: [...new Set([...(t.conditions ?? []), name])]
	}));
}

/** Ids of the tokens whose centre lies in the box from `a` to `b`. Locked tokens are skipped. */
export function inBox(tokens: Token[], a: { x: number; y: number }, b: { x: number; y: number }) {
	const [x1, x2] = [Math.min(a.x, b.x), Math.max(a.x, b.x)],
		[y1, y2] = [Math.min(a.y, b.y), Math.max(a.y, b.y)];
	return tokens.filter((t) => !t.locked && t.x >= x1 && t.x <= x2 && t.y >= y1 && t.y <= y2).map((t) => t.id);
}

/** Badge text for a token's conditions: the first name in full, then "+N" for the rest. */
export function conditionBadge(list: string[] = []) {
	if (!list.length) return '';
	const first = list[0].charAt(0).toUpperCase() + list[0].slice(1);
	return list.length > 1 ? `${first} +${list.length - 1}` : first;
}
