// Mirror of `abilities` and `skillAbility` in backend/sheet.go. The parity test reads the Go file.
export const ABILITIES = [
	{ key: 'strength', label: 'Strength', abbr: 'STR' },
	{ key: 'dexterity', label: 'Dexterity', abbr: 'DEX' },
	{ key: 'constitution', label: 'Constitution', abbr: 'CON' },
	{ key: 'intelligence', label: 'Intelligence', abbr: 'INT' },
	{ key: 'wisdom', label: 'Wisdom', abbr: 'WIS' },
	{ key: 'charisma', label: 'Charisma', abbr: 'CHA' }
] as const;

export type Ability = (typeof ABILITIES)[number]['key'];

export const SKILLS: { key: string; label: string; ability: Ability }[] = [
	{ key: 'acrobatics', label: 'Acrobatics', ability: 'dexterity' },
	{ key: 'animal_handling', label: 'Animal Handling', ability: 'wisdom' },
	{ key: 'arcana', label: 'Arcana', ability: 'intelligence' },
	{ key: 'athletics', label: 'Athletics', ability: 'strength' },
	{ key: 'deception', label: 'Deception', ability: 'charisma' },
	{ key: 'history', label: 'History', ability: 'intelligence' },
	{ key: 'insight', label: 'Insight', ability: 'wisdom' },
	{ key: 'intimidation', label: 'Intimidation', ability: 'charisma' },
	{ key: 'investigation', label: 'Investigation', ability: 'intelligence' },
	{ key: 'medicine', label: 'Medicine', ability: 'wisdom' },
	{ key: 'nature', label: 'Nature', ability: 'intelligence' },
	{ key: 'perception', label: 'Perception', ability: 'wisdom' },
	{ key: 'performance', label: 'Performance', ability: 'charisma' },
	{ key: 'persuasion', label: 'Persuasion', ability: 'charisma' },
	{ key: 'religion', label: 'Religion', ability: 'intelligence' },
	{ key: 'sleight_of_hand', label: 'Sleight of Hand', ability: 'dexterity' },
	{ key: 'stealth', label: 'Stealth', ability: 'dexterity' },
	{ key: 'survival', label: 'Survival', ability: 'wisdom' }
];

/** Ranks cycle none, proficient, expertise. */
export const nextRank = (rank: number) => (rank + 1) % 3;
