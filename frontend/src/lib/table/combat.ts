import type { Combat, CombatEntry } from './state';

/** The part of a character sheet that sets initiative. */
export type Sheet = {
	owner_account_id: string;
	data: { name?: string; initiative_bonus?: number; abilities?: Record<string, number> };
};

/** The initiative modifier: the sheet's bonus when set, else the Dexterity modifier. No sheet gives 0. */
export function initiativeMod(sheet?: Sheet) {
	if (!sheet) return 0;
	const mod = sheet.data.initiative_bonus || Math.floor(((sheet.data.abilities?.dexterity ?? 10) - 10) / 2);
	return Math.max(-20, Math.min(20, mod));
}

/** The strip's portraits: up to `max` entries in turn order from the current one, and the count left out. */
export function stripOrder(combat: Combat, max = 6): { shown: CombatEntry[]; more: number } {
	const at = Math.max(
		0,
		combat.entries.findIndex((e) => e.id === combat.active)
	);
	const order = [...combat.entries.slice(at), ...combat.entries.slice(0, at)];
	return { shown: order.slice(0, max), more: Math.max(0, order.length - max) };
}
