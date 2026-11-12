import { shapeOf, type Kind } from './shapes';

export type Quat = [number, number, number, number]; // x y z w

export const rotateY = (q: Quat, v: [number, number, number]) => {
	// y component of q * v
	const [x, y, z, w] = q;
	const [vx, vy, vz] = v;
	const tx = 2 * (y * vz - z * vy),
		ty = 2 * (z * vx - x * vz),
		tz = 2 * (x * vy - y * vx);
	return {
		x: vx + w * tx + (y * tz - z * ty),
		y: vy + w * ty + (z * tx - x * tz),
		z: vz + w * tz + (x * ty - y * tx)
	};
};

/** Face value and alignment (1 = flat) for a resting die. A d4 is read from the face on the floor. */
export function readFace(kind: Kind, q: Quat) {
	const sign = kind === 4 ? -1 : 1;
	let best = { value: 0, flat: -2 };
	for (const face of shapeOf(kind).faces) {
		const flat = sign * rotateY(q, face.normal).y;
		if (flat > best.flat) best = { value: face.value, flat };
	}
	return best;
}

/** Rotate q about the vertical axis and tilt it so `value` faces up (or down for a d4). */
export function snapTo(kind: Kind, q: Quat, value: number): Quat {
	const face = shapeOf(kind).faces.find((f) => f.value === value);
	if (!face) return q;
	const n = rotateY(q, face.normal);
	const target = kind === 4 ? -1 : 1;
	// shortest rotation taking n to (0, target, 0)
	const dot = n.y * target,
		cx = -n.z * target,
		cz = n.x * target; // cross(n, up)
	let r: Quat = dot < -0.9999 ? [1, 0, 0, 0] : [cx, 0, cz, 1 + dot];
	const len = Math.hypot(...r) || 1;
	r = r.map((c) => c / len) as Quat;
	const [ax, ay, az, aw] = r,
		[bx, by, bz, bw] = q;
	return [
		aw * bx + ax * bw + ay * bz - az * by,
		aw * by - ax * bz + ay * bw + az * bx,
		aw * bz + ax * by - ay * bx + az * bw,
		aw * bw - ax * bx - ay * by - az * bz
	];
}
