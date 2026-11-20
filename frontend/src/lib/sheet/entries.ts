export const ENTRY_LISTS = [
	'attacks',
	'spells',
	'equipment',
	'features',
	'proficiencies',
	'resources'
] as const;
export type EntryList = (typeof ENTRY_LISTS)[number];

// Mirror of dicePattern in backend/sheet.go. The parity test reads the Go file.
export const DICE = /^[0-9]{1,2}d(4|6|8|10|12|20|100)([+-][0-9]{1,3})?$/;
export const validDice = (text: string) => DICE.test(text);
