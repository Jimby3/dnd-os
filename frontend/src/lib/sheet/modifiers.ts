import { ABILITIES, SKILLS } from './skills.ts';

// Mirror of SheetData.Modifiers in backend/sheet.go. The server's values replace these after each save.
export type SheetModifiers = {
	proficiency: number;
	abilities: Record<string, number>;
	saves: Record<string, number>;
	skills: Record<string, number>;
};
type Scores = {
	level: number;
	abilities: Record<string, number>;
	save_proficiencies?: Record<string, boolean>;
	skill_proficiencies?: Record<string, number>;
};

export function modifiers(d: Scores): SheetModifiers {
	const proficiency = 2 + Math.floor((d.level - 1) / 4);
	const m: SheetModifiers = { proficiency, abilities: {}, saves: {}, skills: {} };
	for (const { key } of ABILITIES) {
		const mod = Math.floor(((d.abilities[key] ?? 0) - 10) / 2);
		m.abilities[key] = mod;
		m.saves[key] = mod + (d.save_proficiencies?.[key] ? proficiency : 0);
	}
	for (const { key, ability } of SKILLS)
		m.skills[key] = m.abilities[ability] + proficiency * (d.skill_proficiencies?.[key] ?? 0);
	return m;
}

/** "+3" or "−1", with a true minus sign. */
export const signed = (n: number) => (n < 0 ? `−${-n}` : `+${n}`);
