<script lang="ts">
	import { onMount } from 'svelte';
	import type * as Pixi from 'pixi.js';
	import { lines } from './gridAlign';
	import type { LibraryAsset } from './assets';
	import {
		addWaypoint,
		drawingAt,
		maxMeasurePoints,
		measureLabel,
		radiusLabel,
		ownerColor,
		ownerColors,
		pathFeet,
		pingRings,
		pointerAlpha,
		pushTrail,
		drawingBox,
		dropCell,
		freeCell,
		newId,
		noteSize,
		newToken,
		rowRuns,
		maxRadius,
		snapPoint,
		squaresToFeet,
		topFogAt,
		wallAt,
		type Drawing,
		type Pen,
		type State,
		type Token,
		type TokenRequest
	} from './state';
	import { conditionBadge, inBox } from './selection';
	import { resizeLabelPosition } from './resizeLabel';
	import { toast } from './toast.svelte';
	let {
		pen,
		room,
		role,
		send,
		tool,
		measureMode = 'none',
		measureKeep = false,
		me = '',
		canMeasure = false,
		canMove = true,
		canPointer = true,
		canPing = true,
		showPointers = true,
		focusPlayers = false,
		panTool,
		mapViewControls,
		selection,
		select,
		openMenu,
		onbounds,
		selectFogMode,
		selectedFogId,
		hoveredFogId,
		hoveredCombatTokenId,
		selectFog,
		selectedWallId,
		selectWall,
		account = '',
		selectedDrawingId = null,
		selectDrawing = () => {},
		radiusEdit = null,
		radiusDone = () => {}
	}: {
		pen: Pen;
		room: State;
		role: 'dm' | 'player';
		send: (type: string, payload: unknown) => void;
		tool: { mode: 'move' | 'reveal' | 'hide' | 'wall'; shape: 'rect' | 'poly' };
		measureMode?: 'none' | 'line' | 'range';
		/** The measurement stays on the map after the drag ends. */
		measureKeep?: boolean;
		/** The user's display name. Measurements by others show their owner's name. */
		me?: string;
		canMeasure?: boolean;
		canMove?: boolean;
		canPointer?: boolean;
		/** The user may ping the map. */
		canPing?: boolean;
		/** Draws the live pointers. A local setting. */
		showPointers?: boolean;
		/** A DM ping pans every player view to the point. */
		focusPlayers?: boolean;
		panTool: boolean;
		mapViewControls?: HTMLElement;
		/** Selected token ids. */
		selection: string[];
		select: (ids: string[]) => void;
		/** Opens the item menu at a client point. */
		openMenu: (x: number, y: number) => void;
		/** Client rect around the selected tokens, or null when none shows. */
		onbounds: (rect: { left: number; top: number; right: number; bottom: number } | null) => void;
		selectFogMode: boolean;
		selectedFogId: string | null;
		hoveredFogId: string | null;
		hoveredCombatTokenId: string | null;
		selectFog: (id: string | null) => void;
		selectedWallId: string | null;
		selectWall: (id: string | null) => void;
		/** The user's account. A player changes only drawings with this owner. */
		account?: string;
		selectedDrawingId?: string | null;
		selectDrawing?: (id: string | null) => void;
		/** The token whose light or vision radius the DM drags on the canvas. */
		radiusEdit?: { id: string; kind: 'light' | 'vision' } | null;
		/** The radius edit ended: sent, cancelled, or the token left the selection. */
		radiusDone?: () => void;
	} = $props();
	let host: HTMLDivElement;
	let PIXI: typeof Pixi;
	let app: Pixi.Application;
	let world: Pixi.Container;
	let mapLayer: Pixi.Container;
	let previewLayer: Pixi.Container;
	let fog: Pixi.Graphics;
	let fogPreview: Pixi.Graphics;
	let fogHighlight: Pixi.Graphics;
	let exploredShade: Pixi.Graphics;
	let wallGraphics: Pixi.Graphics;
	let measurementsLayer: Pixi.Container;
	let pointersLayer: Pixi.Container;
	let pingGraphics: Pixi.Graphics;
	let labels: Pixi.Container;
	let tokens: Pixi.Container;
	let assetLayer: Pixi.Container;
	// Spell effects draw translucent, above props and under tokens.
	let effectLayer: Pixi.Container;
	const effectAlpha: Record<string, number> = { '/effects/darkness.svg': 0.85 };
	// Pixi object caches, not reactive state.
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const assetViews = new Map<string, Pixi.Sprite>();
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const views = new Map<string, Pixi.Container>();
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const tags = new Map<string, Pixi.Container>();
	// A token drag moves only the views of the selected tokens. The room changes when the server
	// answers the move. `settle` holds each dropped view in place until then.
	type TokenDrag = {
		id: string;
		sx: number;
		sy: number;
		ox: number;
		oy: number;
		items: { id: string; x: number; y: number }[];
	};
	let dragging: TokenDrag | null = null;
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const settle = new Map<string, { x: number; y: number; cx: number; cy: number }>();
	// A box drag on the empty map selects the tokens inside it.
	let box: { a: { x: number; y: number }; b: { x: number; y: number }; add: boolean } | null = null;
	let boxGraphics: Pixi.Graphics;
	// A touch held still on a token for 500 ms opens the item menu.
	let press: { x: number; y: number; timer: ReturnType<typeof setTimeout> } | null = null;
	let boundsKey = '';
	let draggingAsset: { id: string; dx: number; dy: number; x: number; y: number } | null = null;
	// The DM selects one prop or effect on the canvas to resize it.
	let selectedAssetId: string | null = null;
	// A corner handle resizes the selected token or prop in whole squares.
	type SizeTarget = {
		kind: 'token' | 'asset';
		id: string;
		left: number;
		top: number;
		size: number;
		from: number;
	};
	let resizing: SizeTarget | null = null;
	let handle: Pixi.Graphics;
	let handleLabel: Pixi.Text;
	let handleKey = '';
	// The radius handle: a ring and a round handle on one token. Squares snap to whole numbers.
	let radius: { id: string; kind: 'light' | 'vision'; squares: number; dragging: boolean } | null = null;
	// A wall chain: each click adds a segment from the last point.
	let wallStart: [number, number] | null = null;
	let wallNew = false;
	let snapDot: Pixi.Graphics;
	let activeTokenId = $derived(
		room.combat.masked ? undefined : room.combat.entries.find((e) => e.id === room.combat.active)?.tokenId
	);
	// Uploaded asset URLs have no file extension, so Pixi cannot pick a loader from the URL.
	const textureSource = (url: string) =>
		url.startsWith('/api/assets/') ? { src: url, parser: 'texture' } : url;
	let pan = $state(false);
	let last = { x: 0, y: 0 };
	let zoom = 1;
	let spaceDown = $state(false);
	let dropHighlight: Pixi.Graphics;
	let labelZoom = 0;
	// Canvas colors come from the app.css tokens.
	let tagInk = '',
		tagMuted = '',
		tagSurface = '',
		highlight = '',
		activeColor = '',
		revealColor = '',
		lightColor = '',
		visionColor = '',
		hideColor = '',
		tokenFill = '',
		font = '';
	let tokenDrag: EventListener;
	let tokenDrop: EventListener;
	let tokenAdd: EventListener;
	let assetDrop: EventListener;
	let assetAdd: EventListener;
	let ready = $state(false);
	let renderedMap = $state('');
	let fogStart: number[] | null = null;
	let ink: Pixi.Container;
	let inkMarks: Pixi.Graphics;
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const inkViews = new Map<string, Pixi.Graphics | Pixi.Text>();
	let stroke: number[][] | null = null;
	// A line, rect, or circle drag from `a` to `b`.
	let shape: { a: number[]; b: number[] } | null = null;
	// Ids the eraser removed during this drag, so each is sent once.
	let erased: Set<string> | null = null;
	let eraserHover: string | null = null;
	// A drawing drag in the Move tool. The view shifts by (dx, dy) until the server answers.
	let inkDrag: { id: string; sx: number; sy: number; dx: number; dy: number } | null = null;
	// The open text box: a map point, and its screen point and size when it opened.
	let note = $state<{ x: number; y: number; left: number; top: number; size: number } | null>(null);
	let noteText = $state('');
	const kindNames = {
		stroke: 'Brush stroke',
		line: 'Line',
		rect: 'Rectangle',
		circle: 'Circle',
		text: 'Note'
	};
	// The drawings this user may erase, move, and delete. The server checks the same rule.
	const canEdit = (d: Drawing) =>
		role === 'dm' || (room.perms.drawing !== false && !!d.owner && d.owner === account);
	// The measurement in progress: its fixed points (start and waypoints) and the pointer.
	// A drag measures from A to B. On desktop a click without a drag, or Shift on release, keeps the
	// line going: each click adds a waypoint and a double-click ends it.
	let measurePoints: number[][] | null = null;
	let measureCursor: number[] = [];
	let measureKind: 'line' | 'range' = 'line';
	let measureChain = false;
	let measureDown = { x: 0, y: 0 };
	let measureUp = { x: 0, y: 0, t: -Infinity };
	// The server holds a measurement of this user.
	let measureLive = false;
	let measureLastSent = 0;
	let ownerInk: string[] = [];
	let pointerLastSent = 0;
	let pointerActive = false;
	// Each pointer eases to its last sample and leaves a trail. `at` is the time of the last update.
	// The own pointer has the id 'me'.
	type Trail = {
		tx: number;
		ty: number;
		x: number;
		y: number;
		at: number;
		points: number[][];
		g: Pixi.Graphics;
		label: Pixi.Text;
	};
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const trails = new Map<string, Trail>();
	let pings: { x: number; y: number; color: string; at: number }[] = [];
	let pingSeen = 0;
	let pingNote = $derived(room.ping ? `${room.ping.name} pinged the map` : '');
	// A 500 ms hold on the empty map pings.
	let hold: { x: number; y: number; timer: ReturnType<typeof setTimeout> } | null = null;
	let onVisibility: EventListener;
	let onPointerLeave: EventListener;
	let polygonPoints: number[][] = [];
	let zoomEvent: EventListener;
	let fitEvent: EventListener;
	let keydown: EventListener;
	let keyup: EventListener;
	let previewEvent: EventListener;
	let clearPreviewEvent: EventListener;
	let centerEvent: EventListener;
	let wallDone: EventListener;
	let measureClear: EventListener;
	const cancelMeasure = () => {
		if (measurePoints) clearMeasure();
	};
	let touchMove: EventListener;
	let touchEnd: EventListener;
	let gesture: { distance: number; zoom: number; x: number; y: number } | null = null;
	let currentPreviewKey = '';
	let previewView: { x: number; y: number; zoom: number } | null = null;
	function dashedLine(graphics: Pixi.Graphics, points: number[][], dash = 12, gap = 8) {
		for (let i = 1; i < points.length; i++) {
			const [x1, y1] = points[i - 1],
				[x2, y2] = points[i],
				length = Math.hypot(x2 - x1, y2 - y1);
			if (!length) continue;
			for (let d = 0; d < length; d += dash + gap) {
				const end = Math.min(d + dash, length);
				graphics
					.moveTo(x1 + ((x2 - x1) * d) / length, y1 + ((y2 - y1) * d) / length)
					.lineTo(x1 + ((x2 - x1) * end) / length, y1 + ((y2 - y1) * end) / length);
			}
		}
		graphics.stroke({
			color: tool.mode === 'reveal' ? revealColor : tool.mode === 'wall' ? tagInk : hideColor,
			width: 3,
			alpha: 0.95
		});
	}
	// A dashed ring around the origin of `graphics`.
	function dashedRing(graphics: Pixi.Graphics, r: number, color: string) {
		const count = Math.max(12, Math.round((2 * Math.PI * r) / 24)),
			step = (2 * Math.PI) / count;
		for (let i = 0; i < count; i++) {
			const from = i * step;
			graphics.moveTo(r * Math.cos(from), r * Math.sin(from)).arc(0, 0, r, from, from + step * 0.6);
		}
		graphics.stroke({ color, width: 2, alpha: 0.9 });
	}
	function drawFog() {
		if (!fog || !room.map) return;
		fog.clear().rect(0, 0, room.map.width, room.map.height).fill(tagSurface);
		const fogShapes =
			role === 'player'
				? [
						...room.fog.filter((shape) => shape.mode === 'reveal'),
						...room.fog.filter((shape) => shape.mode === 'hide')
					]
				: room.fog;
		for (const shape of fogShapes) {
			const [a, b] = shape.points;
			if (shape.shape === 'rect' && a && b) {
				const x = Math.min(a[0], b[0]),
					y = Math.min(a[1], b[1]);
				if (shape.mode === 'reveal') fog.rect(x, y, Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1])).cut();
				else fog.rect(x, y, Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1])).fill(tagSurface);
			} else if (shape.points.length > 2) {
				fog.poly(shape.points.flat()).closePath();
				if (shape.mode === 'reveal') fog.cut();
				else fog.fill(tagSurface);
			}
		}
		if (role === 'player')
			for (const run of rowRuns(room.visibility)) fog.rect(run.x * 20, run.y * 20, run.w * 20, 20).cut();
		fog.alpha = role === 'dm' ? 0.5 : 1;
		exploredShade.clear();
		if (role === 'player') {
			const visible = new Set(room.visibility.map((cell) => `${cell.x}:${cell.y}`));
			const shaded = room.exploration.filter((cell) => !visible.has(`${cell.x}:${cell.y}`));
			for (const run of rowRuns(shaded))
				exploredShade.rect(run.x * 20, run.y * 20, run.w * 20, 20).fill({ color: tagSurface, alpha: 0.55 });
		}
		wallGraphics.clear();
		for (const wall of room.walls) wallGraphics.moveTo(wall.x1, wall.y1).lineTo(wall.x2, wall.y2);
		wallGraphics.stroke({ color: tagInk, width: 5, alpha: 0.95 });
		const wall = room.walls.find((w) => w.id === selectedWallId);
		if (wall)
			wallGraphics.moveTo(wall.x1, wall.y1).lineTo(wall.x2, wall.y2).stroke({ color: highlight, width: 7 });
		fogHighlight.clear();
		for (const id of [selectedFogId, hoveredFogId]) {
			const shape = room.fog.find((item) => item.id === id);
			if (!shape) continue;
			if (shape.shape === 'rect' && shape.points.length > 1) {
				const [[x1, y1], [x2, y2]] = shape.points;
				fogHighlight
					.rect(Math.min(x1, x2), Math.min(y1, y2), Math.abs(x2 - x1), Math.abs(y2 - y1))
					.stroke({ color: id === selectedFogId ? highlight : revealColor, width: 4 });
			} else if (shape.points.length > 2)
				fogHighlight
					.poly(shape.points.flat())
					.closePath()
					.stroke({ color: id === selectedFogId ? highlight : revealColor, width: 4 });
		}
	}
	// Paints a stroke or a shape. The live preview uses the same paint.
	function paint(g: Pixi.Graphics, d: Pick<Drawing, 'kind' | 'color' | 'width' | 'points'>) {
		const pts = d.points ?? [],
			[a, b] = pts;
		if (d.kind === 'stroke') g.poly(pts.flat(), false);
		else if (d.kind === 'line') g.moveTo(a[0], a[1]).lineTo(b[0], b[1]);
		else if (d.kind === 'rect')
			g.rect(Math.min(a[0], b[0]), Math.min(a[1], b[1]), Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1]));
		else if (d.kind === 'circle') g.circle(a[0], a[1], Math.hypot(b[0] - a[0], b[1] - a[1]));
		return g.stroke({
			color: Number.parseInt(d.color.slice(1), 16),
			width: d.width ?? 4,
			cap: 'round',
			join: 'round'
		});
	}
	function drawInk() {
		if (!ink) return;
		ink.removeChildren().forEach((child) => child.destroy());
		inkViews.clear();
		for (const d of room.drawings) {
			let view: Pixi.Graphics | Pixi.Text;
			if (d.kind === 'text') {
				view = new PIXI.Text({
					text: d.text ?? '',
					style: {
						fill: Number.parseInt(d.color.slice(1), 16),
						fontSize: noteSize,
						fontWeight: 'bold',
						stroke: { color: 0x000000, width: 4 }
					}
				});
				// The pivot holds the note's place, so a drag offset sets the position of every kind alike.
				view.pivot.set(-(d.x ?? 0), -(d.y ?? 0));
			} else if (d.points?.length) view = paint(new PIXI.Graphics(), d);
			else continue;
			ink.addChild(view);
			inkViews.set(d.id, view);
		}
		drawInkMarks();
	}
	// A box around the selected drawing and around the drawing under the eraser.
	function drawInkMarks() {
		if (!inkMarks) return;
		inkMarks.clear();
		for (const id of [selectedDrawingId, eraserHover]) {
			const d = room.drawings.find((item) => item.id === id);
			if (!d) continue;
			const b = drawingBox(d),
				pad = (d.width ?? 0) / 2 + 6 / zoom,
				[ox, oy] = inkDrag?.id === id ? offsetFor(id, inkDrag.dx, inkDrag.dy) : [0, 0];
			inkMarks
				.roundRect(
					b.left - pad + ox,
					b.top - pad + oy,
					b.right - b.left + 2 * pad,
					b.bottom - b.top + 2 * pad,
					4 / zoom
				)
				.stroke({ color: id === selectedDrawingId ? highlight : hideColor, width: 2 / zoom });
		}
	}
	function saveNote() {
		const n = note,
			text = noteText.trim();
		note = null;
		noteText = '';
		if (n && text) send('drawing.add', { id: newId(), kind: 'text', color: pen.color, x: n.x, y: n.y, text });
	}
	// A drag offset clamped so every point of the drawing stays on the map, as the server requires.
	function offsetFor(id: string, dx: number, dy: number): [number, number] {
		const d = room.drawings.find((item) => item.id === id),
			m = room.map;
		if (!d || !m) return [dx, dy];
		const pts = d.points ?? [[d.x ?? 0, d.y ?? 0]],
			xs = pts.map((q) => q[0]),
			ys = pts.map((q) => q[1]),
			clamp = (v: number, lo: number, hi: number) => Math.max(Math.min(lo, 0), Math.min(Math.max(hi, 0), v));
		return [
			clamp(dx, -Math.min(...xs), m.width - Math.max(...xs)),
			clamp(dy, -Math.min(...ys), m.height - Math.max(...ys))
		];
	}
	// Sends a remove for the top drawing this user may erase under a map point.
	function eraseAt(p: { x: number; y: number }) {
		const id = drawingAt(room.drawings, p.x, p.y, 8 / zoom, canEdit);
		if (!id || !erased || erased.has(id)) return;
		erased.add(id);
		send('drawing.remove', { id });
	}
	// A line or circle in its owner's color, with a dark edge so it reads on any map, and a pill
	// label at the end point: "30 ft · 6 sq", then the owner name when someone else measures.
	function drawRuler(
		kind: 'line' | 'range',
		points: number[][],
		radius: number,
		feet: number,
		owner: string,
		gap = 12
	) {
		const z = world.scale.x || 1,
			color = inkFor(owner),
			width = 3 / z,
			edge = { color: tagSurface, width: width + 3 / z, alpha: 0.8, cap: 'round', join: 'round' } as const,
			line = { color, width, cap: 'round', join: 'round' } as const,
			g = new PIXI.Graphics(),
			a = points[0],
			b = points[points.length - 1];
		if (kind === 'line') {
			g.poly(points.flat(), false).stroke(edge).poly(points.flat(), false).stroke(line);
			for (const [x, y] of points)
				g.circle(x, y, 4 / z)
					.fill(color)
					.stroke({ color: tagSurface, width: 2 / z });
		} else {
			g.circle(a[0], a[1], radius).fill({ color, alpha: 0.12 }).stroke(edge);
			g.circle(a[0], a[1], radius).stroke(line);
			g.moveTo(a[0], a[1])
				.lineTo(b[0], b[1])
				.stroke({ ...line, width: 2 / z });
			g.circle(a[0], a[1], 4 / z)
				.fill(color)
				.stroke({ color: tagSurface, width: 2 / z });
		}
		measurementsLayer.addChild(g);
		const style = { fill: tagInk, fontSize: 14, fontWeight: '500', fontFamily: font } as const,
			pill = new PIXI.Container(),
			box = new PIXI.Graphics(),
			distance = new PIXI.Text({
				text: measureLabel(feet, room.map?.feetPerGrid || 5),
				resolution: 2,
				style
			}),
			name =
				owner !== me &&
				new PIXI.Text({ text: owner, resolution: 2, style: { ...style, fill: tagMuted, fontWeight: '400' } });
		distance.position.set(10, 4);
		pill.addChild(box, distance);
		if (name) {
			name.position.set(distance.width + 18, 4);
			pill.addChild(name);
		}
		const w = (name ? distance.width + name.width + 8 : distance.width) + 20,
			h = distance.height + 8;
		box
			.roundRect(0, 0, w, h, h / 2)
			.fill({ color: tagSurface, alpha: 0.9 })
			.stroke({ color, width: 1.5 });
		pill.scale.set(1 / z);
		// The pill sits below and right of the end point, and flips to stay on screen.
		const sx = world.x + b[0] * z,
			sy = world.y + b[1] * z,
			left = sx + gap + w > app.screen.width - 8 ? -gap - w : gap,
			top = sy + gap + h > app.screen.height - 8 ? -gap - h : gap;
		pill.position.set(b[0] + left / z, b[1] + top / z);
		measurementsLayer.addChild(pill);
	}
	function drawMeasurements() {
		if (!measurementsLayer || !PIXI) return;
		measurementsLayer.removeChildren().forEach((child) => child.destroy({ children: true }));
		for (const m of room.measurements) drawRuler(m.kind, m.points, m.radius ?? 0, m.feet, m.owner);
		// A token drag shows the distance moved, on this client only.
		const item = dragging?.items.find((i) => i.id === dragging!.id);
		if (dragging && item && room.map && (dragging.ox || dragging.oy)) {
			const path = [
				[item.x, item.y],
				[item.x + dragging.ox, item.y + dragging.oy]
			];
			const half = ((room.map.grid || 70) * (room.tokens[item.id]?.size || 1) * (world.scale.x || 1)) / 2;
			drawRuler('line', path, 0, pathFeet(room.map, path), me, Math.max(12, half));
		}
	}
	const inkFor = (name: string) => ownerInk[Number(ownerColor(name).slice(8)) - 1] || highlight;
	const reducedMotion = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
	// Moves a pointer to a new sample. A new pointer starts there.
	function movePointer(id: string, name: string, x: number, y: number, now: number) {
		const t = trails.get(id);
		if (t) {
			if (t.tx !== x || t.ty !== y)
				Object.assign(t, { tx: x, ty: y, at: now, points: pushTrail(t.points, [x, y]) });
			return;
		}
		const label = new PIXI.Text({
			text: name,
			resolution: 2,
			style: {
				fill: inkFor(name),
				fontSize: 13,
				fontWeight: '500',
				fontFamily: font,
				stroke: { color: tagSurface, width: 4 }
			}
		});
		const g = new PIXI.Graphics();
		pointersLayer.addChild(g, label);
		trails.set(id, { tx: x, ty: y, x, y, at: now, points: [], g, label });
	}
	// Runs every frame: pointers ease, trail, and fade; pings expand.
	function drawPointers() {
		const now = performance.now(),
			z = world.scale.x || 1;
		// shortcut: a pointer that stops at one spot and moves back to it later stays faded; real moves differ.
		for (const p of room.pointers) movePointer(p.id, p.name, p.x, p.y, now);
		for (const [id, t] of trails) {
			const alpha = pointerAlpha(now - t.at);
			if (!alpha && (id === 'me' || !room.pointers.some((p) => p.id === id))) {
				t.g.destroy();
				t.label.destroy();
				trails.delete(id);
				continue;
			}
			// The dot eases toward the last sample. The trail shrinks to the dot when the pointer stops.
			t.x += (t.tx - t.x) * 0.4;
			t.y += (t.ty - t.y) * 0.4;
			if (now - t.at > 150) t.points = t.points.slice(1);
			const color = inkFor(t.label.text),
				points = [...t.points.slice(0, -1), [t.x, t.y]],
				n = points.length;
			t.g.clear();
			for (let i = 1; i < n; i++)
				t.g
					.moveTo(points[i - 1][0], points[i - 1][1])
					.lineTo(points[i][0], points[i][1])
					.stroke({ color, width: (5 * i) / n / z, alpha: i / n, cap: 'round' });
			t.g
				.circle(t.x, t.y, 5 / z)
				.fill(color)
				.stroke({ color: tagSurface, width: 2 / z });
			t.g.alpha = t.label.alpha = alpha;
			t.label.scale.set(1 / z);
			t.label.position.set(t.x + 8 / z, t.y + 6 / z);
		}
		pointersLayer.visible = showPointers;
		pingGraphics.clear();
		pings = pings.filter((p) => now - p.at < 1500);
		const reduced = reducedMotion();
		// Each ring has a dark edge, so it shows on light and dark maps.
		for (const p of pings)
			for (const ring of pingRings(now - p.at, reduced))
				pingGraphics
					.circle(p.x, p.y, ring.r / z)
					.stroke({ color: tagSurface, width: 6 / z, alpha: ring.alpha * 0.6 })
					.circle(p.x, p.y, ring.r / z)
					.stroke({ color: p.color, width: 3 / z, alpha: ring.alpha });
	}
	// The ping tools: Move, Pan, and Pointer. Draw, Text, Measure, Walls, and Fog use clicks to place points.
	const pingTool = () =>
		canPing && pen.tool === 'off' && measureMode === 'none' && tool.mode === 'move' && !selectFogMode;
	function sendPing(p: { x: number; y: number }, shift: boolean) {
		if (!room.map || p.x < 0 || p.y < 0 || p.x > room.map.width || p.y > room.map.height) return;
		send('pointer.ping', {
			x: p.x,
			y: p.y,
			...(role === 'dm' && (shift || focusPlayers) ? { focus: true } : {})
		});
	}
	function cancelHold() {
		if (hold) clearTimeout(hold.timer);
		hold = null;
	}
	// A ping from the server: rings in the sender's color and a focus pan for players.
	$effect(() => {
		const p = room.ping;
		if (!p || p.id === pingSeen) return;
		pingSeen = p.id;
		pings.push({ x: p.x, y: p.y, color: inkFor(p.name), at: performance.now() });
		if (p.focus && role === 'player') {
			window.dispatchEvent(new CustomEvent('table-center', { detail: { x: p.x, y: p.y } }));
			toast(`${p.name} moved your view`);
		}
	});
	function clearPointer() {
		if (pointerActive) send('pointer.clear', {});
		pointerActive = false;
	}
	// Leaving the Walls tool ends the chain.
	$effect(() => {
		if (tool.mode !== 'wall') wallStart = null;
		if (tool.mode === 'move') snapDot?.clear();
	});
	// Leaving the eraser drops its highlight. Leaving the Text tool closes the text box.
	$effect(() => {
		if (pen.tool !== 'eraser' && eraserHover) {
			eraserHover = null;
			drawInkMarks();
		}
		if (pen.tool !== 'text') note = null;
	});
	// Leaving the Pointer tool clears the shared pointer.
	$effect(() => {
		if (!canPointer) clearPointer();
	});
	function sendMeasure(points: number[][]) {
		send('measure.set', { kind: measureKind, points });
		measureLastSent = Date.now();
		measureLive = true;
	}
	const measurePath = () =>
		measureKind === 'range' ? [measurePoints![0], measureCursor] : [...measurePoints!, measureCursor];
	// Ends the measurement in progress. With Keep on it stays on the map until the owner clears it.
	function finishMeasure(points: number[][]) {
		measurePoints = null;
		measureChain = false;
		const length = points
			.slice(1)
			.reduce((n, p, i) => n + Math.hypot(p[0] - points[i][0], p[1] - points[i][1]), 0);
		if (measureKeep && length * zoom > 4) sendMeasure(points);
		else clearMeasure();
	}
	function clearMeasure() {
		measurePoints = null;
		measureChain = false;
		if (measureLive) send('measure.clear', {});
		measureLive = false;
	}
	// Leaving the Measure tool ends a measurement in progress. Turning Keep off clears the kept one.
	$effect(() => {
		if ((measureMode === 'none' && measurePoints) || (!measureKeep && measureLive && !measurePoints))
			clearMeasure();
	});
	// Name and condition pills live in one `labels` layer above every token, so no token covers a label.
	// Text keeps a readable screen size (12 to 16 px). A pill never grows wider than its cell (or the gap to
	// its nearest neighbour in the row), so labels of adjacent tokens cannot overlap. The name sits on the bottom edge of the cell and the condition
	// pill on the top edge, both inside the cell. The tag hides when less than 32 screen px of width is free or the cell is under 20 px. The condition pill hides under 44 px.
	function fit(text: Pixi.Text, full: string, max: number) {
		text.text = full;
		for (let n = full.length - 1; text.width > max && n > 1; n--)
			text.text = `${full.slice(0, n).trimEnd()}…`;
	}
	// Distance to the nearest token in the same row band. Pills of tokens that far apart cannot meet.
	function gap(token: Token) {
		const near = Object.values(room.tokens).filter(
			(t) => t.id !== token.id && Math.abs(t.y - token.y) < (room.map?.grid || 70) * (token.size || 1)
		);
		return Math.min(Infinity, ...near.map((t) => Math.abs(t.x - token.x)));
	}
	function drawNameTag(view: Pixi.Container, token: State['tokens'][string]) {
		const tag = tags.get(token.id);
		if (!tag) return;
		const [name, cond] = tag.children as Pixi.Container[],
			z = world.scale.x || 1,
			cell = (room.map?.grid || 70) * (token.size || 1),
			screenCell = cell * z,
			font = Math.max(12, Math.min(16, (room.map?.grid || 70) * z * 0.25)),
			ratio = font / 13,
			width = Math.min(200, Math.max(screenCell, gap(token) * z) - 4),
			max = width / ratio,
			conditions = [role === 'dm' && token.locked ? 'Locked' : '', conditionBadge(token.conditions)]
				.filter(Boolean)
				.join(' · ');
		tag.visible = view.visible && width >= 32 && screenCell >= 20;
		if (!tag.visible) return;
		const pills: [Pixi.Container, string, number][] = [
			[name, token.name, cell / 2],
			[cond, conditions, -cell / 2]
		];
		for (const [pillView, full, edge] of pills) {
			const [pill, text] = pillView.children as [Pixi.Graphics, Pixi.Text];
			// Name and condition pills need two pill heights of cell between them.
			pillView.visible = !!full && (pillView === name || screenCell >= 44);
			if (!pillView.visible) continue;
			fit(text, full, max - 8);
			const w = text.width + 8,
				h = text.height + 4;
			pill
				.clear()
				.roundRect(-w / 2, 0, w, h, h / 2)
				.fill({ color: tagSurface, alpha: 0.85 });
			text.position.set(-w / 2 + 4, 2);
			pillView.scale.set(ratio / z);
			pillView.position.set(0, edge < 0 ? edge : edge - h * (ratio / z));
		}
	}
	// The DM's prop or effect under a world point.
	const assetAt = (p: { x: number; y: number }) =>
		role === 'dm' &&
		Object.values(room.assets).find(
			(item) =>
				Math.abs(item.x - p.x) < ((room.map?.grid || 70) * item.size) / 2 &&
				Math.abs(item.y - p.y) < ((room.map?.grid || 70) * item.size) / 2
		);
	// A token, prop, or drawing under a world point. A long-press there is not a ping.
	const itemAt = (p: { x: number; y: number }) =>
		!!(tokenAt(p) || assetAt(p) || drawingAt(room.drawings, p.x, p.y, 8 / zoom, canEdit));
	// The topmost visible token under a world point.
	function tokenAt(p: { x: number; y: number }) {
		const g = room.map?.grid || 70;
		return Object.values(room.tokens).findLast(
			(t) =>
				(role === 'dm' || !t.hidden) &&
				Math.abs(t.x - p.x) < (g * (t.size || 1)) / 2 &&
				Math.abs(t.y - p.y) < (g * (t.size || 1)) / 2
		);
	}
	// A press on a token. Shift toggles it in the selection. Otherwise the press selects it,
	// keeps a selection that holds it, and starts a drag of the unlocked selected tokens.
	function grab(token: Token, e: Pixi.FederatedPointerEvent) {
		if (e.shiftKey) {
			select(
				selection.includes(token.id) ? selection.filter((id) => id !== token.id) : [...selection, token.id]
			);
			return;
		}
		const ids = selection.includes(token.id) ? selection : [token.id];
		if (ids !== selection) select(ids);
		const p = world.toLocal(e.global),
			items = ids.flatMap((id) => {
				const t = room.tokens[id];
				return t && canMove && !t.locked ? [{ id, x: t.x, y: t.y }] : [];
			});
		dragging = { id: token.id, sx: p.x, sy: p.y, ox: 0, oy: 0, items };
		if (e.pointerType === 'touch') {
			const { clientX: x, clientY: y } = e;
			press = {
				x,
				y,
				timer: setTimeout(() => {
					press = null;
					if (dragging) for (const item of dragging.items) views.get(item.id)?.position.set(item.x, item.y);
					dragging = null;
					openMenu(x, y);
				}, 500)
			};
		}
	}
	function cancelPress() {
		if (press) clearTimeout(press.timer);
		press = null;
	}
	// Fog and wall points snap to the grid when snap is on. Alt places the raw point.
	const snapAt = (p: { x: number; y: number }, e: { altKey: boolean }): [number, number] =>
		room.map && room.map.snap !== false && !e.altKey ? snapPoint(room.map, p.x, p.y) : [p.x, p.y];
	function grabAsset(id: string, p: { x: number; y: number }) {
		const a = room.assets[id];
		if (!a) return;
		selectedAssetId = id;
		select([]);
		draggingAsset = { id, dx: p.x - a.x, dy: p.y - a.y, x: a.x, y: a.y };
	}
	// The token or prop the handle resizes: one unlocked selected token, or the selected prop.
	function sizeTarget(): SizeTarget | null {
		if (resizing) return resizing;
		if (role !== 'dm' || tool.mode !== 'move' || dragging || draggingAsset || selectFogMode) return null;
		const g = room.map?.grid || 70,
			a = selectedAssetId ? room.assets[selectedAssetId] : undefined,
			t = selection.length === 1 ? room.tokens[selection[0]] : undefined,
			// A prop needs no loaded sprite. A token uses its view, which animates.
			view = a ?? (t && !t.locked ? views.get(t.id) : undefined),
			size = a ? a.size : (t?.size ?? 1);
		if (!view || ('visible' in view && !view.visible)) return null;
		return {
			kind: a ? 'asset' : 'token',
			id: (a ?? t)!.id,
			left: view.x - (size * g) / 2,
			top: view.y - (size * g) / 2,
			size,
			from: size
		};
	}
	// Keeps `radius` in step with the radiusEdit prop. The edit ends when its token leaves the selection.
	function syncRadius() {
		const edit = radiusEdit,
			token = edit ? room.tokens[edit.id] : undefined;
		if (!edit || !token || !selection.includes(edit.id)) {
			radius = null;
			if (edit) radiusDone();
			return;
		}
		if (radius?.id === edit.id && radius.kind === edit.kind) return;
		const now = (edit.kind === 'light' ? token.lightRadius : token.visionRadius) ?? 0;
		radius = {
			...edit,
			squares: now > 0 ? Math.min(maxRadius, Math.max(1, Math.round(now))) : edit.kind === 'light' ? 4 : 12,
			dragging: false
		};
	}
	function drawRadius(r: NonNullable<typeof radius>) {
		const g = room.map?.grid || 70,
			view = views.get(r.id),
			key = JSON.stringify(['radius', r.id, r.kind, r.squares, zoom, g, view?.x, view?.y]);
		if (key === handleKey) return;
		handleKey = key;
		handle.clear();
		handle.hitArea = null;
		handle.cursor = 'ew-resize';
		handleLabel.visible = !!view;
		if (!view) return;
		const color = r.kind === 'light' ? lightColor : visionColor,
			reach = r.squares * g,
			grip = 7 / zoom;
		handle.circle(view.x, view.y, reach).stroke({ color, width: 2 / zoom });
		handle
			.circle(view.x + reach, view.y, grip)
			.fill(color)
			.stroke({ color: tagSurface, width: 2 / zoom });
		// A 44 px touch area around the handle.
		handle.hitArea = new PIXI.Circle(view.x + reach, view.y, 22 / zoom);
		handleLabel.text = `${squaresToFeet(room.map ?? { feetPerGrid: 5 }, r.squares)} ft`;
		handleLabel.scale.set(1 / zoom);
		handleLabel.position.set(view.x + reach + 2 * grip, view.y + 2 * grip);
	}
	function drawHandle() {
		syncRadius();
		if (radius) return drawRadius(radius);
		handle.cursor = 'nwse-resize';
		const g = room.map?.grid || 70,
			t = sizeTarget(),
			key = JSON.stringify([t, zoom, g, !!resizing]);
		if (key === handleKey) return;
		handleKey = key;
		handle.clear();
		handle.hitArea = null;
		handleLabel.visible = !!resizing;
		if (!t) return;
		const side = t.size * g,
			cx = t.left + side,
			cy = t.top + side,
			r = 7 / zoom;
		if (t.kind === 'asset' || resizing)
			handle.rect(t.left, t.top, side, side).stroke({ color: highlight, width: 2 / zoom });
		handle
			.roundRect(cx - r, cy - r, 2 * r, 2 * r, r / 2)
			.fill(highlight)
			.stroke({ color: tagSurface, width: 2 / zoom });
		// A 44 px touch area around the handle.
		handle.hitArea = new PIXI.Circle(cx, cy, 22 / zoom);
		handleLabel.text =
			t.kind === 'asset' && room.assets[t.id]?.kind === 'effect'
				? radiusLabel(t.size, room.map?.feetPerGrid || 5)
				: `${t.size}×${t.size}`;
		handleLabel.scale.set(1 / zoom);
	}
	function placeResizeLabel(t: SizeTarget) {
		const side = t.size * (room.map?.grid || 70),
			handlePoint = world.toGlobal({ x: t.left + side, y: t.top + side }),
			hostRect = host.getBoundingClientRect(),
			controlsRect = mapViewControls?.getBoundingClientRect(),
			bottomLimit =
				controlsRect && controlsRect.width > 0 && controlsRect.height > 0
					? Math.max(0, Math.min(app.screen.height, controlsRect.top - hostRect.top))
					: app.screen.height,
			position = resizeLabelPosition(
				handlePoint,
				{ width: handleLabel.width * zoom, height: handleLabel.height * zoom },
				app.screen,
				bottomLimit
			);
		handleLabel.position.copyFrom(world.toLocal(position));
	}
	function redrawTokens() {
		if (!ready) return;
		for (const [id, view] of views)
			if (!room.tokens[id]) {
				tokens.removeChild(view);
				view.destroy({ children: true });
				views.delete(id);
				tags.get(id)?.destroy({ children: true });
				tags.delete(id);
			}
		for (const token of Object.values(room.tokens)) {
			let view = views.get(token.id);
			if (!view) {
				view = new PIXI.Container();
				const activeRing = new PIXI.Graphics();
				activeRing.label = 'active-ring';
				activeRing.visible = false;
				const hoverRing = new PIXI.Graphics();
				hoverRing.label = 'combat-hover-ring';
				hoverRing.visible = false;
				const selectRing = new PIXI.Graphics();
				selectRing.label = 'select-ring';
				const disk = new PIXI.Graphics();
				disk.label = 'token-disk';
				const label = new PIXI.Text({
					text: token.name.slice(0, 2).toUpperCase(),
					style: { fill: 0xffffff, fontSize: (room.map?.grid ?? 70) * 0.25, fontWeight: 'bold' }
				});
				label.anchor.set(0.5);
				const auraRing = new PIXI.Graphics();
				auraRing.label = 'aura-rings';
				const tag = new PIXI.Container();
				for (const fill of [tagInk, highlight]) {
					const pill = new PIXI.Container();
					pill.addChild(
						new PIXI.Graphics(),
						new PIXI.Text({
							text: '',
							resolution: 2,
							style: { fill, fontSize: 13, fontWeight: fill === tagInk ? '500' : '600', fontFamily: font }
						})
					);
					tag.addChild(pill);
				}
				tags.set(token.id, tag);
				labels.addChild(tag);
				view.addChild(auraRing, activeRing, hoverRing, selectRing, disk, label);
				if (token.image)
					void PIXI.Assets.load(textureSource(token.image))
						.then((texture: Pixi.Texture) => {
							if (!view || view.destroyed) return;
							const sprite = new PIXI.Sprite(texture);
							sprite.anchor.set(0.5);
							sprite.label = 'token-image';
							view.addChildAt(sprite, view.getChildIndex(disk));
							disk.visible = false;
							label.visible = false;
							redrawTokens();
						})
						.catch(() => {});
				view.eventMode = 'static';
				view.cursor = role === 'dm' ? 'grab' : 'grab';
				view.on('pointerdown', (e) => {
					if (e.button !== 0 || !canMove || tool.mode !== 'move' || panTool || spaceDown) return;
					e.stopPropagation();
					const t = room.tokens[token.id];
					selectedAssetId = null;
					if (t) grab(t, e);
				});
				views.set(token.id, view);
				tokens.addChild(view);
			}
			const held = settle.get(token.id);
			if (held && (token.x !== held.x || token.y !== held.y)) settle.delete(token.id);
			const item = dragging?.items.find((i) => i.id === token.id),
				hold = item ? { cx: item.x + dragging!.ox, cy: item.y + dragging!.oy } : settle.get(token.id);
			view.position.set(hold?.cx ?? token.x, hold?.cy ?? token.y);
			view.alpha = role === 'dm' && token.hidden ? 0.4 : 1;
			view.eventMode = canMove && tool.mode === 'move' && !selectFogMode ? 'static' : 'none';
			const extent = (room.map?.grid || 70) * (token.size || 1),
				half = extent / 2;
			const disk = view.children.find((child) => child.label === 'token-disk') as Pixi.Graphics | undefined;
			disk
				?.clear()
				.rect(-half * 0.9, -half * 0.9, extent * 0.9, extent * 0.9)
				.fill({ color: tokenFill })
				.stroke({ color: tagInk, width: 3 });
			const image = view.children.find((child) => child.label === 'token-image') as Pixi.Sprite | undefined;
			if (image) image.width = image.height = extent * 0.9;
			const active = view.children.find((child) => child.label === 'active-ring') as
				Pixi.Graphics | undefined;
			// The turn ring sits outside the token, so it reads apart from the selection ring inside.
			active
				?.clear()
				.roundRect(-half * 1.16, -half * 1.16, extent * 1.16, extent * 1.16, extent * 0.16)
				.stroke({ color: activeColor, width: 4 });
			const ring = view.children.find((child) => child.label === 'select-ring') as Pixi.Graphics | undefined;
			if (ring) {
				ring.clear();
				if (selection.includes(token.id))
					ring
						.roundRect(-half * 0.97, -half * 0.97, extent * 0.97, extent * 0.97, extent * 0.12)
						.fill({ color: highlight, alpha: 0.14 })
						.stroke({ color: highlight, width: 3 });
			}
			const hover = view.children.find((child) => child.label === 'combat-hover-ring') as
				Pixi.Graphics | undefined;
			hover
				?.clear()
				.rect(-half * 1.08, -half * 1.08, extent * 1.08, extent * 1.08)
				.stroke({ color: revealColor, width: 4 });
			view.visible = role === 'dm' || !token.hidden;
			const label = view.children.find((child) => child instanceof PIXI.Text) as Pixi.Text | undefined;
			if (label) label.text = token.name.slice(0, 2).toUpperCase();
			drawNameTag(view, token);
			const activeRing = view.children.find((child) => child.label === 'active-ring');
			if (activeRing) activeRing.visible = activeTokenId === token.id;
			const hoverRing = view.children.find((child) => child.label === 'combat-hover-ring');
			if (hoverRing) hoverRing.visible = hoveredCombatTokenId === token.id;
			const rings = view.children.find((child) => child.label === 'aura-rings') as Pixi.Graphics | undefined;
			if (rings) {
				rings.clear();
				const grid = room.map?.grid ?? 70,
					lightRadius = token.lightRadius ?? 0;
				// Light spreads from the token centre. Auras measure from its edge (the 5e rule).
				if (lightRadius > 0) {
					rings.circle(0, 0, lightRadius * grid).fill({ color: lightColor, alpha: 0.1 });
					rings.circle(0, 0, lightRadius * grid).stroke({ color: lightColor, width: 2, alpha: 0.55 });
				}
				for (const aura of token.auras ?? []) {
					const color = Number.parseInt(aura.color.replace('#', ''), 16);
					rings
						.circle(0, 0, (aura.radius + (token.size || 1) / 2) * grid)
						.stroke({ color: Number.isNaN(color) ? highlight : color, width: 3, alpha: 0.8 });
				}
				// Vision shows to the DM and the owner, on a selected token.
				const vision = token.visionRadius ?? 0;
				if (vision > 0 && selection.includes(token.id) && (role === 'dm' || token.ownerAccountId === account))
					dashedRing(rings, vision * grid, visionColor);
			}
		}
	}

	function redrawAssets() {
		if (!ready) return;
		const g = room.map?.grid ?? 70;
		for (const [id, view] of assetViews)
			if (!room.assets[id]) {
				view.removeFromParent();
				view.destroy();
				assetViews.delete(id);
			}
		for (const asset of Object.values(room.assets)) {
			const view = assetViews.get(asset.id);
			if (view) {
				view.position.set(asset.x, asset.y);
				view.width = view.height = g * asset.size;
				continue;
			}
			void PIXI.Assets.load(textureSource(asset.image))
				.then((texture: Pixi.Texture) => {
					if (!room.assets[asset.id] || assetViews.has(asset.id)) return;
					const sprite = new PIXI.Sprite(texture);
					sprite.anchor.set(0.5);
					const effect = asset.kind === 'effect';
					if (effect) sprite.alpha = effectAlpha[asset.image] ?? 0.6;
					// A player click on an effect goes to the token or map under it.
					sprite.eventMode = effect && role !== 'dm' ? 'none' : 'static';
					sprite.cursor = role === 'dm' ? 'grab' : 'default';
					sprite.on('pointerdown', (e) => {
						if (e.button !== 0 || role !== 'dm' || tool.mode !== 'move' || panTool || spaceDown) return;
						e.stopPropagation();
						grabAsset(asset.id, world.toLocal(e.global));
					});
					(effect ? effectLayer : assetLayer).addChild(sprite);
					assetViews.set(asset.id, sprite);
					redrawAssets();
				})
				.catch(() => {});
		}
	}
	async function loadMap(map: NonNullable<State['map']>) {
		const key = `${map.url}:${map.width}:${map.height}:${map.grid}:${map.gridOffsetX}:${map.gridOffsetY}:${map.gridVisible}`;
		try {
			const texture = (await PIXI.Assets.load(textureSource(map.url))) as Pixi.Texture;
			if (
				key !==
				`${room.map?.url}:${room.map?.width}:${room.map?.height}:${room.map?.grid}:${room.map?.gridOffsetX}:${room.map?.gridOffsetY}:${room.map?.gridVisible}`
			)
				return;
			mapLayer.removeChildren().forEach((child) => child.destroy());
			const image = new PIXI.Sprite(texture);
			image.width = map.width;
			image.height = map.height;
			mapLayer.addChild(image);
			const grid = new PIXI.Graphics();
			const gridSize = map.grid > 0 ? map.grid : 70;
			if (map.gridVisible !== false) {
				for (const x of lines(map.width, gridSize, map.gridOffsetX ?? 0))
					grid.moveTo(x, 0).lineTo(x, map.height);
				for (const y of lines(map.height, gridSize, map.gridOffsetY ?? 0))
					grid.moveTo(0, y).lineTo(map.width, y);
			}
			grid.stroke({ color: 0x09111a, alpha: 0.35, width: 1 });
			mapLayer.addChild(grid);
			renderedMap = key;
			const scale = Math.min(app.screen.width / map.width, app.screen.height / map.height) * 0.96;
			zoom = scale;
			world.scale.set(scale);
			world.position.set(
				(app.screen.width - map.width * scale) / 2,
				(app.screen.height - map.height * scale) / 2
			);
		} catch {
			/* Keep the initials fallback when the map image fails. */
		}
	}
	onMount(() => {
		let dead = false;
		(async () => {
			PIXI = await import('pixi.js');
			const css = getComputedStyle(document.documentElement),
				token = (name: string) => css.getPropertyValue(name).trim();
			tagInk = token('--table-ink');
			tagSurface = token('--surface-table');
			highlight = token('--table-accent-bright');
			tagMuted = token('--table-ink-muted');
			ownerInk = Array.from({ length: ownerColors }, (_, i) => token(`--owner-${i + 1}`));
			revealColor = token('--table-success');
			lightColor = token('--table-light');
			visionColor = token('--table-vision');
			hideColor = token('--table-danger');
			tokenFill = token('--table-control');
			font = token('--font');
			activeColor = token('--table-accent');
			const instance = new PIXI.Application();
			await instance.init({
				resizeTo: host,
				background: tagSurface,
				antialias: true,
				resolution: devicePixelRatio || 1,
				autoDensity: true
			});
			if (dead) return instance.destroy(true);
			app = instance;
			// Pixi owns this canvas. Svelte does not render inside host.
			// eslint-disable-next-line svelte/no-dom-manipulating
			host.appendChild(instance.canvas);
			world = new PIXI.Container();
			instance.stage.addChild(world);
			mapLayer = new PIXI.Container();
			previewLayer = new PIXI.Container();
			assetLayer = new PIXI.Container();
			effectLayer = new PIXI.Container();
			world.addChild(mapLayer, previewLayer);
			fog = new PIXI.Graphics();
			fogPreview = new PIXI.Graphics();
			fogHighlight = new PIXI.Graphics();
			exploredShade = new PIXI.Graphics();
			wallGraphics = new PIXI.Graphics();
			tokens = new PIXI.Container();
			labels = new PIXI.Container();
			measurementsLayer = new PIXI.Container();
			pointersLayer = new PIXI.Container();
			pingGraphics = new PIXI.Graphics();
			ink = new PIXI.Container();
			inkMarks = new PIXI.Graphics();
			dropHighlight = new PIXI.Graphics();
			boxGraphics = new PIXI.Graphics();
			snapDot = new PIXI.Graphics();
			handle = new PIXI.Graphics();
			handleLabel = new PIXI.Text({
				text: '',
				resolution: 2,
				style: {
					fill: tagInk,
					fontSize: 13,
					fontWeight: '500',
					fontFamily: font,
					stroke: { color: tagSurface, width: 4 }
				}
			});
			world.addChild(
				assetLayer,
				effectLayer,
				dropHighlight,
				tokens,
				labels,
				fog,
				exploredShade,
				wallGraphics,
				fogPreview,
				fogHighlight,
				ink,
				inkMarks,
				measurementsLayer,
				pointersLayer,
				pingGraphics,
				boxGraphics,
				snapDot,
				handle,
				handleLabel
			);
			handle.eventMode = 'static';
			handle.cursor = 'nwse-resize';
			handle.on('pointerdown', (e) => {
				if (radius && e.button === 0 && !spaceDown) {
					e.stopPropagation();
					radius.dragging = true;
					return;
				}
				const t = sizeTarget();
				if (e.button !== 0 || !t || spaceDown) return;
				e.stopPropagation();
				resizing = t;
			});
			instance.stage.eventMode = 'static';
			instance.stage.hitArea = instance.screen;
			instance.stage.on('pointerdown', (e) => {
				// Middle-mouse drag and Space drag pan in every tool.
				if (e.button === 1 || spaceDown) {
					pan = true;
					last = { x: e.global.x, y: e.global.y };
					return;
				}
				// A press outside the handle ends the radius edit.
				if (radius && !radius.dragging) radiusDone();
				const p = world.toLocal(e.global);
				if (e.button === 0 && pingTool() && !itemAt(p)) {
					const shift = e.shiftKey;
					cancelHold();
					hold = {
						x: e.global.x,
						y: e.global.y,
						timer: setTimeout(() => {
							hold = null;
							box = null;
							boxGraphics.clear();
							pan = false;
							sendPing(p, shift);
						}, 500)
					};
				}
				if (measureMode !== 'none' && canMeasure) {
					// A press during a waypoint line is handled on release.
					if (e.button === 0 && !measureChain) {
						measureKind = measureMode;
						measurePoints = [[p.x, p.y]];
						measureCursor = [p.x, p.y];
						measureDown = { x: e.global.x, y: e.global.y };
					}
					return;
				}
				if (pen.tool !== 'off' && !panTool && !spaceDown) {
					// The text box opens on the tap, after the browser moves focus.
					if (e.button !== 0 || pen.tool === 'text') return;
					if (pen.tool === 'brush') stroke = [[p.x, p.y]];
					else if (pen.tool === 'eraser') {
						// eslint-disable-next-line svelte/prefer-svelte-reactivity
						erased = new Set();
						eraseAt(p);
					} else shape = { a: [p.x, p.y], b: [p.x, p.y] };
					return;
				}
				if (selectFogMode) {
					selectFog(topFogAt(room.fog, p.x, p.y));
					return;
				}
				if (tool.mode === 'move' && !panTool && !spaceDown) {
					selectDrawing(null);
					const asset = assetAt(p);
					if (asset) {
						grabAsset(asset.id, p);
						return;
					}
					selectedAssetId = null;
					const token = tokenAt(p);
					if (token) {
						if (e.button === 0) grab(token, e);
						return;
					}
					const hit = e.button === 0 && drawingAt(room.drawings, p.x, p.y, 8 / zoom, canEdit);
					if (hit) {
						select([]);
						selectDrawing(hit);
						inkDrag = { id: hit, sx: p.x, sy: p.y, dx: 0, dy: 0 };
						return;
					}
					if (e.button === 0 && !selectFogMode) {
						if (!e.shiftKey) select([]);
						box = { a: { x: p.x, y: p.y }, b: { x: p.x, y: p.y }, add: e.shiftKey };
						return;
					}
				}
				if (tool.mode === 'wall' && !panTool && e.button === 0) {
					select([]);
					if (!wallStart) {
						const hit = wallAt(room.walls, p.x, p.y, 8 / zoom);
						selectWall(hit);
						if (hit) return;
						wallStart = snapAt(p, e);
						wallNew = true;
					}
					return;
				}
				select([]);
				last = { x: e.global.x, y: e.global.y };
				pan = panTool || spaceDown;
				if (tool.mode !== 'move' && !spaceDown) {
					fogStart = snapAt(p, e);
					last = { x: e.global.x, y: e.global.y };
				}
			});
			instance.stage.on('globalpointermove', (e) => {
				if (hold && Math.hypot(e.global.x - hold.x, e.global.y - hold.y) > 8) cancelHold();
				if (canPointer && room.map) {
					const p = world.toLocal(e.global),
						now = Date.now();
					if (p.x < 0 || p.y < 0 || p.x > room.map.width || p.y > room.map.height) clearPointer();
					else if (now - pointerLastSent >= 50) {
						movePointer('me', me, p.x, p.y, performance.now());
						send('pointer.set', { x: p.x, y: p.y });
						pointerLastSent = now;
						pointerActive = true;
					}
				}
				if (stroke) {
					const p = world.toLocal(e.global),
						q = stroke[stroke.length - 1];
					if (stroke.length < 500 && Math.hypot(p.x - q[0], p.y - q[1]) > 2) {
						stroke.push([p.x, p.y]);
						fogPreview.clear();
						fogPreview.poly(stroke.flat(), false).stroke({
							color: Number.parseInt(pen.color.slice(1), 16),
							width: pen.width,
							cap: 'round',
							join: 'round'
						});
					}
					return;
				}
				if (shape) {
					const p = world.toLocal(e.global);
					shape.b = [p.x, p.y];
					paint(fogPreview.clear(), {
						kind: pen.tool as Drawing['kind'],
						color: pen.color,
						width: pen.width,
						points: [shape.a, shape.b]
					});
					return;
				}
				if (pen.tool === 'eraser' && !pan) {
					const p = world.toLocal(e.global);
					if (erased) eraseAt(p);
					const hover = erased ? null : drawingAt(room.drawings, p.x, p.y, 8 / zoom, canEdit);
					if (hover !== eraserHover) {
						eraserHover = hover;
						drawInkMarks();
					}
					return;
				}
				if (inkDrag) {
					const p = world.toLocal(e.global);
					inkDrag.dx = p.x - inkDrag.sx;
					inkDrag.dy = p.y - inkDrag.sy;
					inkViews.get(inkDrag.id)?.position.set(...offsetFor(inkDrag.id, inkDrag.dx, inkDrag.dy));
					drawInkMarks();
					return;
				}
				if (radius?.dragging) {
					const p = world.toLocal(e.global),
						view = views.get(radius.id);
					if (view)
						radius.squares = Math.max(
							1,
							Math.min(maxRadius, Math.round(Math.hypot(p.x - view.x, p.y - view.y) / (room.map?.grid || 70)))
						);
					return;
				}
				if (resizing) {
					const p = world.toLocal(e.global),
						g = room.map?.grid || 70,
						max = room.map ? Math.floor(Math.min(room.map.width, room.map.height) / g) : 10;
					resizing.size = Math.max(
						1,
						Math.min(max, Math.round(Math.max(p.x - resizing.left, p.y - resizing.top) / g))
					);
					return;
				}
				snapDot.clear();
				if (
					role === 'dm' &&
					tool.mode !== 'move' &&
					!selectFogMode &&
					room.map?.snap !== false &&
					!e.altKey
				) {
					const [x, y] = snapAt(world.toLocal(e.global), e);
					snapDot
						.circle(x, y, 5 / zoom)
						.fill(highlight)
						.stroke({ color: tagSurface, width: 2 / zoom });
				}
				if (wallStart && tool.mode === 'wall') {
					fogPreview.clear();
					dashedLine(fogPreview, [wallStart, snapAt(world.toLocal(e.global), e)]);
				}
				if (measurePoints) {
					const p = world.toLocal(e.global);
					measureCursor = [p.x, p.y];
					if (Date.now() - measureLastSent >= 40) sendMeasure(measurePath());
				} else if (fogStart) {
					last = { x: e.global.x, y: e.global.y };
					const [x, y] = snapAt(world.toLocal(e.global), e);
					fogPreview.clear();
					if (tool.shape === 'rect')
						dashedLine(fogPreview, [
							[fogStart[0], fogStart[1]],
							[x, fogStart[1]],
							[x, y],
							[fogStart[0], y],
							[fogStart[0], fogStart[1]]
						]);
				} else if (
					tool.mode !== 'move' &&
					tool.mode !== 'wall' &&
					tool.shape === 'poly' &&
					polygonPoints.length
				) {
					fogPreview.clear();
					dashedLine(fogPreview, [...polygonPoints, snapAt(world.toLocal(e.global), e)]);
				}
				if (draggingAsset) {
					const p = world.toLocal(e.global),
						asset = room.assets[draggingAsset.id];
					if (asset) {
						asset.x = p.x - draggingAsset.dx;
						asset.y = p.y - draggingAsset.dy;
						redrawAssets();
					}
				} else if (dragging) {
					if (press && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
					if (press) return;
					const p = world.toLocal(e.global);
					dragging.ox = p.x - dragging.sx;
					dragging.oy = p.y - dragging.sy;
					for (const item of dragging.items)
						views.get(item.id)?.position.set(item.x + dragging.ox, item.y + dragging.oy);
					drawMeasurements();
				} else if (box) {
					const p = world.toLocal(e.global);
					box.b = { x: p.x, y: p.y };
					boxGraphics
						.clear()
						.rect(
							Math.min(box.a.x, p.x),
							Math.min(box.a.y, p.y),
							Math.abs(p.x - box.a.x),
							Math.abs(p.y - box.a.y)
						)
						.fill({ color: highlight, alpha: 0.1 })
						.stroke({ color: highlight, width: 2 / zoom });
				} else if (pan) {
					world.x += e.global.x - last.x;
					world.y += e.global.y - last.y;
					last = { x: e.global.x, y: e.global.y };
				}
			});
			instance.stage.on('pointertap', (e) => {
				if (selectFogMode || e.button !== 0 || spaceDown) return;
				if (pen.tool === 'text' && !panTool) {
					const p = world.toLocal(e.global);
					note = { x: p.x, y: p.y, left: e.global.x, top: e.global.y, size: Math.max(16, noteSize * zoom) };
					return;
				}
				if ((tool.mode === 'reveal' || tool.mode === 'hide') && tool.shape === 'poly') {
					const p = world.toLocal(e.global);
					const first = polygonPoints[0];
					if (first && polygonPoints.length > 2 && Math.hypot(p.x - first[0], p.y - first[1]) < 14 / zoom) {
						send('fog.add', { id: newId(), mode: tool.mode, shape: 'poly', points: polygonPoints });
						polygonPoints = [];
						fogPreview.clear();
						return;
					}
					polygonPoints.push(snapAt(p, e));
				}
			});
			const end = (e: Pixi.FederatedPointerEvent) => {
				cancelHold();
				if (stroke) {
					if (stroke.length > 1)
						send('drawing.add', {
							id: newId(),
							kind: 'stroke',
							color: pen.color,
							width: pen.width,
							points: stroke
						});
					stroke = null;
					fogPreview.clear();
					return;
				}
				if (shape) {
					const { a, b } = shape;
					shape = null;
					fogPreview.clear();
					if (Math.hypot(b[0] - a[0], b[1] - a[1]) * zoom > 4)
						send('drawing.add', {
							id: newId(),
							kind: pen.tool,
							color: pen.color,
							width: pen.width,
							points: [a, b]
						});
					return;
				}
				if (erased) {
					erased = null;
					return;
				}
				if (inkDrag) {
					const { id, dx, dy } = inkDrag,
						[x, y] = offsetFor(id, dx, dy);
					inkDrag = null;
					if (x || y) {
						send('drawing.move', { id, dx: x, dy: y });
						// A rejected move gets no echo. Put the drawing back.
						setTimeout(drawInk, 1500);
					}
					return;
				}
				if (radius?.dragging) {
					const r = radius;
					radius = null;
					send('token.update', {
						id: r.id,
						[r.kind === 'light' ? 'lightRadius' : 'visionRadius']: r.squares
					});
					radiusDone();
					return;
				}
				const free = role === 'dm' && e.altKey ? { free: true } : {};
				if (resizing) {
					const t = resizing,
						half = ((room.map?.grid || 70) * t.size) / 2;
					resizing = null;
					if (t.size !== t.from)
						send(t.kind === 'token' ? 'token.update' : 'asset.update', {
							id: t.id,
							size: t.size,
							x: t.left + half,
							y: t.top + half
						});
				} else if (measurePoints) {
					const p = world.toLocal(e.global),
						q = [p.x, p.y],
						gap = 6 / zoom,
						dragged = Math.hypot(e.global.x - measureDown.x, e.global.y - measureDown.y) > 4,
						double =
							e.timeStamp - measureUp.t < 400 &&
							Math.hypot(e.global.x - measureUp.x, e.global.y - measureUp.y) < 6;
					measureCursor = q;
					if (measureChain && (double || measurePoints.length >= maxMeasurePoints - 1))
						finishMeasure(double ? measurePoints : [...measurePoints, q]);
					else if (
						measureChain ||
						(measureKind === 'line' && e.pointerType !== 'touch' && (!dragged || e.shiftKey))
					) {
						measureChain = true;
						measurePoints = addWaypoint(measurePoints, q, gap);
						measureUp = { x: e.global.x, y: e.global.y, t: e.timeStamp };
						if (measurePoints.length > 1) sendMeasure(measurePoints);
					} else finishMeasure(measurePath());
				} else if (draggingAsset) {
					const asset = room.assets[draggingAsset.id];
					if (asset) {
						const { x, y } = asset;
						asset.x = draggingAsset.x;
						asset.y = draggingAsset.y;
						if (x !== asset.x || y !== asset.y) send('asset.update', { id: asset.id, x, y, ...free });
						redrawAssets();
					}
					draggingAsset = null;
				} else if (dragging) {
					const drop = dragging;
					dragging = null;
					drawMeasurements();
					cancelPress();
					const moves = drop.items
						.filter((item) => room.tokens[item.id])
						.map((item) => ({ id: item.id, x: item.x + drop.ox, y: item.y + drop.oy }));
					if ((drop.ox || drop.oy) && moves.length) {
						if (moves.length === 1) send('token.move', { ...moves[0], ...free });
						else send('tokens.move', { moves, ...free });
						const held = drop.items.map((item) => {
							const s = { x: item.x, y: item.y, cx: item.x + drop.ox, cy: item.y + drop.oy };
							settle.set(item.id, s);
							return [item.id, s] as const;
						});
						// A rejected move, or a move back to the same cell, sends no change.
						// A newer drop replaces the hold, so redraw these tokens even then.
						setTimeout(() => {
							for (const [id, s] of held) if (settle.get(id) === s) settle.delete(id);
							redrawTokens();
						}, 1500);
					} else if (!drop.ox && !drop.oy && !e.shiftKey && selection.length > 1) select([drop.id]);
				} else if (box) {
					const b = box;
					box = null;
					boxGraphics.clear();
					if (Math.hypot(b.b.x - b.a.x, b.b.y - b.a.y) * zoom > 4) {
						const ids = inBox(
							Object.values(room.tokens).filter((t) => role === 'dm' || !t.hidden),
							b.a,
							b.b
						);
						select(b.add ? [...new Set([...selection, ...ids])] : ids);
					}
				} else if (wallStart && tool.mode === 'wall') {
					// A click adds a segment. A second click on the same point ends the chain.
					const [x, y] = snapAt(world.toLocal(e.global), e);
					if (Math.hypot(x - wallStart[0], y - wallStart[1]) > 5) {
						send('wall.add', { id: newId(), x1: wallStart[0], y1: wallStart[1], x2: x, y2: y });
						wallStart = [x, y];
					} else if (!wallNew) wallStart = null;
					wallNew = false;
				} else if (fogStart && (tool.mode === 'reveal' || tool.mode === 'hide') && tool.shape === 'rect') {
					last = { x: e.global.x, y: e.global.y };
					const q = snapAt(world.toLocal(last), e);
					if (Math.min(Math.abs(q[0] - fogStart[0]), Math.abs(q[1] - fogStart[1])) > 2)
						send('fog.add', { id: newId(), mode: tool.mode, shape: 'rect', points: [fogStart, q] });
				}
				fogStart = null;
				fogPreview.clear();
				pan = false;
			};
			instance.stage.on('pointerup', end);
			instance.stage.on('pointerupoutside', end);
			measureClear = () => clearMeasure();
			window.addEventListener('table-measure-clear', measureClear);
			onVisibility = () => {
				if (document.hidden) clearPointer();
			};
			onPointerLeave = () => clearPointer();
			document.addEventListener('visibilitychange', onVisibility);
			instance.canvas.addEventListener('pointerleave', onPointerLeave);
			window.addEventListener('pointercancel', cancelMeasure);
			instance.canvas.addEventListener('pointercancel', cancelHold);
			instance.canvas.addEventListener('dblclick', (e) => {
				const r = instance.canvas.getBoundingClientRect(),
					p = world.toLocal({ x: e.clientX - r.left, y: e.clientY - r.top });
				if (pingTool() && !itemAt(p)) sendPing(p, e.shiftKey);
			});
			instance.ticker.add(drawPointers);
			const setZoom = (next: number, px = app.screen.width / 2, py = app.screen.height / 2) => {
				next = Math.max(0.25, Math.min(4, next));
				world.position.set(px - ((px - world.x) * next) / zoom, py - ((py - world.y) * next) / zoom);
				world.scale.set(next);
				zoom = next;
			};
			zoomEvent = (e: Event) => setZoom(zoom * Math.exp((e as CustomEvent<number>).detail * 0.18));
			fitEvent = () => {
				if (!room.map) return;
				const s = Math.min(app.screen.width / room.map.width, app.screen.height / room.map.height) * 0.96;
				zoom = s;
				world.scale.set(s);
				world.position.set(
					(app.screen.width - room.map.width * s) / 2,
					(app.screen.height - room.map.height * s) / 2
				);
			};
			const clearPreview = () =>
				previewLayer.removeChildren().forEach((child) => child.destroy({ children: true }));
			previewEvent = async (e: Event) => {
				const d = (
						e as CustomEvent<{
							url: string;
							width: number;
							height: number;
							grid: number;
							gridOffsetX?: number;
							gridOffsetY?: number;
						}>
					).detail,
					key = JSON.stringify(d);
				currentPreviewKey = key;
				try {
					const texture = (await PIXI.Assets.load(textureSource(d.url))) as Pixi.Texture;
					if (key !== currentPreviewKey) return;
					clearPreview();
					previewView ??= { x: world.x, y: world.y, zoom };
					const image = new PIXI.Sprite(texture);
					image.width = d.width;
					image.height = d.height;
					image.alpha = 0.75;
					previewLayer.addChild(image);
					const grid = new PIXI.Graphics();
					for (const x of lines(d.width, Math.max(1, d.grid), d.gridOffsetX ?? 0))
						grid.moveTo(x, 0).lineTo(x, d.height);
					for (const y of lines(d.height, Math.max(1, d.grid), d.gridOffsetY ?? 0))
						grid.moveTo(0, y).lineTo(d.width, y);
					grid.stroke({ color: highlight, alpha: 0.75, width: 2 });
					previewLayer.addChild(grid);
					zoom = Math.min(app.screen.width / d.width, app.screen.height / d.height) * 0.96;
					world.scale.set(zoom);
					world.position.set(
						(app.screen.width - d.width * zoom) / 2,
						(app.screen.height - d.height * zoom) / 2
					);
				} catch {
					clearPreview();
				}
			};
			clearPreviewEvent = () => {
				currentPreviewKey = '';
				clearPreview();
				if (previewView) {
					zoom = previewView.zoom;
					world.scale.set(zoom);
					world.position.set(previewView.x, previewView.y);
					previewView = null;
				}
			};
			centerEvent = (e: Event) => {
				const { x, y } = (e as CustomEvent<{ x: number; y: number }>).detail;
				world.position.set(app.screen.width / 2 - x * zoom, app.screen.height / 2 - y * zoom);
			};
			window.addEventListener('table-zoom', zoomEvent);
			window.addEventListener('table-fit', fitEvent);
			window.addEventListener('table-map-preview', previewEvent);
			window.addEventListener('table-map-preview-clear', clearPreviewEvent);
			window.addEventListener('table-center', centerEvent);
			wallDone = () => {
				wallStart = null;
				fogPreview.clear();
			};
			window.addEventListener('table-wall-done', wallDone);
			// Token tiles in the Tokens panel ask the canvas to place a token.
			// The canvas calls preventDefault when it sends token.add.
			const dropPoint = (detail: { x: number; y: number; size?: number }) => {
				if (!host.contains(document.elementFromPoint(detail.x, detail.y))) return null;
				const r = instance.canvas.getBoundingClientRect(),
					p = world.toLocal({ x: detail.x - r.left, y: detail.y - r.top });
				if (!room.map) return { x: p.x, y: p.y };
				if (p.x < 0 || p.y < 0 || p.x > room.map.width || p.y > room.map.height) return null;
				return dropCell(room.map, p.x, p.y, detail.size);
			};
			tokenDrag = (e: Event) => {
				const detail = (e as CustomEvent<{ x: number; y: number; size?: number } | null>).detail,
					cell = role === 'dm' && detail ? dropPoint(detail) : null,
					side = (room.map?.grid || 70) * (detail?.size ?? 1);
				dropHighlight.clear();
				if (cell)
					dropHighlight
						.rect(cell.x - side / 2, cell.y - side / 2, side, side)
						.fill({ color: highlight, alpha: 0.22 })
						.stroke({ color: highlight, width: 3 });
			};
			tokenDrop = (e: Event) => {
				const detail = (e as CustomEvent<TokenRequest & { x: number; y: number }>).detail,
					cell = role === 'dm' ? dropPoint(detail) : null;
				dropHighlight.clear();
				if (!cell) return;
				send('token.add', newToken(detail, cell.x, cell.y));
				e.preventDefault();
			};
			tokenAdd = (e: Event) => {
				if (role !== 'dm') return;
				let { x, y } = world.toLocal({ x: app.screen.width / 2, y: app.screen.height / 2 });
				if (room.map) {
					x = Math.max(0, Math.min(room.map.width, x));
					y = Math.max(0, Math.min(room.map.height, y));
				}
				send('token.add', newToken((e as CustomEvent<TokenRequest>).detail, x, y, true));
				e.preventDefault();
			};
			// Prop and effect tiles in the Props panel ask the canvas to place an asset, as token tiles do.
			assetDrop = (e: Event) => {
				const detail = (e as CustomEvent<{ asset: LibraryAsset; x: number; y: number; size: number }>).detail,
					cell = role === 'dm' ? dropPoint(detail) : null;
				dropHighlight.clear();
				if (!cell) return;
				send('asset.add', { id: newId(), asset_id: detail.asset.id, ...cell, size: detail.size });
				e.preventDefault();
			};
			assetAdd = (e: Event) => {
				if (role !== 'dm') return;
				let { x, y } = world.toLocal({ x: app.screen.width / 2, y: app.screen.height / 2 });
				if (room.map) {
					x = Math.max(0, Math.min(room.map.width, x));
					y = Math.max(0, Math.min(room.map.height, y));
					({ x, y } = freeCell(room.map, x, y, Object.values(room.assets)));
				}
				const { asset, size } = (e as CustomEvent<{ asset: LibraryAsset; size: number }>).detail;
				send('asset.add', { id: newId(), asset_id: asset.id, x, y, size });
				e.preventDefault();
			};
			window.addEventListener('table-token-drag', tokenDrag);
			window.addEventListener('table-token-drop', tokenDrop);
			window.addEventListener('table-token-add', tokenAdd);
			// The asset drag outlines the same one-cell footprint as a token drag.
			window.addEventListener('table-asset-drag', tokenDrag);
			window.addEventListener('table-asset-drop', assetDrop);
			window.addEventListener('table-asset-add', assetAdd);
			// Name tags follow their token every frame and keep their screen size on every zoom change.
			instance.ticker.add(() => {
				drawHandle();
				if (resizing && handleLabel.visible) placeResizeLabel(resizing);
				for (const [id, tag] of tags) tag.position.copyFrom(views.get(id)!.position);
				if (labelZoom === world.scale.x) return;
				labelZoom = world.scale.x;
				for (const [id, view] of views) if (room.tokens[id]) drawNameTag(view, room.tokens[id]);
				drawMeasurements();
			});
			// A middle click must not start autoscroll or paste.
			instance.canvas.addEventListener('mousedown', (e) => {
				if (e.button === 1) e.preventDefault();
			});
			instance.canvas.addEventListener('auxclick', (e) => {
				if (e.button === 1) e.preventDefault();
			});
			touchMove = (e: Event) => {
				const t = e as TouchEvent;
				if (t.touches.length < 2) return;
				cancelHold();
				t.preventDefault();
				fogStart = null;
				stroke = null;
				shape = null;
				erased = null;
				box = null;
				cancelPress();
				fogPreview.clear();
				boxGraphics.clear();
				const rect = instance.canvas.getBoundingClientRect(),
					a = t.touches[0],
					b = t.touches[1],
					cx = (a.clientX + b.clientX) / 2 - rect.left,
					cy = (a.clientY + b.clientY) / 2 - rect.top,
					distance = Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);
				if (!gesture) {
					const local = world.toLocal({ x: cx, y: cy });
					gesture = { distance, zoom, x: local.x, y: local.y };
				}
				const next = Math.max(0.25, Math.min(4, (gesture.zoom * distance) / gesture.distance));
				zoom = next;
				world.scale.set(next);
				world.position.set(cx - gesture.x * next, cy - gesture.y * next);
			};
			touchEnd = (e: Event) => {
				if ((e as TouchEvent).touches.length < 2) gesture = null;
			};
			instance.canvas.addEventListener('touchmove', touchMove, { passive: false });
			instance.canvas.addEventListener('touchend', touchEnd);
			instance.canvas.addEventListener('touchcancel', touchEnd);
			keydown = (e: Event) => {
				const k = e as KeyboardEvent,
					target = k.target as HTMLElement | null;
				const typing = !!target?.closest('input, textarea, select, [contenteditable]');
				if (k.code === 'Space' && !typing) spaceDown = true;
				if (k.key === 'Escape') {
					if (radius) radiusDone();
					// Escape ends a measurement in progress, and in the Measure tool clears the kept one.
					if (measurePoints || measureMode !== 'none') clearMeasure();
					fogStart = null;
					wallStart = null;
					selectedAssetId = null;
					polygonPoints = [];
					box = null;
					shape = null;
					fogPreview.clear();
					boxGraphics.clear();
				}
				if (k.key === 'Enter' && tool.shape === 'poly' && polygonPoints.length > 2) {
					send('fog.add', { id: newId(), mode: tool.mode, shape: 'poly', points: polygonPoints });
					polygonPoints = [];
					fogPreview.clear();
				}
				// The table page deletes selected tokens.
				if ((k.key === 'Delete' || k.key === 'Backspace') && selectedFogId && !typing)
					send('fog.remove', { id: selectedFogId });
				// shortcut: the item menu does not cover props yet. Delete is the only way to remove one.
				if (
					(k.key === 'Delete' || k.key === 'Backspace') &&
					selectedAssetId &&
					tool.mode === 'move' &&
					!typing
				) {
					send('asset.remove', { id: selectedAssetId });
					selectedAssetId = null;
				}
				if (
					(k.key === 'Delete' || k.key === 'Backspace') &&
					selectedWallId &&
					tool.mode === 'wall' &&
					!typing
				)
					send('wall.remove', { id: selectedWallId });
			};
			keyup = (e: Event) => {
				if ((e as KeyboardEvent).code === 'Space') spaceDown = false;
			};
			window.addEventListener('keydown', keydown);
			window.addEventListener('keyup', keyup);
			instance.canvas.addEventListener(
				'wheel',
				(e) => {
					e.preventDefault();
					const r = instance.canvas.getBoundingClientRect(),
						px = e.clientX - r.left,
						py = e.clientY - r.top;
					setZoom(zoom * Math.exp(-e.deltaY * 0.001), px, py);
				},
				{ passive: false }
			);
			// Right-click on a token selects it and opens the item menu.
			instance.canvas.addEventListener('contextmenu', (e) => {
				e.preventDefault();
				if (tool.mode !== 'move' || selectFogMode) return;
				const r = instance.canvas.getBoundingClientRect(),
					token = tokenAt(world.toLocal({ x: e.clientX - r.left, y: e.clientY - r.top }));
				if (!token) return;
				if (!selection.includes(token.id)) select([token.id]);
				openMenu(e.clientX, e.clientY);
			});
			// The page anchors the selection bar to the selected tokens.
			instance.ticker.add(() => {
				const r = instance.canvas.getBoundingClientRect(),
					g = room.map?.grid || 70;
				let left = Infinity,
					top = Infinity,
					right = -Infinity,
					bottom = -Infinity;
				const d = room.drawings.find((item) => item.id === selectedDrawingId);
				if (d) {
					const b = drawingBox(d),
						[ox, oy] = inkDrag ? offsetFor(d.id, inkDrag.dx, inkDrag.dy) : [0, 0],
						x = r.left + world.x,
						y = r.top + world.y;
					left = x + (b.left + ox) * zoom;
					right = x + (b.right + ox) * zoom;
					top = y + (b.top + oy) * zoom;
					bottom = y + (b.bottom + oy) * zoom;
				}
				for (const id of selection) {
					const view = views.get(id),
						t = room.tokens[id];
					if (!view?.visible || !t) continue;
					const half = ((g * (t.size || 1)) / 2) * zoom,
						x = r.left + world.x + view.x * zoom,
						y = r.top + world.y + view.y * zoom;
					left = Math.min(left, x - half);
					right = Math.max(right, x + half);
					top = Math.min(top, y - half);
					bottom = Math.max(bottom, y + half);
				}
				// The selection bar hides during a token drag, so it does not cover the distance.
				const moving = dragging && (dragging.ox || dragging.oy),
					rect = left === Infinity || moving ? null : { left, top, right, bottom },
					key = JSON.stringify(rect);
				if (key !== boundsKey) {
					boundsKey = key;
					onbounds(rect);
				}
			});
			ready = true;
			drawFog();
			drawInk();
			redrawTokens();
			redrawAssets();
			drawMeasurements();
		})();
		return () => {
			dead = true;
			window.removeEventListener('table-zoom', zoomEvent);
			window.removeEventListener('table-fit', fitEvent);
			window.removeEventListener('table-map-preview', previewEvent);
			window.removeEventListener('table-map-preview-clear', clearPreviewEvent);
			window.removeEventListener('table-center', centerEvent);
			window.removeEventListener('table-wall-done', wallDone);
			window.removeEventListener('table-token-drag', tokenDrag);
			window.removeEventListener('table-token-drop', tokenDrop);
			window.removeEventListener('table-token-add', tokenAdd);
			window.removeEventListener('table-asset-drag', tokenDrag);
			window.removeEventListener('table-asset-drop', assetDrop);
			window.removeEventListener('table-asset-add', assetAdd);
			window.removeEventListener('table-measure-clear', measureClear);
			document.removeEventListener('visibilitychange', onVisibility);
			if (app) app.canvas.removeEventListener('pointerleave', onPointerLeave);
			clearPointer();
			cancelHold();
			window.removeEventListener('pointercancel', cancelMeasure);
			window.removeEventListener('keydown', keydown);
			window.removeEventListener('keyup', keyup);
			if (app) {
				app.canvas.removeEventListener('touchmove', touchMove);
				app.canvas.removeEventListener('touchend', touchEnd);
				app.canvas.removeEventListener('touchcancel', touchEnd);
				app.destroy(true, { children: true });
			}
		};
	});
	$effect(() => {
		const hover = hoveredFogId,
			selected = selectedFogId,
			combatHover = hoveredCombatTokenId,
			wallSelected = selectedWallId,
			drawingSelected = selectedDrawingId,
			measurements = room.measurements;
		if (ready) {
			const map = room.map;
			if (
				map &&
				renderedMap !==
					`${map.url}:${map.width}:${map.height}:${map.grid}:${map.gridOffsetX}:${map.gridOffsetY}:${map.gridVisible}`
			)
				void loadMap(map);
			drawFog();
			drawInk();
			redrawTokens();
			redrawAssets();
			drawMeasurements();
			void hover;
			void selected;
			void combatHover;
			void wallSelected;
			void drawingSelected;
			void measurements;
		}
	});
