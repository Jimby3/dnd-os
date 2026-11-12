import {
	BoxGeometry,
	BufferGeometry,
	DodecahedronGeometry,
	IcosahedronGeometry,
	OctahedronGeometry,
	TetrahedronGeometry,
	Vector3
} from 'three';

import type { Kind } from './kinds';
export type { Kind };
export type Face = { value: number; normal: [number, number, number]; center: [number, number, number] };
export type Shape = { kind: Kind; vertices: Float32Array; faces: Face[]; radius: number };

function trapezohedron(): BufferGeometry {
	const c = Math.cos(Math.PI / 5),
		a = 0.105,
		h = (a * (1 + c)) / (1 - c);
	const T = new Vector3(0, h, 0),
		B = new Vector3(0, -h, 0);
	const U = (i: number) => new Vector3(Math.cos((2 * Math.PI * i) / 5), a, Math.sin((2 * Math.PI * i) / 5));
	const L = (i: number) =>
		new Vector3(
			Math.cos((2 * Math.PI * i) / 5 + Math.PI / 5),
			-a,
			Math.sin((2 * Math.PI * i) / 5 + Math.PI / 5)
		);
	const pts: Vector3[] = [];
	const tri = (p: Vector3, q: Vector3, r: Vector3) => {
		const n = new Vector3().subVectors(q, p).cross(new Vector3().subVectors(r, p));
		const mid = new Vector3().add(p).add(q).add(r);
		if (n.dot(mid) < 0) pts.push(p, r, q);
		else pts.push(p, q, r);
	};
	for (let i = 0; i < 5; i++) {
		tri(T, U(i), L(i));
		tri(T, L(i), U(i + 1));
		tri(B, L(i), U(i + 1));
		tri(B, U(i + 1), L(i + 1));
	}
	return new BufferGeometry().setFromPoints(pts);
}

function geometry(kind: Kind): { geo: BufferGeometry; scale: number } {
	switch (kind) {
		case 4:
			return { geo: new TetrahedronGeometry(1), scale: 1.1 };
		case 6:
			return { geo: new BoxGeometry(1.5, 1.5, 1.5), scale: 1 };
		case 8:
			return { geo: new OctahedronGeometry(1), scale: 1 };
		case 10:
			return { geo: trapezohedron(), scale: 1.1 };
		case 12:
			return { geo: new DodecahedronGeometry(1), scale: 1 };
		case 20:
			return { geo: new IcosahedronGeometry(1.05), scale: 1 };
	}
}

const cache = new Map<Kind, Shape>();
export function shapeOf(kind: Kind): Shape {
	const hit = cache.get(kind);
	if (hit) return hit;
	const { geo, scale } = geometry(kind);
	const g = geo.index ? geo.toNonIndexed() : geo;
	const pos = g.getAttribute('position');
	const groups: { normal: Vector3; verts: Vector3[] }[] = [];
	const unique = new Map<string, Vector3>();
	for (let t = 0; t < pos.count; t += 3) {
		const p = [0, 1, 2].map((k) => new Vector3().fromBufferAttribute(pos, t + k).multiplyScalar(scale));
		p.forEach((v) =>
			unique.set(
				v
					.toArray()
					.map((n) => n.toFixed(4))
					.join(),
				v
			)
		);
		const n = new Vector3().subVectors(p[1], p[0]).cross(new Vector3().subVectors(p[2], p[0])).normalize();
		const group = groups.find((x) => x.normal.dot(n) > 0.999);
		if (group) group.verts.push(...p);
		else groups.push({ normal: n, verts: [...p] });
	}
	// Pair opposite faces so they sum to kind + 1 where a face has an opposite.
	const values = new Array<number>(groups.length).fill(0);
	let next = 1;
	groups.forEach((group, i) => {
		if (values[i]) return;
		values[i] = next++;
		const j = groups.findIndex((x, k) => !values[k] && x.normal.dot(group.normal) < -0.999);
		if (j >= 0) values[j] = kind + 1 - values[i];
	});
	// A shape with no opposite pairs (d4) or odd leftovers may not fill 1..kind: renumber if needed.
	if (new Set(values).size !== kind || Math.max(...values) !== kind || Math.min(...values) < 1)
		values.forEach((_, i) => (values[i] = i + 1));
	const faces = groups.map((group, i) => {
		const center = new Vector3();
		const seen = new Set<string>();
		for (const v of group.verts) {
			const key = v
				.toArray()
				.map((n) => n.toFixed(4))
				.join();
			if (!seen.has(key)) {
				seen.add(key);
				center.add(v);
			}
		}
		center.divideScalar(seen.size);
		return {
			value: values[i],
			normal: group.normal.toArray() as [number, number, number],
			center: center.toArray() as [number, number, number]
		};
	});
	const vertices = new Float32Array([...unique.values()].flatMap((v) => v.toArray()));
	const radius = Math.max(...[...unique.values()].map((v) => v.length()));
	const shape = { kind, vertices, faces, radius };
	cache.set(kind, shape);
	return shape;
}

/** Scaled geometry for rendering. Faces line up with `shapeOf(kind).faces`. */
export function meshGeometry(kind: Kind): BufferGeometry {
	const { geo, scale } = geometry(kind);
	const g = geo.index ? geo.toNonIndexed() : geo;
	g.scale(scale, scale, scale);
	g.computeVertexNormals();
	return g;
}
