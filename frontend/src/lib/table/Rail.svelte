<script lang="ts">
	import {
		Clapperboard,
		Map,
		MousePointer2,
		Move,
		Eye,
		Users,
		Plus,
		Trash2,
		Library,
		Ruler
	} from '@lucide/svelte';
	import Scenes from './Scenes.svelte';
	import GridAlign from './GridAlign.svelte';
	import type { GridFit } from './gridAlign';
	import { newId, fogLabel, type AssetPlacement, type Fog, type MapData, type Token } from './state';
	import { filterAssets, type LibraryAsset } from './assets';
	type Tool = 'select' | 'pan' | 'fog' | 'tokens' | 'walls' | 'assets' | 'map' | 'measure' | 'scenes';
	type FogMode = 'reveal' | 'hide';
	type FogShape = 'rect' | 'poly';
	let {
		campaign,
		send,
		setTool,
		map,
		tokens,
		fog,
		walls = [],
		placements = [],
		exploration = 0,
		centerToken,
		selectedId,
		lastFogId,
		selectedFogId,
		selectFogMode,
		setSelectFogMode,
		selectFog,
		hoverFog,
		drawings = 0,
		active,
		setActiveTool,
		measureMode = $bindable('none')
	}: {
		campaign: string;
		send: (type: string, payload: unknown) => void;
		setTool: (mode: 'move' | 'reveal' | 'hide' | 'wall', shape: 'rect' | 'poly') => void;
		map: MapData | null;
		tokens: Token[];
		fog: Fog[];
		walls?: { id: string; x1: number; y1: number; x2: number; y2: number }[];
		placements?: AssetPlacement[];
		exploration?: number;
		centerToken: (id: string) => void;
		selectedId: string | null;
		lastFogId: string | null;
		selectedFogId: string | null;
		selectFogMode: boolean;
		setSelectFogMode: (active: boolean) => void;
		selectFog: (id: string | null) => void;
		hoverFog: (id: string | null) => void;
		drawings?: number;
		active: Tool;
		setActiveTool: (tool: Tool) => void;
		measureMode?: 'none' | 'line' | 'range';
	} = $props();
	let mode = $state<FogMode>('reveal'),
		shape = $state<FogShape>('rect');
	let mapURL = $state('/maps/ashen-keep.svg'),
		mapAsset = $state<{ id: string; url: string } | null>(null),
		grid = $state(70),
		gridOffsetX = $state(0),
		gridOffsetY = $state(0),
		aligning = $state<'new' | 'live' | null>(null),
		uploading = $state(false),
		feetPerGrid = $state(5),
		feetDirty = $state(false),
		tokenName = $state(''),
		image = $state('/tokens/knight.svg'),
		notice = $state('');
	let mapFile = $state<HTMLInputElement>();
	let showConfirm = $state(false);
	let showClearConfirm = $state(false);
	let selectedPlacementId = $state<string | null>(null);
	let selectedToken = $derived(tokens.find((token) => token.id === selectedId));
	let selectedPlacement = $derived(placements.find((item) => item.id === selectedPlacementId));
	let previewData = $state.raw<{ url: string; width: number; height: number } | null>(null);
	let previewRequest: {
		url: string;
		promise: Promise<{ url: string; width: number; height: number } | null>;
	} | null = null;
	const maps = ['/maps/ashen-keep.svg', '/maps/frost-cavern.svg'];
	const images = [
		'/tokens/knight.svg',
		'/tokens/ranger.svg',
		'/tokens/mage.svg',
		'/tokens/goblin.svg',
		'/tokens/orc.svg',
		'/tokens/skeleton.svg'
	];
	let assets = $state<LibraryAsset[]>([]),
		search = $state(''),
		kind = $state(''),
		favoritesOnly = $state(false),
		privateUpload = $state(false),
		file = $state<File | null>(null),
		uploadName = $state(''),
		uploadKind = $state<LibraryAsset['kind']>('token');
	function choose(tool: Tool) {
		setActiveTool(tool);
		if (tool !== 'measure') measureMode = 'none';
		if (tool !== 'map') window.dispatchEvent(new Event('table-map-preview-clear'));
		else void previewMap();
		if (tool === 'fog') setTool(mode, shape);
		else if (tool === 'walls') setTool('wall', 'rect');
		else setTool('move', 'rect');
	}
	async function applyMap() {
		try {
			const dimensions = await previewMap();
			if (!dimensions || dimensions.url !== mapURL || Number(feetPerGrid) <= 0)
				throw new Error('Map settings are invalid');
			if ((fog.length || tokens.length || walls.length || exploration || drawings) && !showConfirm) {
				showConfirm = true;
				return;
			}
			if (fog.length) send('fog.clear', {});
			send('map.set', {
				url: mapURL,
				...(mapAsset?.url === mapURL ? { asset_id: mapAsset.id } : {}),
				width: dimensions.width,
				height: dimensions.height,
				grid: Number(grid),
				gridOffsetX,
				gridOffsetY,
				feetPerGrid: Number(feetPerGrid)
			});
			window.dispatchEvent(new Event('table-map-preview-clear'));
			showConfirm = false;
			feetDirty = false;
			notice = 'Map set';
		} catch {
			notice = 'Map settings are invalid';
		}
	}
	const centerCell = () => {
		const g = Number(map?.grid ?? grid) || 70;
		return {
			x: (Math.floor((map?.width ?? 1000) / 2 / g) + 0.5) * g,
			y: (Math.floor((map?.height ?? 700) / 2 / g) + 0.5) * g
		};
	};
	function addToken(name = tokenName.trim(), src = image, asset_id?: string) {
		if (!name) return;
		send('token.add', {
			id: newId(),
			name,
			...centerCell(),
			hidden: false,
			image: src,
			...(asset_id ? { asset_id } : {}),
			currentHp: 10,
			maxHp: 10,
			lightRadius: 0,
			visionRadius: 0,
			auras: []
		});
		tokenName = '';
	}
	function draw(modeNext: FogMode, shapeNext: FogShape) {
		mode = modeNext;
		shape = shapeNext;
		setActiveTool('fog');
		setTool(modeNext, shapeNext);
	}
	$effect(() => {
		if (map && !feetDirty) feetPerGrid = map.feetPerGrid;
	});
	async function previewMap() {
		const url = mapURL;
		const show = (data: { url: string; width: number; height: number }) => {
			if (mapURL === url)
				window.dispatchEvent(
					new CustomEvent('table-map-preview', {
						detail: { ...data, grid: Number(grid), gridOffsetX, gridOffsetY }
					})
				);
		};
		if (previewData?.url === url) {
			show(previewData);
			return previewData;
		}
		if (previewRequest?.url === url) return previewRequest.promise;
		const promise = (async () => {
			try {
				const img = new Image();
				img.src = url;
				await img.decode();
				const data = { url, width: img.naturalWidth, height: img.naturalHeight };
				previewData = data;
				show(data);
				return data;
			} catch {
				window.dispatchEvent(new Event('table-map-preview-clear'));
				return null;
			}
		})();
		previewRequest = { url, promise };
		try {
			return await promise;
		} finally {
			if (previewRequest?.url === url) previewRequest = null;
		}
	}
	const errorText = async (r: Response, fallback: string) =>
		(await r.json().catch(() => ({}))).error ?? fallback;
	async function loadAssets() {
		// A local query string, not reactive state.
		// eslint-disable-next-line svelte/prefer-svelte-reactivity
		const q = new URLSearchParams();
		if (search) q.set('name', search);
		if (kind) q.set('kind', kind);
		const r = await fetch(`/api/campaigns/${campaign}/assets?${q}`);
		if (!r.ok) {
			notice = await errorText(r, 'Assets could not load');
			return;
		}
		assets = (await r.json()).assets ?? [];
	}
	$effect(() => {
		if (active === 'assets') void loadAssets();
	});
	async function upload() {
		if (!file || !uploadName.trim()) return;
		const form = new FormData();
		form.set('file', file);
		form.set('name', uploadName.trim());
		form.set('kind', uploadKind);
		form.set('visibility', privateUpload ? 'private' : 'shared');
		const r = await fetch(`/api/campaigns/${campaign}/assets`, { method: 'POST', body: form });
		if (!r.ok) {
			notice = await errorText(r, 'Upload failed');
			return;
		}
		file = null;
		uploadName = '';
		notice = 'Asset uploaded';
		await loadAssets();
	}
	// A new map image starts with the grid at offset 0.
	function pickMap(url: string, asset: { id: string; url: string } | null = null) {
		mapURL = url;
		mapAsset = asset;
		gridOffsetX = 0;
		gridOffsetY = 0;
	}
	async function uploadMap(picked: File) {
		uploading = true;
		notice = '';
		try {
			const form = new FormData();
			form.set('file', picked);
			form.set('name', picked.name.replace(/\.[^.]+$/, '').slice(0, 120) || 'Map');
			form.set('kind', 'map');
			form.set('visibility', 'shared');
			const r = await fetch(`/api/campaigns/${campaign}/assets`, { method: 'POST', body: form });
			if (!r.ok) {
				notice = await errorText(r, 'Map upload failed');
				return;
			}
			const created = await r.json();
			const url = `/api/assets/${created.id}/image?campaign=${campaign}`;
			pickMap(url, { id: created.id, url });
			choose('map');
			if (await previewMap()) aligning = 'new';
			else notice = 'The uploaded image could not be read';
		} finally {
			uploading = false;
		}
	}
	function applyAlign(fit: GridFit) {
		if (aligning === 'live') {
			send('map.settings', { grid: fit.grid, gridOffsetX: fit.offsetX, gridOffsetY: fit.offsetY });
			notice = 'Grid aligned';
		} else {
			grid = fit.grid;
			gridOffsetX = fit.offsetX;
			gridOffsetY = fit.offsetY;
			void previewMap();
		}
		aligning = null;
	}
	function use(asset: LibraryAsset) {
		if (asset.kind === 'map') {
			pickMap(asset.image_url, { id: asset.id, url: asset.image_url });
			choose('map');
		} else if (asset.kind === 'token') addToken(asset.name, asset.image_url, asset.id);
		else send('asset.add', { id: newId(), asset_id: asset.id, ...centerCell(), size: 1 });
	}
	async function favorite(asset: LibraryAsset) {
		const r = await fetch(`/api/assets/${asset.id}/favorite`, { method: asset.favorite ? 'DELETE' : 'PUT' });
		if (!r.ok) notice = await errorText(r, 'Favorite could not change');
		await loadAssets();
	}
	async function removeAsset(asset: LibraryAsset) {
		const r = await fetch(`/api/assets/${asset.id}?campaign=${campaign}`, { method: 'DELETE' });
		if (!r.ok) {
			notice = await errorText(r, 'Asset could not be removed');
			return;
		}
		notice = 'Asset removed from search';
		await loadAssets();
	}
