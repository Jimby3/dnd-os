import { bodyKinds, type Kind } from './kinds';

export const ARENA = { w: 24, d: 14 }; // fixed virtual table, same for every client
export type Body = {
	kind: Kind;
	p: [number, number, number];
	q: [number, number, number, number];
	v: [number, number, number];
	w: [number, number, number];
};
export type Throws = { steps: number; bodies: Body[] };

export function rng(seed: number) {
	let a = seed >>> 0;
	return () => {
		a = (a + 0x6d2b79f5) >>> 0;
		let t = a;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

/** Throw parameters for a list of logical dice (sides each). Steps is filled in by the simulation. */
export function makeThrows(sides: number[], seed: number): Throws {
	const rand = rng(seed);
	const kinds = sides.flatMap(bodyKinds);
	const fromLeft = rand() < 0.5 ? 1 : -1;
	const bodies = kinds.map((kind, i): Body => {
		const x = fromLeft * (-ARENA.w / 2 + 2.5 + (i % 3) * 2.4);
		const z = -ARENA.d / 2 + 2.2 + (Math.floor(i / 3) % 5) * 2.4 + (rand() - 0.5) * 0.4;
		const y = 4 + Math.floor(i / 15) * 2.6 + rand();
		const u = [rand(), rand(), rand()];
		const s1 = Math.sqrt(1 - u[0]),
			s2 = Math.sqrt(u[0]);
		const q: Body['q'] = [
			s1 * Math.sin(2 * Math.PI * u[1]),
			s1 * Math.cos(2 * Math.PI * u[1]),
			s2 * Math.sin(2 * Math.PI * u[2]),
			s2 * Math.cos(2 * Math.PI * u[2])
		];
		const speed = 7 + rand() * 4; // slow enough that dice settle mid-table, not against the far wall
		const v: Body['v'] = [fromLeft * speed, -2 - rand() * 3, (rand() - 0.5) * 8];
		const w: Body['w'] = [(rand() - 0.5) * 40, (rand() - 0.5) * 40, (rand() - 0.5) * 40];
		return { kind, p: [x, y, z], q, v, w };
	});
	return { steps: 0, bodies };
}
