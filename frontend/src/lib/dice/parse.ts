export type Mode = '' | 'adv' | 'dis';
/** `dice` holds the sides of each die, in roll order. */
export type Parsed = { dice: number[]; modifier: number; mode: Mode };
const pattern = /^((?:\d{1,2})?d\d{1,3}(?:\+(?:\d{1,2})?d\d{1,3})*)(k[hl]1)?([+-]\d{1,3})?$/;
export const RULE =
	'Use NdS terms joined by + with one modifier, like 2d20+1d6+3. Use 1 to 20 dice, 2 to 100 sides, and a modifier from -100 to 100. Advantage needs a single d20.';

/** Same rules as the server's ValidateRoll. Returns null when the expression is invalid. */
export function parseExpression(input: string, mode: Mode = ''): Parsed | null {
	const m = pattern.exec(input.trim());
	if (!m) return null;
	const terms = m[1].split('+').map((t) => {
		const [c, s] = t.split('d');
		return { count: c ? Number(c) : 1, sides: Number(s) };
	});
	const modifier = m[3] ? Number(m[3]) : 0;
	if (
		terms.some((t) => t.count < 1 || t.sides < 2 || t.sides > 100) ||
		terms.reduce((n, t) => n + t.count, 0) > 20 ||
		modifier < -100 ||
		modifier > 100
	)
		return null;
	const single20 = terms.length === 1 && terms[0].sides === 20;
	const keep: Mode = m[2] === 'kh1' ? 'adv' : m[2] === 'kl1' ? 'dis' : '';
	if (keep && (!single20 || terms[0].count !== 2 || (mode && mode !== keep))) return null;
	if (keep) mode = keep;
	if (mode) {
		if (!single20 || terms[0].count > 2) return null;
		terms[0].count = 2;
	}
	return { dice: terms.flatMap((t) => Array(t.count).fill(t.sides)), modifier, mode };
}

/** Build `2d20+1d6+3` from a pool of sides to counts. */
export function buildExpression(pool: Record<number, number>, modifier: number) {
	const terms = Object.entries(pool)
		.filter(([, n]) => n > 0)
		.sort(([a], [b]) => Number(b) - Number(a))
		.map(([s, n]) => `${n}d${s}`);
	return terms.length
		? `${terms.join('+')}${modifier > 0 ? `+${modifier}` : modifier < 0 ? modifier : ''}`
		: '';
}
