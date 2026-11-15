<script lang="ts">
	import { groupTokens, type LibraryAsset } from './assets';
	import { uniqueName, type Token, type TokenRequest } from './state';
	let {
		presets,
		tokens,
		name = $bindable('')
	}: {
		presets: LibraryAsset[];
		tokens: Token[];
		name?: string;
	} = $props();
	// Pointer state of one press on a tile. Only `ghost` drives the template.
	let press: { id: number; x: number; y: number; preset: LibraryAsset } | null = null;
	let ghost = $state<{ x: number; y: number; image: string } | null>(null);
	let skipClick = false;
	let status = $state('');
	const request = (preset: LibraryAsset): TokenRequest => ({
		name: uniqueName(name.trim() || preset.name, tokens),
		image: preset.thumb_url,
		asset_id: preset.id
	});
	let groups = $derived(groupTokens(presets));
	// The canvas calls preventDefault when it accepts a token.
	function ask(
		type: 'table-token-add' | 'table-token-drop',
		detail: TokenRequest & { x?: number; y?: number }
	) {
		const accepted = !window.dispatchEvent(new CustomEvent(type, { detail, cancelable: true }));
		if (accepted) {
			status = `${detail.name} added`;
			name = '';
		}
	}
	function end(drop: boolean) {
		if (ghost && press && drop) ask('table-token-drop', { ...request(press.preset), x: ghost.x, y: ghost.y });
		if (ghost) window.dispatchEvent(new CustomEvent('table-token-drag', { detail: null }));
		skipClick = !!ghost;
		press = null;
		ghost = null;
	}
	// Moves the ghost to the body, so no panel overflow or transform clips it.
	const toBody = (node: HTMLElement) => {
		document.body.append(node);
		return () => node.remove();
	};
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && ghost && end(false)} />

<ul class="presets" aria-label="Token presets">
	{#each groups as group (group.label)}<li class="group">{group.label}</li>
		{#each group.items as preset (preset.id)}<li>
				<button
					class="tile"
					title="Drag onto the map, or press to add near the view center"
					onpointerdown={(e) => {
						if (e.button !== 0) return;
						e.currentTarget.setPointerCapture(e.pointerId);
						press = { id: e.pointerId, x: e.clientX, y: e.clientY, preset };
					}}
					onpointermove={(e) => {
						if (!press || press.id !== e.pointerId) return;
						if (!ghost && Math.hypot(e.clientX - press.x, e.clientY - press.y) < 6) return;
						ghost = { x: e.clientX, y: e.clientY, image: preset.thumb_url };
						window.dispatchEvent(
							new CustomEvent('table-token-drag', { detail: { x: e.clientX, y: e.clientY } })
						);
					}}
					onpointerup={(e) => press?.id === e.pointerId && end(true)}
					onpointercancel={() => end(false)}
					ondragstart={(e) => e.preventDefault()}
					onclick={() => {
						if (skipClick) skipClick = false;
						else ask('table-token-add', request(preset));
					}}
				>
					<img src={preset.thumb_url} alt="" draggable="false" />
					<span>{preset.name}</span>
				</button>
			</li>{/each}{/each}
</ul>
<p class="sr-only" role="status">{status}</p>
{#if ghost}<img
		class="ghost"
		src={ghost.image}
		alt=""
		style:translate="calc({ghost.x}px - 50%) calc({ghost.y}px - 50%)"
		{@attach toBody}
	/>{/if}

<style>
	.presets {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(4.5rem, 1fr));
		align-items: start;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.group {
		grid-column: 1 / -1;
		margin-block-start: var(--space-1);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-medium);
	}
	.tile {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		inline-size: 100%;
		min-block-size: var(--tap);
		margin: 0;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		font: inherit;
		font-size: var(--text-xs);
		cursor: grab;
		touch-action: none;
		user-select: none;
	}
	.tile:hover {
		background: var(--table-control-active);
	}
	.tile:active {
		cursor: grabbing;
	}
	.tile:focus-visible {
		outline: 2px solid var(--table-accent-bright);
		outline-offset: 2px;
	}
	.tile img {
		inline-size: 2.5rem;
		block-size: 2.5rem;
		pointer-events: none;
	}
	.tile span {
		max-inline-size: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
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
	.sr-only {
		position: absolute;
		inline-size: 1px;
		block-size: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
