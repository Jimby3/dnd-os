<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Ellipsis, Star } from '@lucide/svelte';
	import { filterAssets, sortAssets, type LibraryAsset } from './assets';

	// A searchable tile grid of library assets. A tile menu opens on right-click,
	// Shift+F10, a long press, or the "..." button. It follows the ItemMenu pattern.
	// With `place`, a mouse or pen drags a tile onto the map, and a press adds it near
	// the view center. The drag follows the TokenPresets pattern.
	let {
		assets,
		label,
		selected = null,
		query = $bindable(''),
		place = false,
		defaultSize = 1,
		pick,
		favorite,
		rename,
		remove,
		setVisibility,
		pickWithoutWalls,
		first
	}: {
		assets: LibraryAsset[];
		/** The kind in plural, for example "maps". */
		label: string;
		selected?: string | null;
		query?: string;
		/** Tiles place the asset on the map through `table-asset-*` window events. */
		place?: boolean;
		/** The size in squares of a placed asset. */
		defaultSize?: number;
		pick?: (asset: LibraryAsset) => void;
		favorite: (asset: LibraryAsset) => void;
		rename: (asset: LibraryAsset, name: string) => void;
		remove: (asset: LibraryAsset) => void;
		/** Shown in the tile menu of an asset the viewer owns. */
		setVisibility?: (asset: LibraryAsset, visibility: 'shared' | 'private') => void;
		/** Shown in the tile menu of an asset with walls. */
		pickWithoutWalls?: (asset: LibraryAsset) => void;
		/** A tile before the assets, for example "Upload". */
		first?: Snippet;
	} = $props();
	let shown = $derived(sortAssets(filterAssets(assets, query, '')));
	let menu = $state<{ asset: LibraryAsset; x: number; y: number; opener: HTMLElement } | null>(null);
	// The menu's asset outlives `menu`, so a handler can use it after it closes the menu.
	let target = $state<LibraryAsset | null>(null);
	let view = $state<'main' | 'rename'>('main');
	let name = $state('');
	let box = $state<HTMLElement>();
	let width = $state(0);
	let height = $state(0);
	let left = $derived(menu ? Math.max(8, menu.x + width > innerWidth - 8 ? menu.x - width : menu.x) : 0);
	let top = $derived(
		menu ? Math.max(8, menu.y + height > innerHeight - 8 ? innerHeight - 8 - height : menu.y) : 0
	);
	// A touch held still for 500 ms opens the menu. The click after it does not pick.
	let press: { x: number; y: number; timer: ReturnType<typeof setTimeout> } | null = null;
	let skipClick = false;
	// Pointer state of one mouse or pen press on a placeable tile. Only `ghost` drives the template.
	let drag: { id: number; x: number; y: number; asset: LibraryAsset } | null = null;
	let ghost = $state<{ x: number; y: number; image: string } | null>(null);
	let status = $state('');
	// The canvas calls preventDefault when it places the asset.
	function ask(
		type: 'table-asset-add' | 'table-asset-drop',
		detail: { asset: LibraryAsset; x?: number; y?: number }
	) {
		const event = new CustomEvent(type, { detail: { ...detail, size: defaultSize }, cancelable: true });
		if (!window.dispatchEvent(event)) status = `${detail.asset.name} placed`;
	}
	function endDrag(drop: boolean) {
		if (ghost && drag && drop) ask('table-asset-drop', { asset: drag.asset, x: ghost.x, y: ghost.y });
		if (ghost) {
			window.dispatchEvent(new CustomEvent('table-asset-drag', { detail: null }));
			skipClick = true;
		}
		drag = null;
		ghost = null;
	}

	function open(asset: LibraryAsset, x: number, y: number, opener: HTMLElement) {
		view = 'main';
		target = asset;
		menu = { asset, x, y, opener };
	}
	function close(restore: boolean) {
		if (restore) menu?.opener.focus();
		menu = null;
	}
	// The panel's backdrop filter would anchor a fixed menu. The body anchors it to the viewport.
	const toBody = (node: HTMLElement) => {
		document.body.append(node);
		return () => node.remove();
	};
	function cancelPress() {
		if (press) clearTimeout(press.timer);
		press = null;
	}
	$effect(() => {
		void view;
		box?.querySelector<HTMLElement>('input, [role="menuitem"]')?.focus();
	});
	function keys(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			if (view === 'main') close(true);
			else view = 'main';
			return;
		}
		if (e.key === 'Tab' && view === 'main') {
			close(false);
			return;
		}
		if (e.target instanceof HTMLInputElement) return;
		const list = [...(box?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])],
			at = list.indexOf(document.activeElement as HTMLElement);
		let next = -1;
		if (e.key === 'ArrowDown') next = (at + 1) % list.length;
		else if (e.key === 'ArrowUp') next = (at - 1 + list.length) % list.length;
		else if (e.key === 'Home') next = 0;
		else if (e.key === 'End') next = list.length - 1;
		if (next < 0 || !list.length) return;
		e.preventDefault();
		list[next].focus();
	}
