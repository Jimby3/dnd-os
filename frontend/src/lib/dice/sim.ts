import type RapierType from '@dimforge/rapier3d-deterministic-compat';
import { readFace, type Quat } from './faces';
import { bodyKinds } from './kinds';
import { shapeOf } from './shapes';
import { ARENA, makeThrows, type Throws } from './throw';

export type Rapier = typeof RapierType;
export const DT = 1 / 60;
const MAX_STEPS = 900;
let loading: Promise<Rapier> | undefined;
export function loadPhysics(): Promise<Rapier> {
	return (loading ??= import('@dimforge/rapier3d-deterministic-compat').then(async (m) => {
		await m.default.init();
		return m.default;
	}));
}

export function createWorld(R: Rapier, throws: Throws) {
	const world = new R.World({ x: 0, y: -32, z: 0 });
	world.timestep = DT;
	const wall = (hx: number, hy: number, hz: number, x: number, y: number, z: number) =>
		world.createCollider(
			R.ColliderDesc.cuboid(hx, hy, hz).setTranslation(x, y, z).setRestitution(0.35).setFriction(0.6)
		);
	const { w, d } = ARENA;
	wall(w, 1, d, 0, -1, 0);
	wall(1, 20, d, -w / 2 - 1, 19, 0);
	wall(1, 20, d, w / 2 + 1, 19, 0);
	wall(w, 20, 1, 0, 19, -d / 2 - 1);
	wall(w, 20, 1, 0, 19, d / 2 + 1);
	wall(w, 1, d, 0, 40, 0);
	const bodies = throws.bodies.map((b) => {
		const body = world.createRigidBody(
			R.RigidBodyDesc.dynamic()
				.setTranslation(...b.p)
				.setRotation({ x: b.q[0], y: b.q[1], z: b.q[2], w: b.q[3] })
				.setLinvel(...b.v)
				.setAngvel({ x: b.w[0], y: b.w[1], z: b.w[2] })
				.setLinearDamping(0.15)
				.setAngularDamping(0.2)
		);
		world.createCollider(
			R.ColliderDesc.convexHull(shapeOf(b.kind).vertices)!
				.setRestitution(0.35)
				.setFriction(0.6)
				.setDensity(1),
			body
		);
		return body;
	});
	return {
		world,
		bodies,
		step: () => world.step(),
		pose: (i: number) => {
			const t = bodies[i].translation(),
				r = bodies[i].rotation();
			return { p: [t.x, t.y, t.z] as [number, number, number], q: [r.x, r.y, r.z, r.w] as Quat };
		},
		settled: () =>
			bodies.every((b) => {
				const l = b.linvel(),
					a = b.angvel();
				return Math.hypot(l.x, l.y, l.z) < 0.04 && Math.hypot(a.x, a.y, a.z) < 0.08;
			}),
		free: () => world.free()
	};
}

/** Value of each logical die from the body orientations. Returns null if any die rests off-flat. */
export function readValues(sides: number[], quats: Quat[], strict = true): number[] | null {
	let at = 0;
	const out: number[] = [];
	for (const s of sides) {
		const digits = bodyKinds(s).map((kind) => {
			const read = readFace(kind, quats[at++]);
			return strict && read.flat < 0.98 ? -1 : read.value;
		});
		if (digits.includes(-1)) return null;
		out.push(s === 100 ? (digits[0] % 10) * 10 + (digits[1] % 10) || 100 : digits[0]);
	}
	return out;
}

/** Run one throw to rest. Returns null when it never settles flat. */
export function runThrow(
	R: Rapier,
	sides: number[],
	seed: number
): { throws: Throws; faces: number[] } | null {
	const throws = makeThrows(sides, seed);
	const sim = createWorld(R, throws);
	let still = 0,
		steps = 0;
	while (steps < MAX_STEPS) {
		sim.step();
		steps++;
		still = sim.settled() ? still + 1 : 0;
		if (still >= 20) break;
	}
	const quats = sim.bodies.map((_, i) => sim.pose(i).q);
	const faces = still >= 20 ? readValues(sides, quats) : null;
	sim.free();
	return faces ? { throws: { ...throws, steps }, faces } : null;
}

/** Roll physical dice offline; re-throws from the next seed until all dice rest flat. */
export function rollOffline(R: Rapier, sides: number[], seed: number) {
	for (let attempt = 0; attempt < 40; attempt++) {
		const result = runThrow(R, sides, (seed + attempt * 7919) >>> 0);
		if (result) return { seed: (seed + attempt * 7919) >>> 0, ...result };
	}
	throw new Error('dice never settled');
}
