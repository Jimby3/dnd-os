<script lang="ts">
	import { Plus, Trash2 } from '@lucide/svelte';
	import Scenes from './Scenes.svelte';
	import GridAlign from './GridAlign.svelte';
	import TokenPresets from './TokenPresets.svelte';
	import type { GridFit } from './gridAlign';
	import {
		newId,
		fogLabel,
		uniqueName,
		type AssetPlacement,
		type Fog,
		type MapData,
		type Token
	} from './state';
	import { filterAssets, type LibraryAsset } from './assets';
	let {
		campaign,
		send,
		map,
		tokens,
		fog,
		walls = [],
		selectedFogId,
		selectFog,
		hoverFog,
		setSelectFogMode,
		placements = [],
		exploration = 0,
		centerToken,
		selectedId,
		drawings = 0,
		active = $bindable()
	}: {
		campaign: string;
		send: (type: string, payload: unknown) => void;
		map: MapData | null;
		tokens: Token[];
		fog: Fog[];
		walls?: { id: string }[];
		selectedFogId: string | null;
		selectFog: (id: string | null) => void;
		hoverFog: (id: string | null) => void;
		setSelectFogMode: (active: boolean) => void;
		placements?: AssetPlacement[];
		exploration?: number;
		centerToken: (id: string) => void;
		selectedId: string | null;
		drawings?: number;
		active: string | null;
	} = $props();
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
		notice = $state('');
	let mapFile = $state<HTMLInputElement>();
	let showConfirm = $state(false);
	let selectedPlacementId = $state<string | null>(null);
	let selectedToken = $derived(tokens.find((token) => token.id === selectedId));
	let selectedPlacement = $derived(placements.find((item) => item.id === selectedPlacementId));
	let previewData = $state.raw<{ url: string; width: number; height: number } | null>(null);
	let previewRequest: {
		url: string;
		promise: Promise<{ url: string; width: number; height: number } | null>;
	} | null = null;
	const maps = ['/maps/ashen-keep.svg', '/maps/frost-cavern.svg'];
	const presets = ['Knight', 'Ranger', 'Mage', 'Goblin', 'Orc', 'Skeleton'].map((name) => ({
		name,
		image: `/tokens/${name.toLowerCase()}.svg`
	}));
	let assets = $state<LibraryAsset[]>([]),
		search = $state(''),
		kind = $state(''),
		favoritesOnly = $state(false),
		privateUpload = $state(false),
		file = $state<File | null>(null),
		uploadName = $state(''),
		uploadKind = $state<LibraryAsset['kind']>('token');
	// The map preview shows only while the Map panel is open.
	$effect(() => {
		if (active === 'map') void previewMap();
		else window.dispatchEvent(new Event('table-map-preview-clear'));
	});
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
	// The canvas adds the token on the nearest free cell to the view center.
	function addToken(name: string, image: string, asset_id: string) {
		const detail = { name: uniqueName(name, tokens), image, asset_id };
		window.dispatchEvent(new CustomEvent('table-token-add', { detail, cancelable: true }));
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
			active = 'map';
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
			active = 'map';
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

<aside class="rail" aria-label="Dungeon master panels" hidden={!active}>
	{#if active === 'scenes'}<Scenes campaignId={campaign} />{/if}
	{#if active === 'shapes'}<section aria-label="Shapes">
			<h2>Fog</h2>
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
				</div>{:else}<p class="empty">No fog shapes yet.</p>{/each}
			<h2>Walls</h2>
			{#each walls as wall (wall.id)}<div class="row">
					<span>Wall</span><button
						aria-label="Remove wall"
						onclick={() => send('wall.remove', { id: wall.id })}><Trash2 size={16} /></button
					>
				</div>{:else}<p class="empty">No walls yet.</p>{/each}
		</section>{/if}
	{#if active === 'tokens'}<section aria-label="Tokens">
			<h2>Tokens</h2>
			<p class="hint">Drag a token onto the map. Press one to add it near the center.</p>
			<label>Name (optional)<input bind:value={tokenName} placeholder="Preset name" /></label>
			<TokenPresets {presets} {tokens} bind:name={tokenName} />
			<h3>On the map</h3>
			<ul class="placed" aria-label="Tokens on the map">
				{#each tokens as token (token.id)}<li>
						<button class="list" aria-pressed={selectedId === token.id} onclick={() => centerToken(token.id)}
							><span class="token-name">{token.name}</span>{#if token.hidden}<small>hidden</small
								>{/if}</button
						>
					</li>{:else}<li class="empty">No tokens yet.</li>{/each}
			</ul>
			{#if selectedToken}<label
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
	.rail[hidden] {
		display: none;
	}
	/* The rail stretches to the region height so a tall panel scrolls inside it. */
	.rail {
		display: flex;
		align-self: stretch;
		min-height: 0;
		align-items: flex-start;
		pointer-events: none;
		color: var(--ink);
		font: 14px system-ui;
	}
	.rail > * {
		pointer-events: auto;
	}
	.images img {
		max-width: 100%;
	}
	section {
		display: grid;
		gap: 6px;
		padding: 8px;
		border: 1px solid var(--line);
		border-radius: 12px;
		background: var(--paper-raised);
		box-shadow: var(--shadow);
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
	.empty {
		margin: 0 4px;
		color: var(--ink-muted);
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
	.hint {
		margin: 0 4px;
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.placed {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.placed .list {
		inline-size: 100%;
		justify-content: space-between !important;
	}
	.token-name {
		min-inline-size: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.placed small {
		color: inherit;
		opacity: 0.75;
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
		section {
			width: min(86vw, 340px);
			max-height: 50vh;
			min-height: 0;
		}
	}
</style>
