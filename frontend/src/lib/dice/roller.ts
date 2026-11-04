import { parseExpression, diceSides, RULE, type Mode } from './parse';
import { isPhysical } from './kinds';

export type RollPayload = { expression: string; mode: Mode; hidden: boolean; faces: number[]; throws?: unknown };

const rand32 = () => crypto.getRandomValues(new Uint32Array(1))[0];
const randInt = (max: number) => { const limit = Math.floor(0x100000000 / max) * max; let n; do n = rand32(); while (n >= limit); return (n % max) + 1; };

/** Roll the dice in the physics simulation and build the `dice.roll` payload. Dice with no physical shape get a random face. */
export async function rollPayload(expression: string, mode: Mode, hidden: boolean): Promise<RollPayload> {
	const parsed = parseExpression(expression, mode);
	if (!parsed) throw new Error(RULE);
	const sides = diceSides(parsed);
	const physical = sides.filter(isPhysical);
	let faces = sides.map(() => 0);
	let throws: unknown;
	if (physical.length) {
		const { loadPhysics, rollOffline } = await import('./sim'); // three and Rapier load on the first roll
		const result = rollOffline(await loadPhysics(), physical, rand32());
		throws = { ...result.throws, seed: result.seed };
		let at = 0;
		faces = sides.map((s) => (isPhysical(s) ? result.faces[at++] : 0));
	}
	faces = faces.map((f, i) => f || randInt(sides[i]));
	return { expression, mode: parsed.mode, hidden, faces, throws };
}
