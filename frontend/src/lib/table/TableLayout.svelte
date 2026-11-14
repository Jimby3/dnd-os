<script lang="ts">
	import type { Snippet } from 'svelte';

	// The table page owns placement. Each panel renders into one named region.
	// The map fills the back layer. The overlay layer holds dice and toasts.
	type Region = Snippet | undefined;
	let {
		map,
		overlay,
		topLeft,
		topCenter,
		topRight,
		rail,
		bottomLeft,
		bottomCenter,
		bottomRight
	}: {
		map: Snippet;
		overlay?: Region;
		topLeft?: Region;
		topCenter?: Region;
		topRight?: Region;
		rail?: Region;
		bottomLeft?: Region;
		bottomCenter?: Region;
		bottomRight?: Region;
	} = $props();
</script>

<main class="table">
	<div class="layer map">{@render map()}</div>
	{#if topLeft}<div class="region top-left">{@render topLeft()}</div>{/if}
	{#if topCenter}<div class="region top-center">{@render topCenter()}</div>{/if}
	{#if rail}<div class="region rail">{@render rail()}</div>{/if}
	{#if topRight}<div class="region top-right">{@render topRight()}</div>{/if}
	{#if bottomLeft}<div class="region bottom-left">{@render bottomLeft()}</div>{/if}
	{#if bottomCenter}<div class="region bottom-center">{@render bottomCenter()}</div>{/if}
	{#if bottomRight}<div class="region bottom-right">{@render bottomRight()}</div>{/if}
	{#if overlay}<div class="layer overlay">{@render overlay()}</div>{/if}
</main>

<style>
	.table {
		position: fixed;
		inset: 0;
		display: grid;
		grid-template:
			'tl tc tr' auto
			'rail rail tr' minmax(0, 1fr)
			'bl bc br' auto
			/ auto minmax(0, 1fr) auto;
		gap: var(--gutter);
		padding: var(--gutter);
		overflow: hidden;
		background: var(--surface-table);
		color: var(--table-ink);
		font: 14px system-ui;
	}
	.layer {
		grid-area: 1 / 1 / -1 / -1;
		position: relative;
		display: grid;
		margin: calc(-1 * var(--gutter));
		min-width: 0;
		min-height: 0;
	}
	.layer > :global(*) {
		grid-area: 1 / 1;
	}
	.overlay {
		z-index: var(--z-dice);
		pointer-events: none;
	}
	.region {
		z-index: var(--z-panel);
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		min-width: 0;
		min-height: 0;
		pointer-events: none;
	}
	.region > :global(*) {
		pointer-events: auto;
	}
	.top-left {
		grid-area: tl;
		align-items: start;
	}
	/* Rail drawers and the dice tray open over other regions.
	   The rail spans the center column, so an open drawer does not widen the left column. */
	.rail {
		grid-area: rail;
		z-index: var(--z-popover);
		align-items: start;
	}
	.rail > :global(*) {
		pointer-events: none;
	}
	/* Tool options span two rows, so tall options do not push the rail down. */
	.top-center {
		grid-area: 1 / 2 / 3 / 3;
		align-items: center;
	}
	.top-right {
		grid-area: tr;
		align-items: end;
	}
	.bottom-left {
		grid-area: bl;
		z-index: var(--z-popover);
		justify-content: end;
		align-items: start;
	}
	.bottom-center {
		grid-area: bc;
		justify-content: end;
		align-items: center;
	}
	.bottom-right {
		grid-area: br;
		justify-content: end;
		align-items: end;
	}
	@media (max-width: 600px) {
		.table {
			grid-template:
				'tl tl tl' auto
				'tc tc tc' auto
				'tr tr tr' minmax(0, 1fr)
				'rail rail rail' auto
				'bc bc bc' auto
				'bl . br' auto
				/ auto minmax(0, 1fr) auto;
		}
		.top-center {
			grid-area: tc;
		}
	}
</style>
