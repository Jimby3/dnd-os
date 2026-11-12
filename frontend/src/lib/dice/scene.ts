import {
	ACESFilmicToneMapping,
	AmbientLight,
	CanvasTexture,
	DirectionalLight,
	EdgesGeometry,
	Group,
	LineBasicMaterial,
	LineSegments,
	Mesh,
	MeshPhysicalMaterial,
	MeshStandardMaterial,
	PMREMGenerator,
	SRGBColorSpace,
	PerspectiveCamera,
	PlaneGeometry,
	Quaternion,
	Scene,
	ShadowMaterial,
	Vector3,
	WebGLRenderer,
	type BufferGeometry
} from 'three';
import { RoomEnvironment } from 'three/examples/jsm/environments/RoomEnvironment.js';
import { parseExpression } from './parse';
import { snapTo } from './faces';
import { bodyKinds, isPhysical, type Kind } from './kinds';
import { meshGeometry, shapeOf } from './shapes';
import { createWorld, loadPhysics, readValues, DT, type Rapier } from './sim';
import { ARENA, type Throws } from './throw';
import type { DiceRoll } from '../table/state';

const FADE_AFTER_MS = 4500;
const labels = new Map<string, CanvasTexture>();
function label(text: string) {
	let tex = labels.get(text);
	if (!tex) {
		const c = document.createElement('canvas');
		c.width = c.height = 128;
		const g = c.getContext('2d')!;
		g.font = `800 ${text.length > 2 ? 56 : 78}px "Trebuchet MS", system-ui, sans-serif`;
		g.textAlign = 'center';
		g.textBaseline = 'middle';
		g.lineJoin = 'round';
		g.lineWidth = 10;
		g.strokeStyle = 'rgba(10, 8, 4, 0.75)';
		g.strokeText(text, 64, 68);
		g.fillStyle = '#f8e6b0';
		g.fillText(text, 64, 68);
		if (text === '6' || text === '9') {
			g.strokeRect(48, 110, 32, 7);
			g.fillRect(48, 110, 32, 7);
		}
		tex = new CanvasTexture(c);
		tex.colorSpace = SRGBColorSpace;
		tex.anisotropy = 4;
		labels.set(text, tex);
	}
	return tex;
}

export type Player = { stop(): void; done: Promise<void> };