</script>

<label class="search"
	><span class="sr-only">Search {label}</span><input
		type="search"
		bind:value={query}
		placeholder="Search {label}"
	/></label
>
<ul class={['tiles', place && 'place']} aria-label={label[0].toUpperCase() + label.slice(1)}>
	{#if first}<li>{@render first()}</li>{/if}
	{#each shown as asset (asset.id)}<li class="tile">
			<button
				type="button"
				class="pick"
				aria-label="{place ? 'Place' : 'Choose'} {asset.name}"
				aria-pressed={place ? undefined : selected === asset.id}
				oncontextmenu={(e) => {
					e.preventDefault();
					cancelPress();
					// Shift+F10 sends no pointer position. The menu opens at the tile.
					const r = e.currentTarget.getBoundingClientRect();
					const keyboard = e.clientX === 0 && e.clientY === 0;
					open(asset, keyboard ? r.left : e.clientX, keyboard ? r.bottom : e.clientY, e.currentTarget);
				}}
				onpointerdown={(e) => {
					if (e.pointerType !== 'touch') {
						if (!place || e.button !== 0) return;
						e.currentTarget.setPointerCapture(e.pointerId);
						drag = { id: e.pointerId, x: e.clientX, y: e.clientY, asset };
						return;
					}
					const opener = e.currentTarget;
					const { clientX: x, clientY: y } = e;
					press = {
						x,
						y,
						timer: setTimeout(() => {
							press = null;
							skipClick = true;
							open(asset, x, y, opener);
						}, 500)
					};
				}}
				onpointermove={(e) => {
					if (press && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
					if (!drag || drag.id !== e.pointerId) return;
					if (!ghost && Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 6) return;
					ghost = { x: e.clientX, y: e.clientY, image: asset.thumb_url };
					window.dispatchEvent(
						new CustomEvent('table-asset-drag', {
							detail: { x: e.clientX, y: e.clientY, size: defaultSize }
						})
					);
				}}
				onpointerup={(e) => {
					cancelPress();
					if (drag?.id === e.pointerId) endDrag(true);
				}}
				onpointercancel={() => {
					cancelPress();
					endDrag(false);
				}}
				ondragstart={(e) => e.preventDefault()}
				onclick={() => {
					if (skipClick) skipClick = false;
					else if (place) ask('table-asset-add', { asset });
					else pick?.(asset);
				}}
				><img src={asset.thumb_url} alt="" draggable="false" /><span>{asset.name}</span
				>{#if asset.walls}<small>{asset.walls} walls</small>{/if}</button
			>
			<button
				type="button"
				class="corner star"
				aria-label="Favorite {asset.name}"
				aria-pressed={asset.favorite}
				data-tip={asset.favorite ? 'Unfavorite' : 'Favorite'}
				onclick={() => favorite(asset)}
				><Star size={14} fill={asset.favorite ? 'currentColor' : 'none'} aria-hidden="true" /></button
			>
			<button
				type="button"
				class="corner more"
				aria-label="More for {asset.name}"
				aria-haspopup="menu"
				aria-expanded={menu?.asset.id === asset.id}
				data-tip="More"
				onclick={(e) => {
					const r = e.currentTarget.getBoundingClientRect();
					open(asset, r.left, r.bottom, e.currentTarget);
				}}><Ellipsis size={14} aria-hidden="true" /></button
			>
		</li>{:else}<li class="empty">No {label} match.</li>{/each}
</ul>

{#if menu && target}
	{@const asset = target}
	<div
		bind:this={box}
		bind:offsetWidth={width}
		bind:offsetHeight={height}
		class="menu"
		role={view === 'rename' ? 'dialog' : 'menu'}
		tabindex="-1"
		aria-label={view === 'rename' ? `Rename ${asset.name}` : asset.name}
		style:left="{left}px"
		style:top="{top}px"
		onkeydown={keys}
		{@attach toBody}
	>
		{#if view === 'main'}
			<p class="title" role="presentation">{asset.name}</p>
			{#if pickWithoutWalls && asset.walls}<button
					type="button"
					role="menuitem"
					onclick={() => {
						close(true);
						pickWithoutWalls(asset);
					}}>Load without walls</button
				>{/if}
			<button
				type="button"
				role="menuitem"
				onclick={() => {
					favorite(asset);
					close(true);
				}}>{asset.favorite ? 'Unfavorite' : 'Favorite'}</button
			>
			{#if asset.can_rename}<button
					type="button"
					role="menuitem"
					onclick={() => {
						name = asset.name;
						view = 'rename';
					}}>Rename…</button
				>{/if}
			{#if setVisibility && asset.can_rename && asset.visibility !== 'builtin'}<button
					type="button"
					role="menuitem"
					onclick={() => {
						close(true);
						setVisibility(asset, asset.visibility === 'private' ? 'shared' : 'private');
					}}>{asset.visibility === 'private' ? 'Make shared' : 'Make private'}</button
				>{/if}
			{#if asset.can_delete}<hr />
				<button
					type="button"
					role="menuitem"
					class="danger"
					onclick={() => {
						close(false);
						remove(asset);
					}}>Delete</button
				>{/if}
		{:else}
			<form
				onsubmit={(e) => {
					e.preventDefault();
					if (name.trim() && name.trim() !== asset.name) rename(asset, name.trim());
					close(true);
				}}
			>
				<label>Name<input bind:value={name} maxlength="120" required /></label>
				<div class="row">
					<button type="button" onclick={() => (view = 'main')}>Cancel</button>
					<button type="submit" class="primary">Save</button>
				</div>
			</form>
		{/if}
	</div>
{/if}
{#if place}<p class="sr-only" role="status">{status}</p>{/if}
{#if ghost}<img
		class="ghost"
		src={ghost.image}
		alt=""
		style:translate="calc({ghost.x}px - 50%) calc({ghost.y}px - 50%)"
		{@attach toBody}
	/>{/if}
<svelte:window
	onresize={() => menu && close(false)}
	onkeydown={(e) => e.key === 'Escape' && ghost && endDrag(false)}
/>
<svelte:document
	onpointerdown={(e) => {
		if (menu && !box?.contains(e.target as Node)) close(false);
	}}
/>

<style>
	.search input {
		inline-size: 100%;
		min-block-size: var(--table-control-size);
		padding: 0 var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		font: var(--text-sm) var(--font);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* Props and effects are square art with a transparent ground. */
	.place {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
	.place .pick {
		cursor: grab;
	}
	.place .pick:active {
		cursor: grabbing;
	}
	.place .pick img {
		aspect-ratio: 1;
		object-fit: contain;
	}
	.ghost {
		position: fixed;
		inset: 0 auto auto 0;
		z-index: var(--z-chrome);
		inline-size: 3.5rem;
		block-size: 3.5rem;
		pointer-events: none;
		opacity: 0.85;
		filter: drop-shadow(var(--space-1) var(--space-1) var(--space-1) var(--table-on-accent));
	}
	.tiles > li {
		display: grid;
		min-inline-size: 0;
	}
	/* The star and the "..." button sit on the thumbnail corners. */
	.tile > * {
		grid-area: 1 / 1;
	}
	.empty {
		grid-column: 1 / -1;
		color: var(--table-ink-muted);
	}
	/* Reset the global button rule. */
	.tile button {
		margin: 0;
		border: 0;
		font: inherit;
		cursor: pointer;
	}
	.pick {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-1);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		font-size: var(--text-xs);
		text-align: start;
		-webkit-touch-callout: none;
		user-select: none;
	}
	@media (hover: hover) {
		.pick:hover {
			background: var(--table-control-active);
		}
	}
	.pick[aria-pressed='true'] {
		outline: 2px solid var(--table-accent);
		outline-offset: 1px;
	}
	.pick img {
		inline-size: 100%;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		border-radius: var(--radius-sm);
		background: var(--surface-table-raised);
		pointer-events: none;
	}
	.pick span,
	.pick small {
		overflow: hidden;
		padding-inline: var(--space-1);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pick small {
		color: var(--table-ink-muted);
		font-size: inherit;
	}
	.corner {
		display: grid;
		place-items: center;
		align-self: start;
		inline-size: 1.75rem;
		block-size: 1.75rem;
		margin: var(--space-2);
		padding: 0;
		border-radius: var(--radius-round);
		background: var(--table-panel);
		color: var(--table-ink-muted);
	}
	.star {
		justify-self: start;
	}
	.star[aria-pressed='true'] {
		color: var(--table-accent-bright);
	}
	.more {
		justify-self: end;
	}
	@media (hover: hover) {
		.corner:hover {
			color: var(--table-ink);
		}
	}
	.menu {
		position: fixed;
		z-index: var(--z-popover);
		display: grid;
		width: max-content;
		min-width: 11rem;
		max-width: min(18rem, calc(100vw - 2 * var(--gutter)));
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--surface-table-raised);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
		font: var(--text-sm) / 1.3 var(--font);
	}
	.menu:focus {
		outline: none;
	}
	.title {
		overflow: hidden;
		margin: 0;
		padding: var(--space-1) var(--space-2);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-bold);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	hr {
		width: 100%;
		margin: var(--space-1) 0;
		border: 0;
		border-top: 1px solid var(--surface-table-line);
	}
	.menu button {
		display: flex;
		align-items: center;
		min-height: var(--table-control-size);
		margin: 0;
		padding: 0 var(--space-2);
		border: 0;
		border-radius: var(--radius-sm);
		background: none;
		color: var(--table-ink);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.menu button:focus-visible {
		background: var(--table-control);
	}
	@media (hover: hover) {
		.menu button:hover {
			background: var(--table-control);
		}
	}
	.menu .danger {
		color: var(--table-danger);
	}
	form {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-1);
	}
	label {
		display: grid;
		gap: var(--space-1);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	form input {
		min-height: var(--table-control-size);
		border-color: var(--surface-table-line);
		background: var(--table-control);
		color: var(--table-ink);
	}
	.row {
		display: flex;
		justify-content: end;
		gap: var(--space-2);
	}
	.menu .row button {
		justify-content: center;
		padding: 0 var(--space-3);
		background: var(--table-control);
	}
	.menu .row .primary {
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-weight: var(--weight-bold);
	}
	@media (hover: hover) {
		.menu .row .primary:hover {
			background: var(--table-accent-bright);
		}
	}
</style>