</script>

<!-- data-pointers names the live pointers for tests. The canvas draws them. -->
<div
	bind:this={host}
	tabindex="-1"
	data-pointers={room.pointers.map((p) => `${p.name} (${p.role})`).join(', ')}
	class={['canvas', pan ? 'grabbing' : (spaceDown || panTool) && 'grab']}
	role="application"
	aria-label="Campaign map"
></div>
{#if note}
	<input
		class="note"
		aria-label="Note text"
		placeholder="Type a note"
		maxlength="200"
		style:left="{note.left}px"
		style:top="{note.top}px"
		style:color={pen.color}
		style:font-size="{note.size}px"
		style:width="{Math.max(8, noteText.length + 2)}ch"
		bind:value={noteText}
		onkeydown={(e) => {
			if (e.key === 'Enter') saveNote();
			else if (e.key === 'Escape') {
				note = null;
				noteText = '';
			}
		}}
		onblur={saveNote}
		{@attach (el) => el.focus()}
	/>
{/if}
{#if renderedMap}<span class="sr-only">Map rendered</span>{/if}
<ul class="sr-only" aria-label="Visible tokens">
	{#each Object.values(room.tokens) as token (token.id)}<li data-token-id={token.id}>
			{token.name} at {Math.round(token.x)}, {Math.round(token.y)}{(token.size || 1) > 1
				? `, ${token.size}×${token.size}`
				: ''}{token.locked ? ', locked' : ''}{token.id === activeTokenId ? ', current turn' : ''}{token
				.conditions?.length
				? `, ${token.conditions.join(', ')}`
				: ''}
		</li>{/each}
</ul>
<ul class="sr-only" aria-label="Placed assets">
	{#each Object.values(room.assets) as asset (asset.id)}<li data-asset-id={asset.id}>
			{asset.kind} asset at {Math.round(asset.x)}, {Math.round(asset.y)}{asset.size > 1
				? `, ${asset.size}×${asset.size}`
				: ''}
		</li>{/each}
</ul>
<p class="sr-only" aria-live="polite" data-testid="ping-status">{pingNote}</p>
<ul class="sr-only" aria-label="Drawings">
	{#each room.drawings as d (d.id)}
		{@const b = drawingBox(d)}
		<li>
			{kindNames[d.kind]}{d.kind === 'text' ? ` "${d.text}"` : ''} at {Math.round(b.left)}, {Math.round(
				b.top
			)}{d.owner && d.owner === account ? ', yours' : ''}
		</li>
	{/each}
</ul>
<ul class="sr-only" aria-label="Active measurements" aria-live="polite">
	{#each room.measurements as measurement (measurement.id)}<li>
			{measurement.owner} measures {measurement.kind}: {measureLabel(
				measurement.feet,
				room.map?.feetPerGrid || 5
			)}
		</li>{/each}
</ul>

<style>
	.canvas {
		position: absolute;
		inset: 0;
		overflow: hidden;
		touch-action: none;
	}
	.canvas :global(canvas) {
		display: block;
	}
	/* The text box opens at the clicked map point. Its type matches the note size at this zoom. */
	.note {
		position: absolute;
		z-index: var(--z-panel);
		max-width: calc(100% - var(--gutter));
		padding: 0 var(--space-1);
		border: 1px solid var(--table-accent);
		border-radius: var(--radius-sm);
		background: var(--table-panel);
		box-shadow: var(--table-shadow);
		font-family: var(--font);
		font-weight: var(--weight-bold);
		line-height: 1.25;
	}
	.note:focus {
		outline: none;
		box-shadow: var(--focus);
	}
	/* Pixi sets an inline cursor on the canvas, so the pan cursor needs !important. */
	.grab :global(canvas) {
		cursor: grab !important;
	}
	.grabbing :global(canvas) {
		cursor: grabbing !important;
	}
</style>
