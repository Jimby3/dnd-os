import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { DICE, validDice } from './entries.ts';
import { modifiers } from './modifiers.ts';
import { ABILITIES, nextRank, SKILLS } from './skills.ts';

const go = readFileSync(new URL('../../../../backend/sheet.go', import.meta.url), 'utf8');

describe('modifiers parity with backend/sheet.go', () => {
	it('matches the case in backend/sheet_test.go', () => {
		const m = modifiers({
			level: 5,
			abilities: { strength: 9, dexterity: 16, constitution: 12, intelligence: 10, wisdom: 14, charisma: 8 },
			save_proficiencies: { dexterity: true },
			skill_proficiencies: { stealth: 2 }
		});
		expect(m.proficiency).toBe(3);
		expect(m.abilities.strength).toBe(-1);
		expect(m.saves.dexterity).toBe(6);
		expect(m.skills.stealth).toBe(9);
	});
	it('rounds odd scores below 10 down, like Go does', () => {
		const abilities = (n: number) => ({
			strength: n,
			dexterity: n,
			constitution: n,
			intelligence: n,
			wisdom: n,
			charisma: n
		});
		const mod = (n: number) => modifiers({ level: 1, abilities: abilities(n) }).abilities.strength;
		expect([1, 2, 7, 8, 9, 10, 11, 12, 30].map(mod)).toEqual([-5, -4, -2, -1, -1, 0, 0, 1, 10]);
	});
	it('raises proficiency every four levels', () => {
		const p = (level: number) => modifiers({ level, abilities: {} }).proficiency;
		expect([1, 4, 5, 8, 9, 13, 17, 20].map(p)).toEqual([2, 2, 3, 3, 4, 5, 6, 6]);
	});
	it('lists the same abilities and skills as the Go file', () => {
		const block = (name: string) => go.match(new RegExp(`${name} = [^{]*\\{([\\s\\S]*?)\\n?\\}\\n`))![1];
		const goAbilities = [...block('var abilities').matchAll(/"(\w+)"/g)].map((x) => x[1]);
		expect(ABILITIES.map((a) => a.key)).toEqual(goAbilities);
		const goSkills = Object.fromEntries(
			[...block('var skillAbility').matchAll(/"(\w+)": "(\w+)"/g)].map((x) => [x[1], x[2]])
		);
		expect(Object.fromEntries(SKILLS.map((s) => [s.key, s.ability]))).toEqual(goSkills);
	});
});

describe('skill rank cycle', () => {
	it('goes none, proficient, expertise, none', () => {
		expect([0, 1, 2].map(nextRank)).toEqual([1, 2, 0]);
	});
});

describe('dice pattern parity with backend/sheet.go', () => {
	it('uses the same expression', () => {
		expect(go).toContain(`regexp.MustCompile(\`${DICE.source}\`)`);
	});
	it('accepts and rejects the same text', () => {
		expect(['1d8', '1d8+3', '2d6-1', '1d100+999'].every(validDice)).toBe(true);
		expect(['1d7', 'd8', '1d8+', '1d8+1000', ''].some(validDice)).toBe(false);
	});
});
