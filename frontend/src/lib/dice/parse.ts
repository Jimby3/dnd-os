export type Mode = '' | 'adv' | 'dis';
export type Parsed = { count: number; sides: number; modifier: number; mode: Mode };
const pattern = /^(?:(\d{1,2})?)d(\d{1,3})(k[hl]1)?([+-]\d{1,3})?$/;
export const RULE = 'Use dS or NdS with one modifier. Use 1 to 20 dice, 2 to 100 sides, and a modifier from -100 to 100. 2d20kh1 and 2d20kl1 keep one die.';

/** Same rules as the server's ValidateRoll. Returns null when the expression is invalid. */
export function parseExpression(input: string, mode: Mode = ''): Parsed | null {
	const m = pattern.exec(input.trim());
	if (!m) return null;
	let count = m[1] ? Number(m[1]) : 1;
	const sides = Number(m[2]);
	const modifier = m[4] ? Number(m[4]) : 0;
	if (count < 1 || count > 20 || sides < 2 || sides > 100 || modifier < -100 || modifier > 100) return null;
	const keep: Mode = m[3] === 'kh1' ? 'adv' : m[3] === 'kl1' ? 'dis' : '';
	if (keep && (count !== 2 || sides !== 20 || (mode && mode !== keep))) return null;
	if (keep) mode = keep;
	if (mode) { if (sides !== 20 || count > 2) return null; count = 2; }
	return { count, sides, modifier, mode };
}

export const diceSides = (p: Parsed) => Array.from({ length: p.count }, () => p.sides);

export function buildExpression(count: number, sides: number, modifier: number) {
	return `${count}d${sides}${modifier > 0 ? `+${modifier}` : modifier < 0 ? modifier : ''}`;
}
