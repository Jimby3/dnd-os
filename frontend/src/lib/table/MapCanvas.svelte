<script lang="ts">
	import { onMount } from 'svelte';
	import type * as Pixi from 'pixi.js';
	import { lines } from './gridAlign';
	import {
		dropCell,
		newId,
		newToken,
		rowRuns,
		topFogAt,
		type Pen,
		type State,
		type TokenRequest
	} from './state';
	let {
		pen,
		room,
		role,
		send,
		tool,
		measureMode = 'none',
		canMeasure = false,
		canMove = true,
		canPointer = true,
		panTool,
		selectedId,
		selectToken,
		selectFogMode,
		selectedFogId,
		hoveredFogId,
		hoveredCombatTokenId,
		selectFog
	}: {
		pen: Pen;
		room: State;
		role: 'dm' | 'player';
		send: (type: string, payload: unknown) => void;
		tool: { mode: 'move' | 'reveal' | 'hide' | 'wall'; shape: 'rect' | 'poly' };
		measureMode?: 'none' | 'line' | 'range';
		canMeasure?: boolean;
		canMove?: boolean;
		canPointer?: boolean;
		panTool: boolean;
		selectedId: string | null;
		selectToken: (id: string | null) => void;
		selectFogMode: boolean;
		selectedFogId: string | null;
		hoveredFogId: string | null;
		hoveredCombatTokenId: string | null;
		selectFog: (id: string | null) => void;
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
	let tokens: Pixi.Container;
	let assetLayer: Pixi.Container;
	// Pixi object caches, not reactive state.
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const assetViews = new Map<string, Pixi.Sprite>();
	// eslint-disable-next-line svelte/prefer-svelte-reactivity
	const views = new Map<string, Pixi.Container>();
	// A token drag moves only its view. The room changes when the server answers the move.
	// `settle` holds the dropped view in place until then.
	type TokenDrag = { id: string; dx: number; dy: number; x: number; y: number; cx?: number; cy?: number };
	let dragging: TokenDrag | null = null;
	let settle: TokenDrag | null = null;
	let draggingAsset: { id: string; dx: number; dy: number; x: number; y: number } | null = null;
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
		tagSurface = '',
		highlight = '',
		activeColor = '',
		revealColor = '',
		hideColor = '',
		tokenFill = '',
		font = '';
	let tokenDrag: EventListener;
	let tokenDrop: EventListener;
	let tokenAdd: EventListener;
	let ready = $state(false);
	let renderedMap = $state('');
	let fogStart: number[] | null = null;
	let ink: Pixi.Container;
	let stroke: number[][] | null = null;
	let measureStart: [number, number] | null = null;
	let measureLastSent = 0;
	let pointerLastSent = 0;
	let pointerActive = false;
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
	function drawInk() {
		if (!ink) return;
		ink.removeChildren().forEach((child) => child.destroy());
		for (const d of room.drawings) {
			const color = Number.parseInt(d.color.slice(1), 16);
			if (d.kind === 'stroke' && d.points)
				ink.addChild(
					new PIXI.Graphics()
						.poly(d.points.flat(), false)
						.stroke({ color, width: d.width ?? 4, cap: 'round', join: 'round' })
				);
			else if (d.kind === 'text') {
				const t = new PIXI.Text({
					text: d.text ?? '',
					style: { fill: color, fontSize: 24, fontWeight: 'bold', stroke: { color: 0x000000, width: 4 } }
				});
				t.position.set(d.x ?? 0, d.y ?? 0);
				ink.addChild(t);
			}
		}
	}
	function drawMeasurements() {
		if (!measurementsLayer || !PIXI) return;
		measurementsLayer.removeChildren().forEach((child) => child.destroy({ children: true }));
		for (const measurement of room.measurements) {
			const g = new PIXI.Graphics(),
				[a, b] = measurement.points;
			if (measurement.kind === 'line')
				g.moveTo(a[0], a[1]).lineTo(b[0], b[1]).stroke({ color: highlight, width: 4 });
			else g.circle(a[0], a[1], measurement.radius ?? 0).stroke({ color: highlight, width: 4 });
			measurementsLayer.addChild(g);
			const label = new PIXI.Text({
				text: `${measurement.feet.toFixed(1)} ft`,
				style: { fill: highlight, fontSize: 18, fontWeight: 'bold', stroke: { color: tagSurface, width: 4 } }
			});
			label.position.set(b[0] + 8, b[1] + 8);
			measurementsLayer.addChild(label);
		}
	}
	function drawPointers() {
		if (!pointersLayer || !PIXI) return;
		pointersLayer.removeChildren().forEach((child) => child.destroy({ children: true }));
		for (const pointer of room.pointers) {
			const color = Number.parseInt(pointer.color.slice(1), 16);
			pointersLayer.addChild(
				new PIXI.Graphics().circle(pointer.x, pointer.y, 6).fill(color).stroke({ color: 0xffffff, width: 2 })
			);
			const label = new PIXI.Text({
				text: pointer.name,
				style: { fill: color, fontSize: 16, fontWeight: 'bold', stroke: { color: 0x000000, width: 4 } }
			});
			label.position.set(pointer.x + 9, pointer.y + 7);
			pointersLayer.addChild(label);
		}
	}
	function clearPointer() {
		if (pointerActive) send('pointer.clear', {});
		pointerActive = false;
	}
	// Leaving the Pointer tool clears the shared pointer.
	$effect(() => {
		if (!canPointer) clearPointer();
	});
	function clearActiveMeasurement() {
		if (!measureStart) return;
		send('measure.clear', {});
		measureStart = null;
	}
	// A name pill under the token. It keeps a readable screen size: 10 to 14 px text.
	// It hides when the token is under 20 screen px and cuts long names with an ellipsis.
	function drawNameTag(view: Pixi.Container, token: State['tokens'][string]) {
		const tag = view.getChildByLabel('name-tag') as Pixi.Container | null;
		if (!tag) return;
		const [pill, text] = tag.children as [Pixi.Graphics, Pixi.Text];
		const z = world.scale.x || 1,
			cell = (room.map?.grid || 70) * (token.size || 1),
			screenCell = cell * z,
			font = Math.max(10, Math.min(14, (room.map?.grid || 70) * z * 0.22)),
			scale = font / 13 / z,
			maxWidth = Math.min(160, Math.max(84, screenCell * 1.6)) / (font / 13);
		tag.visible = screenCell >= 20;
		if (!tag.visible) return;
		text.text = token.name;
		for (let n = token.name.length - 1; text.width > maxWidth && n > 1; n--)
			text.text = `${token.name.slice(0, n).trimEnd()}…`;
		const w = text.width + 12,
			h = text.height + 4;
		pill
			.clear()
			.roundRect(-w / 2, 0, w, h, h / 2)
			.fill({ color: tagSurface, alpha: 0.85 });
		text.position.set(0, 2);
		tag.scale.set(scale);
		tag.position.set(0, (cell / 2) * 0.92);
	}
	function redrawTokens() {
		if (!ready) return;
		for (const [id, view] of views)
			if (!room.tokens[id]) {
				tokens.removeChild(view);
				view.destroy({ children: true });
				views.delete(id);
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
				tag.label = 'name-tag';
				const tagText = new PIXI.Text({
					text: '',
					resolution: 2,
					style: { fill: tagInk, fontSize: 13, fontWeight: '500', fontFamily: font }
				});
				tagText.anchor.set(0.5, 0);
				tag.addChild(new PIXI.Graphics(), tagText);
				view.addChild(auraRing, activeRing, hoverRing, disk, label, tag);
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
					selectToken(token.id);
					const p = world.toLocal(e.global);
					dragging = { id: token.id, dx: p.x - token.x, dy: p.y - token.y, x: token.x, y: token.y };
				});
				views.set(token.id, view);
				tokens.addChild(view);
			}
			if (settle?.id === token.id && (token.x !== settle.x || token.y !== settle.y)) settle = null;
			const hold = dragging?.id === token.id ? dragging : settle?.id === token.id ? settle : null;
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
			active?.clear().rect(-half, -half, extent, extent).stroke({ color: activeColor, width: 5 });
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
			if (activeRing)
				activeRing.visible =
					!room.combat.masked &&
					room.combat.entries.find((entry) => entry.id === room.combat.active)?.tokenId === token.id;
			const hoverRing = view.children.find((child) => child.label === 'combat-hover-ring');
			if (hoverRing) hoverRing.visible = hoveredCombatTokenId === token.id;
			const rings = view.children.find((child) => child.label === 'aura-rings') as Pixi.Graphics | undefined;
			if (rings) {
				rings.clear();
				const grid = room.map?.grid ?? 70;
				for (const aura of token.auras ?? []) {
					const color = Number.parseInt(aura.color.replace('#', ''), 16);
					rings
						.circle(0, 0, aura.radius * grid)
						.stroke({ color: Number.isNaN(color) ? highlight : color, width: 3, alpha: 0.8 });
				}
				const lightRadius = token.lightRadius ?? 0;
				if (lightRadius > 0) {
					rings.circle(0, 0, lightRadius * grid).fill({ color: 0xffec99, alpha: 0.08 });
					rings.circle(0, 0, lightRadius * grid).stroke({ color: 0xffec99, width: 2, alpha: 0.55 });
				}
			}
		}
	}

	function redrawAssets() {
		if (!ready) return;
		const g = room.map?.grid ?? 70;
		for (const [id, view] of assetViews)
			if (!room.assets[id]) {
				assetLayer.removeChild(view);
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
					sprite.eventMode = 'static';
					sprite.cursor = role === 'dm' ? 'grab' : 'default';
					sprite.on('pointerdown', (e) => {
						if (e.button !== 0 || role !== 'dm' || tool.mode !== 'move' || panTool || spaceDown) return;
						e.stopPropagation();
						const p = world.toLocal(e.global),
							a = room.assets[asset.id];
						if (a) draggingAsset = { id: a.id, dx: p.x - a.x, dy: p.y - a.y, x: a.x, y: a.y };
					});
					assetLayer.addChild(sprite);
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
			revealColor = token('--table-success');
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
			world.addChild(mapLayer, previewLayer);
			fog = new PIXI.Graphics();
			fogPreview = new PIXI.Graphics();
			fogHighlight = new PIXI.Graphics();
			exploredShade = new PIXI.Graphics();
			wallGraphics = new PIXI.Graphics();
			tokens = new PIXI.Container();
			measurementsLayer = new PIXI.Container();
			pointersLayer = new PIXI.Container();
			ink = new PIXI.Container();
			dropHighlight = new PIXI.Graphics();
			world.addChild(
				assetLayer,
				dropHighlight,
				tokens,
				fog,
				exploredShade,
				wallGraphics,
				fogPreview,
				fogHighlight,
				ink,
				measurementsLayer,
				pointersLayer
			);
			instance.stage.eventMode = 'static';
			instance.stage.hitArea = instance.screen;
			instance.stage.on('pointerdown', (e) => {
				// Middle-mouse drag and Space drag pan in every tool.
				if (e.button === 1 || spaceDown) {
					pan = true;
					last = { x: e.global.x, y: e.global.y };
					return;
				}
				const p = world.toLocal(e.global);
				if (measureMode !== 'none' && canMeasure) {
					measureStart = [p.x, p.y];
					measureLastSent = 0;
					return;
				}
				if (pen.tool !== 'off' && !panTool && !spaceDown) {
					if (pen.tool === 'stroke') stroke = [[p.x, p.y]];
					else if (pen.text.trim())
						send('drawing.add', {
							id: newId(),
							kind: 'text',
							color: pen.color,
							x: p.x,
							y: p.y,
							text: pen.text.trim()
						});
					return;
				}
				if (selectFogMode) {
					selectFog(topFogAt(room.fog, p.x, p.y));
					return;
				}
				if (tool.mode === 'move' && !panTool && !spaceDown) {
					const asset =
						role === 'dm' &&
						Object.values(room.assets).find(
							(item) =>
								Math.abs(item.x - p.x) < ((room.map?.grid || 70) * item.size) / 2 &&
								Math.abs(item.y - p.y) < ((room.map?.grid || 70) * item.size) / 2
						);
					if (asset) {
						draggingAsset = { id: asset.id, dx: p.x - asset.x, dy: p.y - asset.y, x: asset.x, y: asset.y };
						return;
					}
					const token = Object.values(room.tokens).find(
						(item) =>
							Math.abs(item.x - p.x) < ((room.map?.grid || 70) * (item.size || 1)) / 2 &&
							Math.abs(item.y - p.y) < ((room.map?.grid || 70) * (item.size || 1)) / 2
					);
					if (token) {
						selectToken(token.id);
						if (canMove)
							dragging = { id: token.id, dx: p.x - token.x, dy: p.y - token.y, x: token.x, y: token.y };
						return;
					}
				}
				selectToken(null);
				last = { x: e.global.x, y: e.global.y };
				pan = panTool || spaceDown;
				if (tool.mode !== 'move' && !spaceDown) {
					fogStart = [p.x, p.y];
					last = { x: e.global.x, y: e.global.y };
				}
			});
			instance.stage.on('globalpointermove', (e) => {
				if (canPointer && room.map) {
					const p = world.toLocal(e.global),
						now = Date.now();
					if (p.x < 0 || p.y < 0 || p.x > room.map.width || p.y > room.map.height) clearPointer();
					else if (now - pointerLastSent >= 50) {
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
				if (measureStart) {
					const now = Date.now();
					if (now - measureLastSent >= 40) {
						const p = world.toLocal(e.global);
						send('measure.set', { kind: measureMode, points: [measureStart, [p.x, p.y]] });
						measureLastSent = now;
					}
				} else if (fogStart) {
					last = { x: e.global.x, y: e.global.y };
					const p = world.toLocal(e.global);
					fogPreview.clear();
					if (tool.mode === 'wall') dashedLine(fogPreview, [fogStart, [p.x, p.y]]);
					else if (tool.shape === 'rect')
						dashedLine(fogPreview, [
							[fogStart[0], fogStart[1]],
							[p.x, fogStart[1]],
							[p.x, p.y],
							[fogStart[0], p.y],
							[fogStart[0], fogStart[1]]
						]);
				} else if (tool.mode !== 'move' && tool.shape === 'poly' && polygonPoints.length) {
					const p = world.toLocal(e.global);
					fogPreview.clear();
					dashedLine(fogPreview, [...polygonPoints, [p.x, p.y]]);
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
					const p = world.toLocal(e.global);
					dragging.cx = p.x - dragging.dx;
					dragging.cy = p.y - dragging.dy;
					views.get(dragging.id)?.position.set(dragging.cx, dragging.cy);
				} else if (pan) {
					world.x += e.global.x - last.x;
					world.y += e.global.y - last.y;
					last = { x: e.global.x, y: e.global.y };
				}
			});
			instance.stage.on('pointertap', (e) => {
				if (selectFogMode || e.button !== 0 || spaceDown) return;
				if (tool.mode !== 'move' && tool.shape === 'poly') {
					const p = world.toLocal(e.global);
					const first = polygonPoints[0];
					if (first && polygonPoints.length > 2 && Math.hypot(p.x - first[0], p.y - first[1]) < 14 / zoom) {
						send('fog.add', { id: newId(), mode: tool.mode, shape: 'poly', points: polygonPoints });
						polygonPoints = [];
						fogPreview.clear();
						return;
					}
					polygonPoints.push([p.x, p.y]);
				}
			});
			const end = (e: Pixi.FederatedPointerEvent) => {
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
				if (measureStart) {
					clearActiveMeasurement();
				} else if (draggingAsset) {
					const asset = room.assets[draggingAsset.id];
					if (asset) {
						const { x, y } = asset;
						asset.x = draggingAsset.x;
						asset.y = draggingAsset.y;
						send('asset.update', { id: asset.id, x, y });
						redrawAssets();
					}
					draggingAsset = null;
				} else if (dragging) {
					const drop = dragging;
					dragging = null;
					if (drop.cx !== undefined && room.tokens[drop.id]) {
						send('token.move', { id: drop.id, x: drop.cx, y: drop.cy });
						settle = drop;
						// A rejected move, or a move back to the same cell, sends no change.
						// A newer drop replaces `settle`, so redraw this token even then.
						setTimeout(() => {
							if (settle === drop) settle = null;
							redrawTokens();
						}, 1500);
					}
				} else if (fogStart && tool.mode === 'wall') {
					last = { x: e.global.x, y: e.global.y };
					const p = world.toLocal(last);
					if (Math.hypot(p.x - fogStart[0], p.y - fogStart[1]) > 5)
						send('wall.add', { id: newId(), x1: fogStart[0], y1: fogStart[1], x2: p.x, y2: p.y });
				} else if (fogStart && (tool.mode === 'reveal' || tool.mode === 'hide') && tool.shape === 'rect') {
					last = { x: e.global.x, y: e.global.y };
					const p = world.toLocal(last);
					if (Math.abs(p.x - fogStart[0]) + Math.abs(p.y - fogStart[1]) > 5)
						send('fog.add', { id: newId(), mode: tool.mode, shape: 'rect', points: [fogStart, [p.x, p.y]] });
				}
				fogStart = null;
				fogPreview.clear();
				pan = false;
			};
			instance.stage.on('pointerup', end);
			instance.stage.on('pointerupoutside', end);
			window.addEventListener('pointerup', clearActiveMeasurement);
			onVisibility = () => {
				if (document.hidden) clearPointer();
			};
			onPointerLeave = () => clearPointer();
			document.addEventListener('visibilitychange', onVisibility);
			instance.canvas.addEventListener('pointerleave', onPointerLeave);
			window.addEventListener('pointercancel', clearActiveMeasurement);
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
			// Token tiles in the Tokens panel ask the canvas to place a token.
			// The canvas calls preventDefault when it sends token.add.
			const dropPoint = (detail: { x: number; y: number }) => {
				if (!host.contains(document.elementFromPoint(detail.x, detail.y))) return null;
				const r = instance.canvas.getBoundingClientRect(),
					p = world.toLocal({ x: detail.x - r.left, y: detail.y - r.top });
				if (!room.map) return { x: p.x, y: p.y };
				if (p.x < 0 || p.y < 0 || p.x > room.map.width || p.y > room.map.height) return null;
				return dropCell(room.map, p.x, p.y);
			};
			tokenDrag = (e: Event) => {
				const detail = (e as CustomEvent<{ x: number; y: number } | null>).detail,
					cell = role === 'dm' && detail ? dropPoint(detail) : null,
					g = room.map?.grid || 70;
				dropHighlight.clear();
				if (cell)
					dropHighlight
						.rect(cell.x - g / 2, cell.y - g / 2, g, g)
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
			window.addEventListener('table-token-drag', tokenDrag);
			window.addEventListener('table-token-drop', tokenDrop);
			window.addEventListener('table-token-add', tokenAdd);
			// Name tags keep their screen size, so they follow every zoom change.
			instance.ticker.add(() => {
				if (labelZoom === world.scale.x) return;
				labelZoom = world.scale.x;
				for (const [id, view] of views) if (room.tokens[id]) drawNameTag(view, room.tokens[id]);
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
				t.preventDefault();
				fogStart = null;
				stroke = null;
				fogPreview.clear();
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
				if (k.code === 'Space' && !target?.closest('input, textarea, select, [contenteditable]'))
					spaceDown = true;
				if (k.key === 'Escape') {
					clearActiveMeasurement();
					fogStart = null;
					polygonPoints = [];
					fogPreview.clear();
				}
				if (k.key === 'Enter' && tool.shape === 'poly' && polygonPoints.length > 2) {
					send('fog.add', { id: newId(), mode: tool.mode, shape: 'poly', points: polygonPoints });
					polygonPoints = [];
					fogPreview.clear();
				}
				if ((k.key === 'Delete' || k.key === 'Backspace') && selectedFogId)
					send('fog.remove', { id: selectedFogId });
				else if ((k.key === 'Delete' || k.key === 'Backspace') && selectedId)
					send('token.remove', { id: selectedId });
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
			ready = true;
			drawFog();
			drawInk();
			redrawTokens();
			redrawAssets();
			drawMeasurements();
			drawPointers();
		})();
		return () => {
			dead = true;
			window.removeEventListener('table-zoom', zoomEvent);
			window.removeEventListener('table-fit', fitEvent);
			window.removeEventListener('table-map-preview', previewEvent);
			window.removeEventListener('table-map-preview-clear', clearPreviewEvent);
			window.removeEventListener('table-center', centerEvent);
			window.removeEventListener('table-token-drag', tokenDrag);
			window.removeEventListener('table-token-drop', tokenDrop);
			window.removeEventListener('table-token-add', tokenAdd);
			window.removeEventListener('pointerup', clearActiveMeasurement);
			document.removeEventListener('visibilitychange', onVisibility);
			if (app) app.canvas.removeEventListener('pointerleave', onPointerLeave);
			clearPointer();
			window.removeEventListener('pointercancel', clearActiveMeasurement);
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
			drawPointers();
			void hover;
			void selected;
			void combatHover;
			void measurements;
		}
	});
</script>

<div
	bind:this={host}
	class={['canvas', pan ? 'grabbing' : (spaceDown || panTool) && 'grab']}
	role="application"
	aria-label="Campaign map"
></div>
{#if renderedMap}<span class="sr-only">Map rendered</span>{/if}
<ul class="sr-only" aria-label="Visible tokens">
	{#each Object.values(room.tokens) as token (token.id)}<li data-token-id={token.id}>
			{token.name} at {Math.round(token.x)}, {Math.round(token.y)}
		</li>{/each}
</ul>
<ul class="sr-only" aria-label="Placed assets">
	{#each Object.values(room.assets) as asset (asset.id)}<li data-asset-id={asset.id}>
			{asset.kind} asset at {Math.round(asset.x)}, {Math.round(asset.y)}
		</li>{/each}
</ul>
<!-- bare UI for task 322, #360 replaces it -->
<ul class="sr-only" aria-label="Active pointers" aria-live="polite">
	{#each room.pointers as pointer (pointer.id)}<li>
			{pointer.name} ({pointer.role}) at {Math.round(pointer.x)}, {Math.round(pointer.y)}
		</li>{/each}
</ul>
<ul class="sr-only" aria-label="Active measurements" aria-live="polite">
	{#each room.measurements as measurement (measurement.id)}<li>
			{measurement.owner} measures {measurement.kind}: {measurement.feet.toFixed(1)} feet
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
	/* Pixi sets an inline cursor on the canvas, so the pan cursor needs !important. */
	.grab :global(canvas) {
		cursor: grab !important;
	}
	.grabbing :global(canvas) {
		cursor: grabbing !important;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}
</style>