export async function createScene(canvas: HTMLCanvasElement) {
	const R: Rapier = await loadPhysics();
	const renderer = new WebGLRenderer({ canvas, alpha: true, antialias: true });
	renderer.setClearColor(0x000000, 0);
	renderer.shadowMap.enabled = true;
	renderer.toneMapping = ACESFilmicToneMapping;
	const scene = new Scene();
	const pmrem = new PMREMGenerator(renderer);
	scene.environment = pmrem.fromScene(new RoomEnvironment(), 0.04).texture;
	pmrem.dispose();
	scene.environmentIntensity = 0.35;
	const camera = new PerspectiveCamera(38, 1, 1, 200);
	scene.add(new AmbientLight(0xffffff, 0.4));
	const sun = new DirectionalLight(0xfff4e0, 2.2);
	sun.position.set(-8, 30, 10);
	sun.castShadow = true;
	sun.shadow.mapSize.set(1024, 1024);
	Object.assign(sun.shadow.camera, { left: -20, right: 20, top: 20, bottom: -20, near: 1, far: 80 });
	scene.add(sun);
	const floor = new Mesh(new PlaneGeometry(ARENA.w + 4, ARENA.d + 4), new ShadowMaterial({ opacity: 0.4 }));
	floor.rotation.x = -Math.PI / 2;
	floor.receiveShadow = true;
	scene.add(floor);

	const geometries = new Map<Kind, BufferGeometry>();
	const labelGeo = new PlaneGeometry(1, 1);
	const edgeGeos = new Map<Kind, EdgesGeometry>();
	const edgeMaterial = new LineBasicMaterial({ color: 0xd8b25a, transparent: true, opacity: 0.55 });
	// One gem color per roller, so the table can tell whose dice are whose.
	const PALETTE = [0x1f4fa8, 0x9b1d2a, 0x1d6b4a, 0x5b2a86, 0xb5651d, 0x1f6f80, 0x2b2b30, 0xa83270];
	const bodies = new Map<number, { body: MeshPhysicalMaterial; dim: MeshPhysicalMaterial }>();
	const bodyFor = (who: string) => {
		let h = 0;
		for (const ch of who) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
		const color = PALETTE[h % PALETTE.length];
		let m = bodies.get(color);
		if (!m) {
			const opts = {
				color,
				roughness: 0.3,
				metalness: 0,
				clearcoat: 0.8,
				clearcoatRoughness: 0.15,
				flatShading: true
			};
			m = {
				body: new MeshPhysicalMaterial(opts),
				dim: new MeshPhysicalMaterial({ ...opts, transparent: true, opacity: 0.3 })
			};
			bodies.set(color, m);
		}
		return m;
	};
	const labelMaterials = new Map<string, MeshStandardMaterial>();
	const labelMaterial = (text: string) => {
		let m = labelMaterials.get(text);
		if (!m) {
			m = new MeshStandardMaterial({ map: label(text), transparent: true, roughness: 0.6 });
			labelMaterials.set(text, m);
		}
		return m;
	};
	const dieMesh = (kind: Kind, tens: boolean, material: MeshPhysicalMaterial) => {
		const group = new Group();
		let geo = geometries.get(kind);
		if (!geo) geometries.set(kind, (geo = meshGeometry(kind)));
		const body = new Mesh(geo, material);
		body.castShadow = true;
		group.add(body);
		let edges = edgeGeos.get(kind);
		if (!edges) edgeGeos.set(kind, (edges = new EdgesGeometry(geo, 20)));
		group.add(new LineSegments(edges, edgeMaterial));
		const shape = shapeOf(kind);
		const size = shape.radius * (kind === 20 ? 0.5 : kind === 6 ? 0.8 : 0.58);
		for (const face of shape.faces) {
			const text = tens ? String((face.value % 10) * 10).padStart(2, '0') : String(face.value);
			const m = new Mesh(labelGeo, labelMaterial(text));
			const n = new Vector3(...face.normal);
			m.position.set(...face.center).addScaledVector(n, 0.012);
			m.quaternion.setFromUnitVectors(new Vector3(0, 0, 1), n);
			m.scale.setScalar(size);
			group.add(m);
		}
		return { group, body };
	};

	const fit = () => {
		const w = canvas.clientWidth || 1,
			h = canvas.clientHeight || 1;
		renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
		renderer.setSize(w, h, false);
		const portrait = h > w;
		camera.aspect = w / h;
		camera.up.set(portrait ? 1 : 0, 0, portrait ? 0 : -1);
		const along = portrait ? ARENA.d : ARENA.w,
			across = portrait ? ARENA.w : ARENA.d;
		const t = Math.tan((camera.fov * Math.PI) / 360);
		const height = Math.max(across / 2 / t, along / 2 / t / camera.aspect) * 1.04 + 1;
		camera.position.set(0, height, 0);
		camera.lookAt(0, 0, 0);
		camera.updateProjectionMatrix();
	};
	fit();

	let raf = 0,
		current: { sim: ReturnType<typeof createWorld>; meshes: Group[] } | null = null;
	const clear = () => {
		cancelAnimationFrame(raf);
		if (current) {
			current.meshes.forEach((m) => scene.remove(m));
			current.sim.free();
			current = null;
		}
		canvas.style.opacity = '0';
		renderer.clear();
	};
	const draw = () => {
		if (!current) return;
		current.sim.bodies.forEach((_, i) => {
			const { p, q } = current!.sim.pose(i);
			current!.meshes[i].position.set(...p);
			current!.meshes[i].quaternion.set(...q);
		});
		renderer.render(scene, camera);
	};

	/** Replay a stored roll. Resolves when the dice rest. Snaps dice to the reported faces if the replay differs. */
	const play = (roll: DiceRoll): Player => {
		clear();
		let finish: () => void = () => {};
		const done = new Promise<void>((resolve) => (finish = resolve));
		const parsed = parseExpression(roll.expression);
		const throws = roll.throws as Throws | undefined;
		if (!parsed || !throws?.bodies?.length) {
			finish();
			return { stop() {}, done };
		}
		const sides = parsed.dice;
		const physical = sides.map((s, i) => [s, i] as const).filter(([s]) => isPhysical(s));
		const sim = createWorld(R, throws);
		let at = 0;
		const meshes: Group[] = [];
		const look = bodyFor(roll.roller_account_id || roll.roller_name);
		physical.forEach(([s]) => {
			bodyKinds(s).forEach((kind, k) => {
				const { group } = dieMesh(kind, s === 100 && k === 0, look.body);
				scene.add(group);
				meshes[at++] = group;
			});
		});
		current = { sim, meshes };
		canvas.style.transition = 'none';
		canvas.style.opacity = '1';
		let steps = 0,
			last = performance.now(),
			acc = 0,
			fade: ReturnType<typeof setTimeout> | undefined;
		const settle = () => {
			const quats = sim.bodies.map((_, i) => sim.pose(i).q);
			const expected = physical.map(([, i]) => roll.dice[i]);
			if (
				readValues(
					physical.map(([s]) => s),
					quats,
					false
				)?.some((v, i) => v !== expected[i])
			) {
				let b = 0;
				physical.forEach(([s, i]) =>
					bodyKinds(s).forEach((kind, k) => {
						const v = roll.dice[i] % 100;
						const digit = s === 100 ? (k === 0 ? Math.floor(v / 10) : v % 10) : roll.dice[i];
						meshes[b].quaternion.set(...snapTo(kind, quats[b], digit === 0 ? 10 : digit));
						b++;
					})
				);
				renderer.render(scene, camera);
			}
			// Dim the dropped die of an advantage or disadvantage roll.
			if (roll.mode && roll.kept_index !== undefined) {
				const dropped = meshes[1 - roll.kept_index];
				if (dropped) (dropped.children[0] as Mesh).material = look.dim;
				renderer.render(scene, camera);
			}
			finish();
			fade = setTimeout(() => {
				canvas.style.transition = 'opacity 1.2s';
				canvas.style.opacity = '0';
			}, FADE_AFTER_MS);
		};
		const frame = (now: number) => {
			acc += Math.min(0.1, (now - last) / 1000);
			last = now;
			while (acc >= DT && steps < throws.steps) {
				sim.step();
				steps++;
				acc -= DT;
			}
			draw();
			if (steps >= throws.steps) settle();
			else raf = requestAnimationFrame(frame);
		};
		raf = requestAnimationFrame(frame);
		return {
			stop() {
				clearTimeout(fade);
				clear();
				finish();
			},
			done
		};
	};

	return {
		play,
		fit,
		clear,
		dispose() {
			clear();
			geometries.forEach((g) => g.dispose());
			labelGeo.dispose();
			edgeMaterial.dispose();
			edgeGeos.forEach((g) => g.dispose());
			bodies.forEach((m) => {
				m.body.dispose();
				m.dim.dispose();
			});
			scene.environment?.dispose();
			labelMaterials.forEach((m) => m.dispose());
			labels.forEach((t) => t.dispose());
			labels.clear();
			floor.geometry.dispose();
			(floor.material as ShadowMaterial).dispose();
			renderer.dispose();
			renderer.forceContextLoss();
		}
	};
}