</script>

<aside class="rail" aria-label="Dungeon master tools">
	<nav aria-label="Tools">
		<button aria-label="Select" aria-pressed={active === 'select'} onclick={() => choose('select')}
			><MousePointer2 /></button
		>
		<button aria-label="Pan" aria-pressed={active === 'pan'} onclick={() => choose('pan')}><Move /></button>
		<button aria-label="Fog" aria-pressed={active === 'fog'} onclick={() => choose('fog')}><Eye /></button>
		<button aria-label="Tokens" aria-pressed={active === 'tokens'} onclick={() => choose('tokens')}
			><Users /></button
		>
		<button aria-label="Walls" aria-pressed={active === 'walls'} onclick={() => choose('walls')}
			><span>▰</span></button
		>
		<button aria-label="Measure" aria-pressed={active === 'measure'} onclick={() => choose('measure')}
			><Ruler /></button
		>
		<button aria-label="Asset library" aria-pressed={active === 'assets'} onclick={() => choose('assets')}
			><Library /></button
		>
		<button aria-label="Map" aria-pressed={active === 'map'} onclick={() => choose('map')}><Map /></button>
		<button aria-label="Scenes" aria-pressed={active === 'scenes'} onclick={() => choose('scenes')}
			><Clapperboard /></button
		>
	</nav>
	{#if active === 'scenes'}<Scenes campaignId={campaign} />{/if}
	{#if active === 'measure'}<section aria-label="Measure tools">
			<h2>Measure</h2>
			<div class="row">
				<button
					aria-pressed={measureMode === 'line'}
					onclick={() => (measureMode = measureMode === 'line' ? 'none' : 'line')}>Line</button
				><button
					aria-pressed={measureMode === 'range'}
					onclick={() => (measureMode = measureMode === 'range' ? 'none' : 'range')}>Range</button
				>
			</div>
			<small>Drag on the map. Release to clear.</small>
		</section>{/if}
	{#if active === 'fog'}<section aria-label="Fog tools">
			<h2>Fog</h2>
			{#if showClearConfirm}<div class="confirm" role="alertdialog" aria-label="Confirm clear fog">
					<p>Clear all fog shapes?</p>
					<button onclick={() => (showClearConfirm = false)}>Cancel</button><button
						onclick={() => {
							send('fog.clear', {});
							showClearConfirm = false;
						}}>Clear fog</button
					>
				</div>{/if}
			<div class="row">
				<button aria-pressed={mode === 'reveal'} onclick={() => draw('reveal', shape)}>Reveal</button><button
					aria-pressed={mode === 'hide'}
					onclick={() => draw('hide', shape)}>Hide</button
				>
			</div>
			<div class="row">
				<button aria-pressed={shape === 'rect'} onclick={() => draw(mode, 'rect')}>Rect</button><button
					aria-pressed={shape === 'poly'}
					onclick={() => draw(mode, 'poly')}>Polygon</button
				>
			</div>
			<button
				onclick={() => {
					if (lastFogId) send('fog.remove', { id: lastFogId });
				}}>Undo</button
			><button aria-pressed={selectFogMode} onclick={() => setSelectFogMode(!selectFogMode)}
				>Select shape</button
			><button onclick={() => (showClearConfirm = true)}>Clear fog</button>
			<h3>Shapes</h3>
			{#each fog as item, i (item.id)}<div
					class="row"
					role="group"
					aria-label={fogLabel(item, i)}
					onmouseenter={() => hoverFog(item.id)}
					onmouseleave={() => hoverFog(null)}
				>
					<button
						class="list"
						aria-pressed={selectedFogId === item.id}
						onclick={() => {
							setSelectFogMode(false);
							selectFog(item.id);
						}}>{fogLabel(item, i)}</button
					><button aria-label="Delete {fogLabel(item, i)}" onclick={() => send('fog.remove', { id: item.id })}
						><Trash2 size={16} /></button
					>
				</div>{/each}
		</section>{/if}
	{#if active === 'tokens'}<section aria-label="Tokens">
			<h2>Tokens</h2>
			<div class="images">
				{#each images as src (src)}<button
						aria-label="Choose {src.split('/').at(-1)}"
						aria-pressed={image === src}
						onclick={() => (image = src)}><img {src} alt="" /></button
					>{/each}
			</div>
			<label>Name<input bind:value={tokenName} /></label><button onclick={() => addToken()}
				><Plus size={16} /> Add token</button
			>{#each tokens as token (token.id)}<button
					class="list"
					aria-pressed={selectedId === token.id}
					onclick={() => centerToken(token.id)}>{token.name}{token.hidden ? ' (hidden)' : ''}</button
				>{/each}{#if selectedToken}<label
					>Selected token size (squares)<input
						type="number"
						min="1"
						step="1"
						value={selectedToken.size ?? 1}
						onchange={(e) =>
							send('token.update', { id: selectedToken.id, size: e.currentTarget.valueAsNumber })}
					/></label
				>{/if}
		</section>{/if}
	{#if active === 'walls'}<section aria-label="Walls">
			<h2>Walls</h2>
			<p>Drag on the map to draw a blocking wall.</p>
			{#each walls as wall (wall.id)}<div class="row">
					<span>Wall</span><button
						aria-label="Remove wall"
						onclick={() => send('wall.remove', { id: wall.id })}><Trash2 size={16} /></button
					>
				</div>{/each}
		</section>{/if}
	{#if active === 'assets'}<section aria-label="Asset library">
			<h2>Asset library</h2>
			<label>Search<input bind:value={search} oninput={() => void loadAssets()} /></label><label
				>Kind<select bind:value={kind} onchange={() => void loadAssets()}
					><option value="">All kinds</option><option value="map">Maps</option><option value="token"
						>Tokens</option
					><option value="effect">Spell effects</option><option value="prop">Props</option></select
				></label
			><label class="check"><input type="checkbox" bind:checked={favoritesOnly} /> Favorites</label
			>{#each filterAssets(assets, search, kind, favoritesOnly) as asset (asset.id)}<div class="asset">
					<img src={asset.image_url} alt="" />
					<div>
						<b>{asset.name}</b><small>{asset.kind} · {asset.visibility}</small><button
							onclick={() => use(asset)}>{asset.kind === 'map' ? 'Use map' : 'Place'}</button
						><button onclick={() => void favorite(asset)}>{asset.favorite ? 'Unfavorite' : 'Favorite'}</button
						>{#if asset.can_delete}<button onclick={() => void removeAsset(asset)}>Remove</button>{/if}
					</div>
				</div>{/each}
			<h3>Upload</h3>
			<label>Name<input bind:value={uploadName} /></label><label
				>Kind<select bind:value={uploadKind}
					><option value="map">Map</option><option value="token">Token</option><option value="effect"
						>Spell effect</option
					><option value="prop">Prop</option></select
				></label
			><label
				>Image<input
					type="file"
					accept="image/png,image/jpeg,image/webp"
					onchange={(e) => (file = e.currentTarget.files?.[0] ?? null)}
				/></label
			><label class="check"><input type="checkbox" bind:checked={privateUpload} /> Private to me</label
			><button onclick={() => void upload()}><Plus size={16} /> Upload</button>
			<h3>Placed</h3>
			{#each placements as item (item.id)}<div class="row">
					<button
						class="list"
						aria-pressed={selectedPlacementId === item.id}
						onclick={() => (selectedPlacementId = item.id)}>{item.kind}</button
					><button aria-label="Remove placement" onclick={() => send('asset.remove', { id: item.id })}
						><Trash2 size={16} /></button
					>
				</div>{/each}{#if selectedPlacement}<label
					>Selected placement size (squares)<input
						type="number"
						min="1"
						step="1"
						value={selectedPlacement.size}
						onchange={(e) =>
							send('asset.update', { id: selectedPlacement.id, size: e.currentTarget.valueAsNumber })}
					/></label
				>{/if}
		</section>{/if}
	{#if active === 'map'}<section aria-label="Map">
			<h2>Map</h2>
			{#if map}<label class="check"
					><input
						type="checkbox"
						checked={map.gridVisible !== false}
						onchange={(e) => send('map.settings', { gridVisible: e.currentTarget.checked })}
					/>Show grid</label
				><label class="check"
					><input
						type="checkbox"
						checked={map.snap !== false}
						onchange={(e) => send('map.settings', { snap: e.currentTarget.checked })}
					/>Snap positions</label
				><label
					>Current spacing (pixels)<input
						type="number"
						min="1"
						step="1"
						value={map.grid || 70}
						onchange={(e) => send('map.settings', { grid: e.currentTarget.valueAsNumber })}
					/></label
				><button onclick={() => (aligning = 'live')}>Align grid</button>{/if}{#if showConfirm}<div
					class="confirm"
					role="alertdialog"
					aria-label="Confirm map change"
				>
					<p>Changing the map clears fog, walls, explored areas, and drawings. Tokens stay.</p>
					<button
						onclick={() => {
							showConfirm = false;
						}}>Cancel</button
					><button onclick={applyMap}>Change map</button>
				</div>{/if}
			<div class="images">
				{#each maps as src (src)}<button
						aria-label="Choose {src.split('/').at(-1)}"
						aria-pressed={mapURL === src}
						onclick={() => {
							pickMap(src);
							void previewMap();
						}}><img {src} alt="" /></button
					>{/each}
			</div>
			<button disabled={uploading} onclick={() => mapFile?.click()}
				>{uploading ? 'Uploading…' : 'Upload map'}</button
			><input
				bind:this={mapFile}
				class="hidden"
				type="file"
				accept="image/png,image/jpeg,image/webp"
				aria-label="Map image file"
				onchange={(e) => {
					const picked = e.currentTarget.files?.[0];
					e.currentTarget.value = '';
					if (picked) void uploadMap(picked);
				}}
			/><label
				>Map URL<input
					bind:value={mapURL}
					oninput={() => {
						mapAsset = null;
						gridOffsetX = 0;
						gridOffsetY = 0;
						void previewMap();
					}}
				/></label
			><label
				>Grid size<input type="number" min="1" bind:value={grid} oninput={() => void previewMap()} /></label
			><label
				>Feet per grid square<input
					type="number"
					min="0.01"
					step="0.01"
					bind:value={feetPerGrid}
					oninput={() => (feetDirty = true)}
				/></label
			><button disabled={!previewData || previewData.url !== mapURL} onclick={() => (aligning = 'new')}
				>Align grid</button
			><button onclick={applyMap}>Apply map</button>
		</section>{/if}
	{#if notice}<small role="status">{notice}</small>{/if}
	{#if aligning === 'live' && map}<GridAlign
			url={map.url}
			width={map.width}
			height={map.height}
			grid={map.grid}
			offsetX={map.gridOffsetX ?? 0}
			offsetY={map.gridOffsetY ?? 0}
			applyLabel="Apply to map"
			onapply={applyAlign}
			onclose={() => (aligning = null)}
		/>{:else if aligning === 'new' && previewData}<GridAlign
			url={previewData.url}
			width={previewData.width}
			height={previewData.height}
			grid={Number(grid) || 70}
			offsetX={gridOffsetX}
			offsetY={gridOffsetY}
			onapply={applyAlign}
			onclose={() => (aligning = null)}
		/>{/if}
</aside>

<svelte:window
	ondragover={(e) => {
		if (e.dataTransfer?.types.includes('Files')) e.preventDefault();
	}}
	ondrop={(e) => {
		const dropped = e.dataTransfer?.files[0];
		if (!dropped || !dropped.type.startsWith('image/')) return;
		e.preventDefault();
		void uploadMap(dropped);
	}}
/>

<style>
	.rail {
		pointer-events: none;
		display: flex;
		min-height: 0;
		max-height: 100%;
		gap: 10px;
		align-items: flex-start;
		color: var(--ink);
		font: 14px system-ui;
	}
	.rail > * {
		pointer-events: auto;
	}
	.rail nav,
	section {
		display: grid;
		gap: 6px;
		padding: 8px;
		border: 1px solid var(--line);
		border-radius: 12px;
		background: var(--paper-raised);
		box-shadow: var(--shadow);
	}
	nav {
		display: grid;
		max-height: 100%;
		overflow: auto;
	}
	.rail button {
		min-width: 44px;
		min-height: 44px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--paper);
		color: var(--ink);
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 5px;
		padding: 0 var(--space-2);
		cursor: pointer;
	}
	.rail button:hover:not(:disabled) {
		background: var(--paper-deep);
	}
	.rail button[aria-pressed='true'] {
		background: var(--accent);
		color: var(--on-accent);
	}
	section {
		width: 270px;
		max-height: 100%;
		min-height: 120px;
		overflow: auto;
	}
	h2,
	h3 {
		margin: 4px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.row button {
		flex: 1;
	}
	.rail label {
		display: grid;
		gap: 4px;
	}
	.rail input,
	.rail select {
		min-height: 38px;
		padding: 5px;
	}
	.rail label.check {
		display: flex;
		align-items: center;
	}
	.check input {
		min-height: auto;
	}
	.hidden {
		display: none;
	}
	.list {
		justify-content: flex-start !important;
	}
	.asset {
		display: flex;
		gap: 8px;
		align-items: center;
		border-top: 1px solid var(--line);
		padding: 6px;
	}
	.asset img {
		width: 56px;
		height: 50px;
		object-fit: contain;
	}
	.asset div {
		display: grid;
		gap: 3px;
	}
	.asset small {
		opacity: 0.7;
	}
	@media (max-width: 600px) {
		.rail {
			flex-direction: column;
		}
		.rail nav {
			display: grid;
			grid-template-columns: 44px;
		}
		section {
			width: min(86vw, 340px);
			max-height: none;
			min-height: 0;
		}
	}
</style>
