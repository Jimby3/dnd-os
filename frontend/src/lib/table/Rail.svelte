<script lang="ts">
	import { Link, Plus, Trash2, Upload } from '@lucide/svelte';
	import Scenes from './Scenes.svelte';
	import TablePanel from './TablePanel.svelte';
	import { toast } from './toast.svelte';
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
	import { builtin, loadBuiltin } from './builtin.svelte';
	let {
		campaign,
		send,
		sendConfirmed,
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
		sendConfirmed: (type: string, payload: unknown, message: string) => void;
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
	let mapURL = $state(''),
		mapAsset = $state<{ id: string; url: string } | null>(null),
		grid = $state(70),
		gridOffsetX = $state(0),
		gridOffsetY = $state(0),
		aligning = $state<'new' | 'live' | null>(null),
		uploading = $state(false),
		feetPerGrid = $state(5),
		feetDirty = $state(false),
		tokenName = $state('');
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
	const labels: Record<string, string> = {
		tokens: 'Tokens',
		assets: 'Asset library',
		map: 'Map',
		scenes: 'Scenes',
		shapes: 'Shapes'
	};
	let assets = $state<LibraryAsset[]>([]),
		search = $state(''),
		kind = $state(''),
		favoritesOnly = $state(false),
		privateUpload = $state(false),
		file = $state<File | null>(null),
		uploadName = $state(''),
		uploadKind = $state<LibraryAsset['kind']>('token');
	$effect(() => {
		if (active === 'map' || active === 'tokens') void loadBuiltin(campaign);
	});
	// The first builtin map is the starting pick.
	$effect(() => {
		if (!mapURL && builtin.maps[0]) pickBuiltin(builtin.maps[0]);
	});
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
			sendConfirmed(
				'map.set',
				{
					url: mapURL,
					...(mapAsset?.url === mapURL ? { asset_id: mapAsset.id } : {}),
					width: dimensions.width,
					height: dimensions.height,
					grid: Number(grid),
					gridOffsetX,
					gridOffsetY,
					feetPerGrid: Number(feetPerGrid)
				},
				'Map set'
			);
			window.dispatchEvent(new Event('table-map-preview-clear'));
			showConfirm = false;
			feetDirty = false;
		} catch {
			toast('Map settings are invalid', 'error');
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
			toast(await errorText(r, 'Assets could not load'), 'error');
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
			toast(await errorText(r, 'Upload failed'), 'error');
			return;
		}
		file = null;
		uploadName = '';
		toast('Asset uploaded');
		await loadAssets();
	}
	// A new map image starts with the grid at offset 0.
	function pickMap(url: string, asset: { id: string; url: string } | null = null) {
		mapURL = url;
		mapAsset = asset;
		gridOffsetX = 0;
		gridOffsetY = 0;
	}
	// A builtin map carries its own grid. The art draws 5 ft squares.
	function pickBuiltin(asset: LibraryAsset) {
		pickMap(asset.image_url, { id: asset.id, url: asset.image_url });
		if (asset.grid_size) {
			grid = asset.grid_size;
			gridOffsetX = asset.grid_offset_x;
			gridOffsetY = asset.grid_offset_y;
			feetPerGrid = 5;
			feetDirty = true;
		}
	}
	async function uploadMap(picked: File) {
		uploading = true;
		try {
			const form = new FormData();
			form.set('file', picked);
			form.set('name', picked.name.replace(/\.[^.]+$/, '').slice(0, 120) || 'Map');
			form.set('kind', 'map');
			form.set('visibility', 'shared');
			const r = await fetch(`/api/campaigns/${campaign}/assets`, { method: 'POST', body: form });
			if (!r.ok) {
				toast(await errorText(r, 'Map upload failed'), 'error');
				return;
			}
			const created = await r.json();
			const url = `/api/assets/${created.id}/image?campaign=${campaign}`;
			pickMap(url, { id: created.id, url });
			active = 'map';
			if (await previewMap()) aligning = 'new';
			else toast('The uploaded image could not be read', 'error');
		} finally {
			uploading = false;
		}
	}
	function applyAlign(fit: GridFit) {
		if (aligning === 'live') {
			sendConfirmed(
				'map.settings',
				{ grid: fit.grid, gridOffsetX: fit.offsetX, gridOffsetY: fit.offsetY },
				'Grid aligned'
			);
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
		if (!r.ok) toast(await errorText(r, 'Favorite could not change'), 'error');
		await loadAssets();
	}
	async function removeAsset(asset: LibraryAsset) {
		const r = await fetch(`/api/assets/${asset.id}?campaign=${campaign}`, { method: 'DELETE' });
		if (!r.ok) {
			toast(await errorText(r, 'Asset could not be removed'), 'error');
			return;
		}
		toast('Asset removed from search');
		await loadAssets();
	}
</script>

<aside class="rail" aria-label="Dungeon master panels" hidden={!active}>
	{#if active}<TablePanel label={labels[active] ?? active} id="panel-{active}" close={() => (active = null)}>
			{#if active === 'scenes'}<Scenes campaignId={campaign} />{/if}
			{#if active === 'shapes'}<section aria-label="Shapes">
					<h2>Shapes</h2>
					<h3>Fog</h3>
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
							><button
								class="icon"
								aria-label="Delete {fogLabel(item, i)}"
								data-tip="Delete"
								onclick={() => send('fog.remove', { id: item.id })}
								><Trash2 size={16} aria-hidden="true" /></button
							>
						</div>{:else}<p class="empty">No fog shapes yet. Use the Fog tool to add one.</p>{/each}
					<h3>Walls</h3>
					{#each walls as wall, i (wall.id)}<div class="row">
							<span class="list">Wall {i + 1}</span><button
								class="icon"
								aria-label="Remove wall"
								data-tip="Remove"
								onclick={() => send('wall.remove', { id: wall.id })}
								><Trash2 size={16} aria-hidden="true" /></button
							>
						</div>{:else}<p class="empty">No walls yet. Use the Walls tool to draw one.</p>{/each}
				</section>{/if}
			{#if active === 'tokens'}<section aria-label="Tokens">
					<h2>Tokens</h2>
					<p class="hint">Drag a token onto the map. Press one to add it near the center.</p>
					<label>Name (optional)<input bind:value={tokenName} placeholder="Preset name" /></label>
					<TokenPresets presets={builtin.tokens} {tokens} bind:name={tokenName} />
					<h3>On the map</h3>
					<ul class="placed" aria-label="Tokens on the map">
						{#each tokens as token (token.id)}<li>
								<button
									class="list"
									aria-pressed={selectedId === token.id}
									onclick={() => centerToken(token.id)}
									><span class="token-name">{token.name}</span>{#if token.conditions?.length}<small
											>{token.conditions.join(', ')}</small
										>{/if}{#if token.hidden}<small>hidden</small>{/if}</button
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
					<div class="pair">
						<label>Search<input bind:value={search} oninput={() => void loadAssets()} /></label><label
							>Kind<select bind:value={kind} onchange={() => void loadAssets()}
								><option value="">All kinds</option><option value="map">Maps</option><option value="token"
									>Tokens</option
								><option value="effect">Spell effects</option><option value="prop">Props</option></select
							></label
						>
					</div>
					<label class="check"><input type="checkbox" bind:checked={favoritesOnly} /> Favorites only</label>
					{#each filterAssets(assets, search, kind, favoritesOnly) as asset (asset.id)}<div class="asset">
							<img src={asset.image_url} alt="" />
							<div>
								<b>{asset.name}</b><small>{asset.kind} · {asset.visibility}</small>
								<div class="actions">
									<button onclick={() => use(asset)}>{asset.kind === 'map' ? 'Use map' : 'Place'}</button
									><button onclick={() => void favorite(asset)}
										>{asset.favorite ? 'Unfavorite' : 'Favorite'}</button
									>{#if asset.can_delete}<button onclick={() => void removeAsset(asset)}>Remove</button>{/if}
								</div>
							</div>
						</div>{:else}<p class="empty">No assets match.</p>{/each}
					<h3>Upload</h3>
					<div class="pair">
						<label>Name<input bind:value={uploadName} /></label><label
							>Kind<select bind:value={uploadKind}
								><option value="map">Map</option><option value="token">Token</option><option value="effect"
									>Spell effect</option
								><option value="prop">Prop</option></select
							></label
						>
					</div>
					<label
						>Image<input
							type="file"
							accept="image/png,image/jpeg,image/webp"
							onchange={(e) => (file = e.currentTarget.files?.[0] ?? null)}
						/></label
					><label class="check"><input type="checkbox" bind:checked={privateUpload} /> Private to me</label
					><button class="primary" onclick={() => void upload()}
						><Plus size={16} aria-hidden="true" /> Upload</button
					>
					<h3>Placed</h3>
					{#each placements as item (item.id)}<div class="row">
							<button
								class="list"
								aria-pressed={selectedPlacementId === item.id}
								onclick={() => (selectedPlacementId = item.id)}>{item.kind}</button
							><button
								class="icon"
								aria-label="Remove placement"
								data-tip="Remove"
								onclick={() => send('asset.remove', { id: item.id })}
								><Trash2 size={16} aria-hidden="true" /></button
							>
						</div>{:else}<p class="empty">Nothing placed yet.</p>{/each}{#if selectedPlacement}<label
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
			{#if active === 'map'}<section class="map" aria-label="Map">
					<h2>Map</h2>
					<p class="hint">Pick a map, upload one, or drop an image on the table.</p>
					<div class="thumbs" role="group" aria-label="Maps">
						{#each builtin.maps as item (item.id)}<button
								class="thumb"
								aria-label="Choose {item.name}"
								aria-pressed={mapURL === item.image_url}
								onclick={() => {
									pickBuiltin(item);
									void previewMap();
								}}><img src={item.thumb_url} alt="" /><span>{item.name}</span></button
							>{/each}<button class="thumb upload" disabled={uploading} onclick={() => mapFile?.click()}
							><Upload size={18} aria-hidden="true" />{uploading ? 'Uploading…' : 'Upload map'}</button
						>
					</div>
					<input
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
					/>
					<label
						><span class="with-icon"><Link size={14} aria-hidden="true" />Map URL</span><input
							bind:value={mapURL}
							oninput={() => {
								mapAsset = null;
								gridOffsetX = 0;
								gridOffsetY = 0;
								void previewMap();
							}}
						/></label
					>
					<div class="pair">
						<label
							>Grid size<input
								type="number"
								min="1"
								bind:value={grid}
								oninput={() => void previewMap()}
							/></label
						><label
							>Feet per grid square<input
								type="number"
								min="0.01"
								step="0.01"
								bind:value={feetPerGrid}
								oninput={() => (feetDirty = true)}
							/></label
						>
					</div>
					<button disabled={!previewData || previewData.url !== mapURL} onclick={() => (aligning = 'new')}
						>Align grid</button
					>
					{#if map}<h3>Current map</h3>
						<label class="check"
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
						>
						<div class="pair">
							<label
								>Grid spacing (px)<input
									type="number"
									min="1"
									step="1"
									value={map.grid || 70}
									onchange={(e) => send('map.settings', { grid: e.currentTarget.valueAsNumber })}
								/></label
							><button onclick={() => (aligning = 'live')}>Align grid</button>
						</div>{/if}
					<a class="credits" href="/credits" target="_blank" rel="noopener">Art credits and licenses</a>
					<div class="footer">
						{#if showConfirm}<div class="confirm" role="alertdialog" aria-label="Confirm map change">
								<p>Changing the map clears fog, walls, explored areas, and drawings. Tokens stay.</p>
								<div class="actions">
									<button
										onclick={() => {
											showConfirm = false;
										}}>Cancel</button
									><button class="danger" onclick={applyMap}>Change map</button>
								</div>
							</div>{:else}<button class="primary" onclick={applyMap}>Apply map</button>{/if}
					</div>
				</section>{/if}
		</TablePanel>{/if}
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
	}
	.rail > :global(*) {
		pointer-events: auto;
	}
	section {
		display: grid;
		gap: var(--space-2);
	}
	h2 + h3 {
		margin-block-start: 0;
	}
	.hint,
	.empty {
		margin: 0;
		color: var(--ink-muted);
	}
	.rail button {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-width: var(--table-control-size);
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border: 1px solid transparent;
		border-radius: var(--radius-md);
		background: var(--control);
		color: var(--ink);
		cursor: pointer;
	}
	@media (hover: hover) {
		.rail button:hover:not(:disabled) {
			background: var(--control-active);
		}
	}
	.rail button:disabled {
		cursor: not-allowed;
		opacity: 0.5;
	}
	.rail button[aria-pressed='true'] {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
	}
	.rail button.primary {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
		font-weight: var(--weight-medium);
	}
	@media (hover: hover) {
		.rail button.primary:hover:not(:disabled) {
			background: var(--accent-hover);
		}
	}
	.rail button.danger {
		border-color: var(--danger);
		background: var(--danger);
		color: var(--on-accent);
		font-weight: var(--weight-medium);
	}
	.rail button.icon {
		flex: none;
		padding: 0;
		border-color: transparent;
		background: transparent;
		color: var(--ink-muted);
	}
	@media (hover: hover) {
		.rail button.icon:hover {
			color: var(--ink);
		}
	}
	.row {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	.row .list {
		flex: 1;
		min-width: 0;
	}
	span.list {
		padding-inline: var(--space-2);
	}
	.list {
		justify-content: flex-start !important;
	}
	.hint {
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
	.rail label {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.rail input:not([type='checkbox']),
	.rail select {
		min-height: var(--table-control-size);
		min-width: 0;
		padding: 0 var(--space-2);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-md);
		background: var(--bg);
		color: var(--ink);
		font: var(--text-sm) var(--font);
	}
	.rail input[type='file'] {
		padding: var(--space-1);
	}
	.rail label.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		color: var(--ink);
		font-size: var(--text-sm);
	}
	.check input {
		accent-color: var(--accent);
	}
	.pair {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		align-items: end;
		gap: var(--space-2);
	}
	.with-icon {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	.hidden {
		display: none;
	}
	.thumbs {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-1);
	}
	.rail .thumb {
		display: grid;
		align-content: start;
		gap: var(--space-1);
		padding: var(--space-1);
		overflow: hidden;
		font-size: var(--text-xs);
	}
	.thumb img {
		width: 100%;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		border-radius: var(--radius-sm);
	}
	.thumb span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rail .thumb[aria-pressed='true'] {
		outline: 2px solid var(--accent);
		outline-offset: 1px;
	}
	.credits {
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.rail .upload {
		display: flex;
		flex-direction: column;
		padding: var(--space-1);
		border: 1px dashed var(--line-strong);
		background: transparent;
		color: var(--ink-muted);
		font-size: var(--text-xs);
		text-align: center;
	}
	/* The apply button stays in view while the settings scroll. */
	.footer {
		position: sticky;
		bottom: calc(-1 * var(--space-3));
		display: grid;
		margin: 0 calc(-1 * var(--space-3)) calc(-1 * var(--space-3));
		padding: var(--space-2) var(--space-3) var(--space-3);
		border-top: 1px solid var(--line);
		background: var(--surface-table-raised);
	}
	.confirm {
		display: grid;
		gap: var(--space-2);
	}
	.confirm p {
		margin: 0;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}
	.asset {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		padding-block: var(--space-2);
		border-top: 1px solid var(--line);
	}
	.asset img {
		flex: none;
		width: 3.5rem;
		height: 3.5rem;
		object-fit: contain;
	}
	.asset > div {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.asset small {
		color: var(--ink-muted);
	}
	.asset .actions button {
		min-height: 2rem;
		font-size: var(--text-xs);
	}
</style>
