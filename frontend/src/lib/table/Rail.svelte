<script lang="ts">
	import { Link, Trash2, Upload } from '@lucide/svelte';
	import AssetTiles from './AssetTiles.svelte';
	import Scenes from './Scenes.svelte';
	import TablePanel from './TablePanel.svelte';
	import { toast, undoTime } from './toast.svelte';
	import GridAlign from './GridAlign.svelte';
	import TokenPresets from './TokenPresets.svelte';
	import type { GridFit } from './gridAlign';
	import { fogLabel, type Fog, type MapData, type Token } from './state';
	import type { LibraryAsset } from './assets';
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
		exploration?: number;
		centerToken: (id: string) => void;
		selectedId: string | null;
		drawings?: number;
		active: string | null;
	} = $props();
	let mapURL = $state(''),
		mapAsset = $state<{ id: string; url: string; walls: number } | null>(null),
		noWalls = $state(false),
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
	let previewData = $state.raw<{ url: string; width: number; height: number } | null>(null);
	let previewRequest: {
		url: string;
		promise: Promise<{ url: string; width: number; height: number } | null>;
	} | null = null;
	const tabs = { tokens: 'Tokens', props: 'Props', map: 'Map', scenes: 'Scenes', shapes: 'Shapes' };
	// Props and spell effects share the Props panel. The open tab is the upload kind.
	let propAssets = $state.raw<LibraryAsset[]>([]),
		propKind = $state<'prop' | 'effect'>('prop'),
		propQuery = $state('');
	function selectPropKind(kind: 'prop' | 'effect') {
		if (kind === propKind) return;
		propKind = kind;
		propQuery = '';
	}
	let rail = $state<HTMLElement>();
	let assetFile = $state<HTMLInputElement>();
	// The kind the hidden file input uploads. Set by the Upload tile before it opens the picker.
	let fileKind: 'token' | 'prop' | 'effect' = 'prop';
	let maps = $state<LibraryAsset[]>([]),
		mapQuery = $state(''),
		linkOpen = $state(false),
		// Over 200 maps, the search asks the server. Below, the tiles filter the loaded list.
		serverSearch = $state(false),
		deleting = $state<string[]>([]);
	const deleteTimers: Record<string, ReturnType<typeof setTimeout>> = {};
	$effect(() => {
		if (active === 'tokens') void loadBuiltin(campaign);
	});
	$effect(() => {
		if (active === 'map') void loadMaps();
	});
	$effect(() => {
		const q = mapQuery;
		if (!serverSearch) return;
		const timer = setTimeout(() => void loadMaps(q), 250);
		return () => clearTimeout(timer);
	});
	// The first builtin map is the starting pick.
	$effect(() => {
		const first = maps.find((a) => a.visibility === 'builtin');
		if (!mapURL && first) pickAsset(first);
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
			const asset = mapAsset?.url === mapURL ? mapAsset : null;
			const wallCount = asset && !noWalls ? asset.walls : 0;
			sendConfirmed(
				'map.set',
				{
					url: mapURL,
					...(asset ? { asset_id: asset.id } : {}),
					...(asset && noWalls ? { importWalls: false } : {}),
					width: dimensions.width,
					height: dimensions.height,
					grid: Number(grid),
					gridOffsetX,
					gridOffsetY,
					feetPerGrid: Number(feetPerGrid)
				},
				wallCount ? `Map set with ${wallCount} walls` : 'Map set'
			);
			window.dispatchEvent(new Event('table-map-preview-clear'));
			showConfirm = false;
			feetDirty = false;
		} catch {
			toast('Map settings are invalid', 'error');
		}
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
	// shortcut: the tiles filter the full list. Add server search, as maps do, if a campaign passes 200 props.
	async function loadProps() {
		const kind = propKind;
		const r = await fetch(`/api/campaigns/${campaign}/assets?kind=${kind}`);
		if (!r.ok) {
			toast(await errorText(r, 'Props could not load'), 'error');
			return;
		}
		const list = (await r.json()).assets ?? [];
		// A response for a tab the DM already left must not fill the open tab.
		if (kind === propKind) propAssets = list;
	}
	$effect(() => {
		if (active === 'props') void loadProps();
	});
	const reload = (asset: LibraryAsset) =>
		asset.kind === 'map' ? loadMaps(serverSearch ? mapQuery : '') : loadProps();
	async function loadMaps(name = '') {
		const r = await fetch(`/api/campaigns/${campaign}/assets?kind=map&name=${encodeURIComponent(name)}`);
		if (!r.ok) {
			toast(await errorText(r, 'Maps could not load'), 'error');
			return;
		}
		maps = (await r.json()).assets ?? [];
		if (!name) serverSearch = maps.length > 200;
	}
	async function patchAsset(asset: LibraryAsset, body: object, done: string, failed: string) {
		const r = await fetch(`/api/assets/${asset.id}`, {
			method: 'PATCH',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(body)
		});
		if (!r.ok) toast(await errorText(r, failed), 'error');
		else toast(done);
		await reload(asset);
	}
	const renameAsset = (asset: LibraryAsset, name: string) =>
		patchAsset(asset, { name }, `${name} renamed`, 'Could not rename');
	const setVisibility = (asset: LibraryAsset, visibility: 'shared' | 'private') =>
		patchAsset(
			asset,
			{ visibility },
			visibility === 'private' ? `${asset.name} is private` : `${asset.name} is shared`,
			'Could not change who sees it'
		);
	// The delete waits for the Undo toast to expire. Leaving the page sends it at once.
	async function sendDelete(id: string, keepalive = false) {
		delete deleteTimers[id];
		const r = await fetch(`/api/assets/${id}?campaign=${campaign}`, { method: 'DELETE', keepalive });
		if (!r.ok && !keepalive) toast(await errorText(r, 'Map could not be deleted'), 'error');
		deleting = deleting.filter((d) => d !== id);
		if (!keepalive) await loadMaps(serverSearch ? mapQuery : '');
	}
	function deleteMap(asset: LibraryAsset) {
		deleting = [...deleting, asset.id];
		deleteTimers[asset.id] = setTimeout(() => void sendDelete(asset.id), undoTime);
		toast(`${asset.name} deleted`, 'info', {
			label: 'Undo',
			run: () => {
				clearTimeout(deleteTimers[asset.id]);
				delete deleteTimers[asset.id];
				deleting = deleting.filter((d) => d !== asset.id);
			}
		});
	}
	// One upload path for maps, tokens, props, and effects. The name comes from the file name.
	async function uploadFile(picked: File, kind: LibraryAsset['kind']) {
		uploading = true;
		try {
			const form = new FormData();
			form.set('file', picked);
			form.set('name', picked.name.replace(/\.[^.]+$/, '').slice(0, 120) || kind);
			form.set('kind', kind);
			form.set('visibility', 'shared');
			const r = await fetch(`/api/campaigns/${campaign}/assets`, { method: 'POST', body: form });
			if (r.ok) return await r.json();
			toast(await errorText(r, 'Upload failed'), 'error');
			return null;
		} finally {
			uploading = false;
		}
	}
	async function uploadAsset(picked: File, kind: 'token' | 'prop' | 'effect') {
		const created = await uploadFile(picked, kind);
		if (!created) return;
		toast(`${created.name} uploaded`);
		if (kind === 'token') await loadBuiltin(campaign, true);
		else await loadProps();
	}
	// A new map image starts with the grid at offset 0.
	function pickMap(url: string, asset: { id: string; url: string; walls: number } | null = null) {
		mapURL = url;
		mapAsset = asset;
		noWalls = false;
		gridOffsetX = 0;
		gridOffsetY = 0;
	}
	// A builtin map carries its own grid. The art draws 5 ft squares.
	function pickAsset(asset: LibraryAsset) {
		pickMap(asset.image_url, { id: asset.id, url: asset.image_url, walls: asset.walls });
		if (asset.grid_size) {
			grid = asset.grid_size;
			gridOffsetX = asset.grid_offset_x;
			gridOffsetY = asset.grid_offset_y;
			feetPerGrid = 5;
			feetDirty = true;
		}
	}
	async function uploadMap(picked: File) {
		const created = await uploadFile(picked, 'map');
		if (!created) return;
		const url = `/api/assets/${created.id}/image?campaign=${campaign}`;
		pickMap(url, { id: created.id, url, walls: created.walls });
		// A Universal VTT file sets its own grid, so it skips the grid alignment.
		if (created.grid_size) grid = created.grid_size;
		active = 'map';
		void loadMaps();
		if (await previewMap()) {
			if (!created.grid_size) aligning = 'new';
		} else toast('The uploaded image could not be read', 'error');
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
	async function favorite(asset: LibraryAsset) {
		const r = await fetch(`/api/assets/${asset.id}/favorite`, { method: asset.favorite ? 'DELETE' : 'PUT' });
		if (!r.ok) toast(await errorText(r, 'Favorite could not change'), 'error');
		await reload(asset);
	}
	async function removeAsset(asset: LibraryAsset) {
		const r = await fetch(`/api/assets/${asset.id}?campaign=${campaign}`, { method: 'DELETE' });
		if (!r.ok) {
			toast(await errorText(r, 'Asset could not be removed'), 'error');
			return;
		}
		toast(`${asset.name} deleted`);
		await loadProps();
	}
	function openFile(kind: typeof fileKind) {
		fileKind = kind;
		assetFile?.click();
	}
</script>

<aside bind:this={rail} class="rail" aria-label="Dungeon master panels" hidden={!active}>
	{#if active}<TablePanel
			label={tabs[active as keyof typeof tabs] ?? active}
			id="panel-{active}"
			close={() => (active = null)}
		>
			<!-- Phones switch DM panels here. Desktop uses the tool bar buttons. -->
			<div class="tabs" role="group" aria-label="DM panels">
				{#each Object.entries(tabs) as [id, name] (id)}
					<button type="button" aria-pressed={active === id} onclick={() => (active = id)}>{name}</button>
				{/each}
			</div>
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
				</section>{/if}
			{#if active === 'tokens'}<section aria-label="Tokens">
					<h2>Tokens</h2>
					<p class="hint">Drag a token onto the map. Press one to add it near the center.</p>
					<label>Name (optional)<input bind:value={tokenName} placeholder="Preset name" /></label>
					<TokenPresets presets={builtin.tokens} {tokens} bind:name={tokenName}>
						{#snippet first()}<button class="upload" disabled={uploading} onclick={() => openFile('token')}
								><Upload size={18} aria-hidden="true" />{uploading ? 'Uploading…' : 'Upload token'}</button
							>{/snippet}
					</TokenPresets>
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
				</section>{/if}
			{#if active === 'props'}<section aria-label="Props">
					<h2>Props</h2>
					<div
						class="kinds"
						role="tablist"
						aria-label="Prop kind"
						tabindex="-1"
						onkeydown={(e) => {
							if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
							e.preventDefault();
							selectPropKind(propKind === 'prop' ? 'effect' : 'prop');
							e.currentTarget.querySelector<HTMLElement>(`#kind-${propKind}`)?.focus();
						}}
					>
						{#each [['prop', 'Props'], ['effect', 'Effects']] as const as [id, name] (id)}<button
								type="button"
								role="tab"
								id="kind-{id}"
								aria-selected={propKind === id}
								aria-controls="kind-panel"
								tabindex={propKind === id ? 0 : -1}
								onclick={() => selectPropKind(id)}>{name}</button
							>{/each}
					</div>
					<div id="kind-panel" class="kind-panel" role="tabpanel" aria-labelledby="kind-{propKind}">
						<p class="hint">
							Drag {propKind === 'prop' ? 'a prop' : 'an effect'} onto the map. Press one to add it near the center.
							Drop an image here to upload it.
						</p>
						<AssetTiles
							assets={propAssets}
							label={propKind === 'prop' ? 'props' : 'effects'}
							place
							defaultSize={propKind === 'effect' ? 8 : 1}
							bind:query={propQuery}
							{favorite}
							rename={(asset, name) => void renameAsset(asset, name)}
							remove={(asset) => void removeAsset(asset)}
							setVisibility={(asset, visibility) => void setVisibility(asset, visibility)}
						>
							{#snippet first()}<button class="upload" disabled={uploading} onclick={() => openFile(propKind)}
									><Upload size={18} aria-hidden="true" />{uploading
										? 'Uploading…'
										: `Upload ${propKind === 'prop' ? 'prop' : 'effect'}`}</button
								>{/snippet}
						</AssetTiles>
					</div>
				</section>{/if}
			{#if active === 'map'}<section class="map" aria-label="Map">
					<h2>Map</h2>
					<p class="hint">Pick a map, or drop an image or a .dd2vtt file on the table.</p>
					<AssetTiles
						assets={maps.filter((a) => !deleting.includes(a.id))}
						label="maps"
						selected={mapAsset?.url === mapURL ? mapAsset.id : null}
						bind:query={mapQuery}
						pick={(asset) => {
							pickAsset(asset);
							void previewMap();
						}}
						{favorite}
						rename={(asset, name) => void renameAsset(asset, name)}
						remove={deleteMap}
						pickWithoutWalls={(asset) => {
							pickAsset(asset);
							noWalls = true;
							void applyMap();
						}}
					>
						{#snippet first()}<button class="upload" disabled={uploading} onclick={() => mapFile?.click()}
								><Upload size={18} aria-hidden="true" />{uploading ? 'Uploading…' : 'Upload map'}</button
							>{/snippet}
					</AssetTiles>
					<input
						bind:this={mapFile}
						class="hidden"
						type="file"
						accept="image/png,image/jpeg,image/webp,.dd2vtt,.uvtt"
						aria-label="Map image file"
						onchange={(e) => {
							const picked = e.currentTarget.files?.[0];
							e.currentTarget.value = '';
							if (picked) void uploadMap(picked);
						}}
					/>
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
						{#if linkOpen && !showConfirm}<label
								>Map URL<input
									bind:value={mapURL}
									{@attach (el) => el.focus()}
									oninput={() => {
										mapAsset = null;
										gridOffsetX = 0;
										gridOffsetY = 0;
										void previewMap();
									}}
								/></label
							>{/if}
						{#if showConfirm}<div class="confirm" role="alertdialog" aria-label="Confirm map change">
								<p>Changing the map clears fog, walls, explored areas, and drawings. Tokens stay.</p>
								<div class="actions">
									<button
										onclick={() => {
											showConfirm = false;
										}}>Cancel</button
									><button class="danger" onclick={applyMap}>Change map</button>
								</div>
							</div>{:else}<div class="apply">
								<button
									class="icon"
									aria-label="Link"
									aria-expanded={linkOpen}
									data-tip="Map from a link"
									onclick={() => (linkOpen = !linkOpen)}><Link size={18} aria-hidden="true" /></button
								><button class="primary" onclick={applyMap}>Apply map</button>
							</div>{/if}
					</div>
				</section>{/if}
			<input
				bind:this={assetFile}
				class="hidden"
				type="file"
				accept="image/png,image/jpeg,image/webp"
				aria-label="Asset image file"
				onchange={(e) => {
					const picked = e.currentTarget.files?.[0];
					e.currentTarget.value = '';
					if (picked) void uploadAsset(picked, fileKind);
				}}
			/>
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
	onpagehide={() => Object.keys(deleteTimers).forEach((id) => void sendDelete(id, true))}
	ondragover={(e) => {
		if (e.dataTransfer?.types.includes('Files')) e.preventDefault();
	}}
	ondrop={(e) => {
		const dropped = e.dataTransfer?.files[0];
		if (!dropped || !(dropped.type.startsWith('image/') || /\.(dd2vtt|uvtt)$/i.test(dropped.name))) return;
		e.preventDefault();
		// An image dropped on the open Props or Tokens panel goes into it. Anywhere else, it is a map.
		const panelKind = active === 'props' ? propKind : active === 'tokens' ? 'token' : null;
		if (panelKind && dropped.type.startsWith('image/') && rail?.contains(e.target as Node))
			void uploadAsset(dropped, panelKind);
		else void uploadMap(dropped);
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
	.tabs {
		display: none;
	}
	/* Sticky under the close button, like a panel title. */
	@media (max-width: 600px) {
		.tabs {
			position: sticky;
			top: calc(-1 * var(--space-3));
			z-index: var(--z-panel);
			display: flex;
			gap: var(--space-1);
			margin: calc(-1 * var(--space-3)) calc(-1 * var(--space-3)) var(--space-2);
			padding: var(--space-1) calc(var(--tap) + var(--space-2)) var(--space-2) var(--space-2);
			background: var(--table-panel);
		}
		.rail .tabs button {
			flex: 1 1 0;
			min-width: 0;
			padding: 0;
			background: none;
			color: var(--ink-muted);
			font-size: var(--text-xs);
		}
		.rail .tabs button[aria-pressed='true'] {
			background: var(--control-active);
			color: var(--ink);
		}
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
	.rail input {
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
	.pair {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		align-items: end;
		gap: var(--space-2);
	}
	.hidden {
		display: none;
	}
	.credits {
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.rail .upload {
		display: flex;
		flex-direction: column;
		block-size: 100%;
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
	.apply {
		display: flex;
		gap: var(--space-1);
	}
	.apply .primary {
		flex: 1;
	}
	.footer {
		gap: var(--space-2);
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
	.kinds {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-1);
	}
	.rail .kinds button {
		background: none;
		color: var(--ink-muted);
	}
	.rail .kinds button[aria-selected='true'] {
		border-color: var(--accent);
		background: var(--control-active);
		color: var(--ink);
		font-weight: var(--weight-medium);
	}
	.kind-panel {
		display: grid;
		gap: var(--space-2);
	}
</style>
