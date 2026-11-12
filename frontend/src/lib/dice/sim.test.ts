import { beforeAll, describe, expect, it } from 'vitest';
import { loadPhysics, rollOffline, createWorld, readValues, type Rapier } from './sim';
import { shapeOf } from './shapes';
import { KINDS, type Kind } from './kinds';
import { readFace, snapTo, type Quat } from './faces';

let R: Rapier;
beforeAll(async () => {
	R = await loadPhysics();
});

describe('shapes', () => {
	const faceCount: Record<number, number> = { 4: 4, 6: 6, 8: 8, 10: 10, 12: 12, 20: 20 };
	for (const k of KINDS)
		it(`d${k} has ${faceCount[k]} faces numbered 1..${k}`, () => {
			const s = shapeOf(k as Kind);
			expect(s.faces.map((f) => f.value).sort((a, b) => a - b)).toEqual(
				Array.from({ length: k }, (_, i) => i + 1)
			);
		});
	it('opposite d6 faces sum to 7', () => {
		const f = shapeOf(6).faces;
		for (const a of f) {
			const b = f.find(
				(x) => x.normal[0] * a.normal[0] + x.normal[1] * a.normal[1] + x.normal[2] * a.normal[2] < -0.99
			)!;
			expect(a.value + b.value).toBe(7);
		}
	});
});

describe('face reading', () => {
	for (const k of KINDS)
		it(`d${k}: identity orientation reads a face, snapTo makes every face read as requested`, () => {
			const id = [0.3, 0.2, 0.1, 0.9].map((c) => c / Math.sqrt(0.95)) as Quat;
			for (let v = 1; v <= k; v++) {
				const q = snapTo(k as Kind, id, v);
				const r = readFace(k as Kind, q);
				expect(r.value).toBe(v);
				expect(r.flat).toBeGreaterThan(0.999);
			}
		});
});

describe('determinism', () => {
	const run = (sides: number[], seed: number) => rollOffline(R, sides, seed);
	it('same seed gives identical throws and faces', () => {
		const sides = [4, 6, 8, 10, 12, 20, 100];
		const a = run(sides, 12345),
			b = run(sides, 12345);
		expect(b).toEqual(a);
		expect(a.faces).toHaveLength(7);
	});
	it('replaying stored throws reproduces the stored faces', () => {
		const sides = [20, 20, 6];
		const a = run(sides, 99);
		const sim = createWorld(R, a.throws);
		for (let i = 0; i < a.throws.steps; i++) sim.step();
		expect(
			readValues(
				sides,
				sim.bodies.map((_, i) => sim.pose(i).q)
			)
		).toEqual(a.faces);
		sim.free();
	});
	it('faces stay in range and vary across seeds', () => {
		const seen = new Set<number>();
		for (let s = 1; s <= 12; s++) {
			const { faces } = run([20], s);
			expect(faces[0]).toBeGreaterThanOrEqual(1);
			expect(faces[0]).toBeLessThanOrEqual(20);
			seen.add(faces[0]);
		}
		expect(seen.size).toBeGreaterThan(4);
	});
});
