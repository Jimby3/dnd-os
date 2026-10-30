<script lang="ts">
	import { onMount } from 'svelte';
	import type * as Pixi from 'pixi.js';
	import { newId, topFogAt, type State } from './state';
	let { room, role, send, tool, selectedId, selectToken, selectFogMode, selectedFogId, selectFog }: { room: State; role: 'dm' | 'player'; send: (type: string, payload: unknown) => void; tool: { mode: 'move' | 'reveal' | 'hide'; shape: 'rect' | 'poly' }; selectedId: string | null; selectToken: (id: string | null) => void; selectFogMode:boolean; selectedFogId:string|null; selectFog:(id:string|null)=>void } = $props();
	let host: HTMLDivElement;
	let PIXI: typeof Pixi;
	let app: Pixi.Application;
	let world: Pixi.Container;
	let mapLayer: Pixi.Container;
	let fog: Pixi.Graphics;
	let fogPreview: Pixi.Graphics;
	let tokens: Pixi.Container;
	const views = new Map<string, Pixi.Container>();
	let dragging: { id: string; dx: number; dy: number } | null = null;
	let pan = false;
	let last = { x: 0, y: 0 };
	let zoom = 1;
	let spaceDown = false;
	let ready = $state(false);
	let renderedMap = $state('');
	let fogStart: number[] | null = null;
	let polygonPoints: number[][] = [];
	let rename = $state('');
	let zoomEvent: EventListener;
	let fitEvent: EventListener;
	let keydown: EventListener;
	let keyup: EventListener;
	function drawFog() {
		if (!fog || !room.map) return;
		fog.clear().rect(0, 0, room.map.width, room.map.height).fill(0x03040a);
		for (const shape of room.fog) {
			const [a, b] = shape.points;
			if (shape.shape === 'rect' && a && b) {
				const x = Math.min(a[0], b[0]), y = Math.min(a[1], b[1]);
				if (shape.mode === 'reveal') fog.rect(x, y, Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1])).cut();
				else fog.rect(x, y, Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1])).fill(0x03040a);
			} else if (shape.points.length > 2) {
				fog.poly(shape.points.flat()).closePath();
				if (shape.mode === 'reveal') fog.cut(); else fog.fill(0x03040a);
			}
		}
		fog.alpha = role === 'dm' ? 0.5 : 1;
	}
	function redrawTokens() {
		if (!ready) return;
		for (const [id, view] of views) if (!room.tokens[id]) { tokens.removeChild(view); view.destroy({ children: true }); views.delete(id); }
		for (const token of Object.values(room.tokens)) {
			let view = views.get(token.id);
			if (!view) {
				view = new PIXI.Container();
				const activeRing = new PIXI.Graphics().circle(0, 0, (room.map?.grid ?? 70) * 0.49).stroke({ color: 0xfacc15, width: 5 });
				activeRing.label = 'active-ring'; activeRing.visible = false;
				const disk = new PIXI.Graphics().circle(0, 0, (room.map?.grid ?? 70) * 0.43).fill({ color: 0x334155, alpha: 1 }).stroke({ color: 0xe2e8f0, width: 3 });
				const label = new PIXI.Text({ text: token.name.slice(0, 2).toUpperCase(), style: { fill: 0xffffff, fontSize: (room.map?.grid ?? 70) * 0.25, fontWeight: 'bold' } }); label.anchor.set(0.5);
				view.addChild(activeRing, disk, label);
				if (token.image) void PIXI.Assets.load(token.image).then((texture: Pixi.Texture) => {
					if (!view || view.destroyed) return;
					const sprite = new PIXI.Sprite(texture); sprite.anchor.set(0.5); sprite.width = sprite.height = (room.map?.grid ?? 70) * 0.82; view.addChild(sprite); disk.visible = false; label.visible = false;
				}).catch(() => {});
				view.eventMode = 'static'; view.cursor = role === 'dm' ? 'grab' : 'grab';
				view.on('pointerdown', (e) => { if (tool.mode !== 'move') return; e.stopPropagation(); selectToken(token.id); const p = world.toLocal(e.global); dragging = { id: token.id, dx: p.x - token.x, dy: p.y - token.y }; });
				views.set(token.id, view); tokens.addChild(view);
			}
			view.position.set(token.x, token.y); view.alpha = role === 'dm' && token.hidden ? 0.4 : 1;
			view.visible = role === 'dm' || !token.hidden;
			const label = view.children.find((child) => child instanceof PIXI.Text) as Pixi.Text | undefined;
			if (label) label.text = token.name.slice(0, 2).toUpperCase();
			const activeRing = view.children.find((child) => child.label === 'active-ring');
			if (activeRing) activeRing.visible = !room.combat.masked && room.combat.entries.find((entry) => entry.id === room.combat.active)?.tokenId === token.id;
		}
	}
	function revealed(x: number, y: number) {
		let visible = false;
		for (const shape of room.fog) {
			let inside = false;
			if (shape.shape === 'rect' && shape.points.length > 1) {
				const [[x1, y1], [x2, y2]] = shape.points;
				inside = x >= Math.min(x1, x2) && x <= Math.max(x1, x2) && y >= Math.min(y1, y2) && y <= Math.max(y1, y2);
			} else {
				for (let i = 0, j = shape.points.length - 1; i < shape.points.length; j = i++) {
					const [xi, yi] = shape.points[i], [xj, yj] = shape.points[j];
					if ((yi > y) !== (yj > y) && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi) inside = !inside;
				}
			}
			if (inside) visible = shape.mode === 'reveal';
		}
		return visible;
	}
	async function loadMap(map: NonNullable<State['map']>) {
		const key = `${map.url}:${map.width}:${map.height}:${map.grid}`;
		try {
			const texture = await PIXI.Assets.load(map.url) as Pixi.Texture;
			if (key !== `${room.map?.url}:${room.map?.width}:${room.map?.height}:${room.map?.grid}`) return;
			mapLayer.removeChildren().forEach((child) => child.destroy());
			const image = new PIXI.Sprite(texture); image.width = map.width; image.height = map.height; mapLayer.addChild(image);
			const grid = new PIXI.Graphics();
			const gridSize = map.grid > 0 ? map.grid : 70;
			for (let x = 0; x <= map.width; x += gridSize) grid.moveTo(x, 0).lineTo(x, map.height);
			for (let y = 0; y <= map.height; y += gridSize) grid.moveTo(0, y).lineTo(map.width, y);
			grid.stroke({ color: 0x09111a, alpha: 0.35, width: 1 }); mapLayer.addChild(grid);
			renderedMap = key;
			const scale = Math.min(app.screen.width / map.width, app.screen.height / map.height) * 0.96;
			zoom = scale; world.scale.set(scale); world.position.set((app.screen.width - map.width * scale) / 2, (app.screen.height - map.height * scale) / 2);
		} catch { /* Keep the initials fallback when the map image fails. */ }
	}
	onMount(() => {
		let dead = false;
		(async () => {
			PIXI = await import('pixi.js');
			const instance = new PIXI.Application();
			await instance.init({ resizeTo: host, background: 0x07080f, antialias: true, resolution: devicePixelRatio || 1, autoDensity: true });
			if (dead) return instance.destroy(true);
			app = instance; host.appendChild(instance.canvas); world = new PIXI.Container(); instance.stage.addChild(world);
			mapLayer = new PIXI.Container(); world.addChild(mapLayer);
			fog = new PIXI.Graphics(); fogPreview = new PIXI.Graphics(); tokens = new PIXI.Container(); world.addChild(tokens, fog, fogPreview);
			instance.stage.eventMode = 'static'; instance.stage.hitArea = instance.screen;
			instance.stage.on('pointerdown', (e) => { const p=world.toLocal(e.global);if(selectFogMode){selectFog(topFogAt(room.fog,p.x,p.y));return;}selectToken(null); last = { x: e.global.x, y: e.global.y }; pan = tool.mode === 'move' || spaceDown; if (tool.mode !== 'move' && !spaceDown) fogStart = [p.x,p.y]; });
			instance.stage.on('globalpointermove', (e) => {
				if (fogStart) { last = { x: e.global.x, y: e.global.y }; const p=world.toLocal(e.global); fogPreview.clear(); if(tool.shape==='rect') fogPreview.rect(Math.min(fogStart[0],p.x),Math.min(fogStart[1],p.y),Math.abs(p.x-fogStart[0]),Math.abs(p.y-fogStart[1])).stroke({color:tool.mode==='reveal'?0x7bdcb5:0xff8a8a,width:3,alpha:.9}); }
				if (dragging) { const p = world.toLocal(e.global), token = room.tokens[dragging.id]; if (token) { token.x = p.x - dragging.dx; token.y = p.y - dragging.dy; redrawTokens(); } }
				else if (pan) { world.x += e.global.x - last.x; world.y += e.global.y - last.y; last = { x: e.global.x, y: e.global.y }; }
			});
			instance.stage.on('pointertap', (e) => { if (tool.mode !== 'move' && tool.shape === 'poly') { const p = world.toLocal(e.global); polygonPoints.push([p.x, p.y]); if (e.detail > 1 && polygonPoints.length > 2) { send('fog.add', { id: newId(), mode: tool.mode, shape: 'poly', points: polygonPoints }); polygonPoints = []; } } });
			const end = () => { if (dragging) { const token = room.tokens[dragging.id], g = room.map?.grid || 70; if (token) { token.x = (Math.floor(token.x / g) + 0.5) * g; token.y = (Math.floor(token.y / g) + 0.5) * g; send('token.move', { id: token.id, x: token.x, y: token.y }); } dragging = null; redrawTokens(); } else if (fogStart && tool.mode !== 'move' && tool.shape === 'rect') { const p = world.toLocal(last); if (Math.abs(p.x-fogStart[0])+Math.abs(p.y-fogStart[1]) > 5) send('fog.add', { id: newId(), mode: tool.mode, shape: 'rect', points: [fogStart, [p.x,p.y]] }); } fogStart = null; fogPreview.clear(); pan = false; };
			instance.stage.on('pointerup', end); instance.stage.on('pointerupoutside', end);
			const setZoom = (next:number, px=app.screen.width/2, py=app.screen.height/2) => { next=Math.max(.25,Math.min(4,next)); world.position.set(px-(px-world.x)*next/zoom,py-(py-world.y)*next/zoom);world.scale.set(next);zoom=next; };
			zoomEvent=(e:Event)=>setZoom(zoom*Math.exp((e as CustomEvent<number>).detail*.18));
			fitEvent=()=>{if(!room.map)return;const s=Math.min(app.screen.width/room.map.width,app.screen.height/room.map.height)*.96;zoom=s;world.scale.set(s);world.position.set((app.screen.width-room.map.width*s)/2,(app.screen.height-room.map.height*s)/2);};
			window.addEventListener('table-zoom',zoomEvent);window.addEventListener('table-fit',fitEvent);
			keydown=(e:Event)=>{const k=e as KeyboardEvent;if(k.code==='Space')spaceDown=true;if(k.key==='Escape'){fogStart=null;polygonPoints=[];fogPreview.clear();}if(k.key==='Enter'&&tool.shape==='poly'&&polygonPoints.length>2){send('fog.add',{id:newId(),mode:tool.mode,shape:'poly',points:polygonPoints});polygonPoints=[];}if((k.key==='Delete'||k.key==='Backspace')&&selectedFogId)send('fog.remove',{id:selectedFogId});else if((k.key==='Delete'||k.key==='Backspace')&&selectedId)send('token.remove',{id:selectedId});};keyup=(e:Event)=>{if((e as KeyboardEvent).code==='Space')spaceDown=false;};window.addEventListener('keydown',keydown);window.addEventListener('keyup',keyup);
			instance.canvas.addEventListener('wheel', (e) => { e.preventDefault(); const r = instance.canvas.getBoundingClientRect(), px = e.clientX-r.left, py=e.clientY-r.top; setZoom(zoom*Math.exp(-e.deltaY*.001),px,py); }, { passive: false });
			ready = true; drawFog(); redrawTokens();
		})();
		return () => { dead = true; window.removeEventListener('table-zoom',zoomEvent);window.removeEventListener('table-fit',fitEvent);window.removeEventListener('keydown',keydown);window.removeEventListener('keyup',keyup);if (app) app.destroy(true, { children: true }); };
	});
	$effect(() => { if (ready) { const map = room.map; if (map && renderedMap !== `${map.url}:${map.width}:${map.height}:${map.grid}`) void loadMap(map); drawFog(); redrawTokens(); } });
	let selectedToken = $derived(selectedId ? room.tokens[selectedId] : undefined);
