import { AmbientLight, CanvasTexture, DirectionalLight, Group, Mesh, MeshStandardMaterial, PerspectiveCamera, PlaneGeometry, Quaternion, Scene, ShadowMaterial, Vector3, WebGLRenderer, type BufferGeometry } from 'three';
import { parseExpression, diceSides } from './parse';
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
		g.fillStyle = '#1d1a14';
		g.font = `700 ${text.length > 2 ? 58 : 80}px Georgia, serif`;
		g.textAlign = 'center';
		g.textBaseline = 'middle';
		g.fillText(text, 64, 68);
		if (text === '6' || text === '9') g.fillRect(50, 112, 28, 7);
		tex = new CanvasTexture(c);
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
	const scene = new Scene();
	const camera = new PerspectiveCamera(38, 1, 1, 200);
	scene.add(new AmbientLight(0xffffff, 1.5));
	const sun = new DirectionalLight(0xffffff, 2.4);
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
	const bodyMaterial = new MeshStandardMaterial({ color: 0xe9dfc6, roughness: 0.45, metalness: 0.05 });
	const dimMaterial = new MeshStandardMaterial({ color: 0xe9dfc6, roughness: 0.45, transparent: true, opacity: 0.35 });
	const labelMaterials = new Map<string, MeshStandardMaterial>();
	const labelMaterial = (text: string) => {
		let m = labelMaterials.get(text);
		if (!m) { m = new MeshStandardMaterial({ map: label(text), transparent: true, roughness: 0.6 }); labelMaterials.set(text, m); }
		return m;
	};
	const dieMesh = (kind: Kind, tens: boolean) => {
		const group = new Group();
		let geo = geometries.get(kind);
		if (!geo) geometries.set(kind, (geo = meshGeometry(kind)));
		const body = new Mesh(geo, bodyMaterial);
		body.castShadow = true;
		group.add(body);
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
		const w = canvas.clientWidth || 1, h = canvas.clientHeight || 1;
		renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
		renderer.setSize(w, h, false);
		const portrait = h > w;
		camera.aspect = w / h;
		camera.up.set(portrait ? 1 : 0, 0, portrait ? 0 : -1);
		const along = portrait ? ARENA.d : ARENA.w, across = portrait ? ARENA.w : ARENA.d;
		const t = Math.tan((camera.fov * Math.PI) / 360);
		const height = Math.max(across / 2 / t, along / 2 / t / camera.aspect) * 1.04 + 1;
		camera.position.set(0, height, 0);
		camera.lookAt(0, 0, 0);
		camera.updateProjectionMatrix();
	};
	fit();

	let raf = 0, current: { sim: ReturnType<typeof createWorld>; meshes: Group[] } | null = null;
	const clear = () => {
		cancelAnimationFrame(raf);
		if (current) { current.meshes.forEach((m) => scene.remove(m)); current.sim.free(); current = null; }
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
		if (!parsed || !throws?.bodies?.length) { finish(); return { stop() {}, done }; }
		const sides = diceSides(parsed);
		const physical = sides.map((s, i) => [s, i] as const).filter(([s]) => isPhysical(s));
		const sim = createWorld(R, throws);
		let at = 0;
		const meshes: Group[] = [];
		physical.forEach(([s]) => {
			bodyKinds(s).forEach((kind, k) => {
				const { group } = dieMesh(kind, s === 100 && k === 0);
				scene.add(group);
				meshes[at++] = group;
			});
		});
		current = { sim, meshes };
		canvas.style.transition = 'none';
		canvas.style.opacity = '1';
		let steps = 0, last = performance.now(), acc = 0, fade: ReturnType<typeof setTimeout> | undefined;
		const settle = () => {
			const quats = sim.bodies.map((_, i) => sim.pose(i).q);
			const expected = physical.map(([, i]) => roll.dice[i]);
			if (readValues(physical.map(([s]) => s), quats, false)?.some((v, i) => v !== expected[i])) {
				let b = 0;
				physical.forEach(([s, i]) => bodyKinds(s).forEach((kind, k) => {
					const v = roll.dice[i] % 100;
					const digit = s === 100 ? (k === 0 ? Math.floor(v / 10) : v % 10) : roll.dice[i];
					meshes[b].quaternion.set(...snapTo(kind, quats[b], digit === 0 ? 10 : digit));
					b++;
				}));
				renderer.render(scene, camera);
			}
			// Dim the dropped die of an advantage or disadvantage roll.
			if (roll.mode && roll.kept_index !== undefined) {
				const dropped = meshes[1 - roll.kept_index];
				if (dropped) (dropped.children[0] as Mesh).material = dimMaterial;
				renderer.render(scene, camera);
			}
			finish();
			fade = setTimeout(() => { canvas.style.transition = 'opacity 1.2s'; canvas.style.opacity = '0'; }, FADE_AFTER_MS);
		};
		const frame = (now: number) => {
			acc += Math.min(0.1, (now - last) / 1000);
			last = now;
			while (acc >= DT && steps < throws.steps) { sim.step(); steps++; acc -= DT; }
			draw();
			if (steps >= throws.steps) settle(); else raf = requestAnimationFrame(frame);
		};
		raf = requestAnimationFrame(frame);
		return { stop() { clearTimeout(fade); clear(); finish(); }, done };
	};

	return {
		play, fit, clear,
		dispose() {
			clear();
			geometries.forEach((g) => g.dispose());
			labelGeo.dispose(); bodyMaterial.dispose(); dimMaterial.dispose();
			labelMaterials.forEach((m) => m.dispose());
			labels.forEach((t) => t.dispose()); labels.clear();
			floor.geometry.dispose(); (floor.material as ShadowMaterial).dispose();
			renderer.dispose(); renderer.forceContextLoss();
		}
	};
}