</script>
<div bind:this={host} class="canvas" aria-label="Campaign map"></div>
{#if renderedMap}<span class="sr-only">Map rendered</span>{/if}
<ul class="sr-only" aria-label="Visible tokens">{#each Object.values(room.tokens).filter((token) => role === 'dm' || (!token.hidden && revealed(token.x, token.y))) as token}<li data-token-id={token.id}>{token.name} at {Math.round(token.x)}, {Math.round(token.y)}</li>{/each}</ul>
{#if role === 'dm' && selectedToken}
	<div class="token-menu"><b>{selectedToken.name}</b><input aria-label="New token name" bind:value={rename} placeholder={selectedToken.name} /><button onclick={() => { if (selectedId && rename.trim()) send('token.update', { id: selectedId, name: rename.trim() }); rename = ''; }}>Rename</button><button onclick={() => { if (selectedId) send('token.update', { id: selectedId, image: `/tokens/${selectedToken.image?.split('/').at(-1)==='knight.svg'?'ranger':selectedToken.image?.split('/').at(-1)==='ranger.svg'?'mage':'knight'}.svg` }); }}>Change image</button><button onclick={() => { if (selectedId) send('token.update', { id: selectedId, hidden: !selectedToken.hidden }); }}>{selectedToken.hidden ? 'Show token' : 'Hide token'}</button><button onclick={() => { if (selectedId) send('token.remove', { id: selectedId }); selectToken(null); }}>Delete token</button></div>
{/if}
<style>.canvas{position:absolute;inset:0;overflow:hidden;touch-action:none}.canvas :global(canvas){display:block}.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}.token-menu{position:absolute;z-index:3;right:18px;bottom:18px;display:grid;gap:7px;min-width:170px;padding:12px;border:1px solid #ffffff2a;border-radius:14px;background:#0d0f1ddd;color:#e8eaf6;backdrop-filter:blur(16px);font:13px system-ui}.token-menu input,.token-menu button{padding:7px;border:1px solid #ffffff28;border-radius:8px;background:#171a2a;color:inherit}.token-menu button{cursor:pointer}</style>
