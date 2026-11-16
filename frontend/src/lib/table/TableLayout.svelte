<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';

	// The table page owns placement. Each panel renders into one named region.
	// The map fills the back layer. The overlay layer holds the dice.
	type Region = Snippet | undefined;
	let {
		map,
		overlay,
		topLeft,
		topCenter,
		topRight,
		rail,
		side,
		bottomLeft,
		bottomRight,
		bottomBar,
		popovers,
		onmapdown
	}: {
		map: Snippet;
		overlay?: Region;
		topLeft?: Region;
		topCenter?: Region;
		topRight?: Region;
		rail?: Region;
		side?: Region;
		bottomLeft?: Region;
		bottomRight?: Region;
		/** The phone bottom bar. Desktop hides the region. */
		bottomBar?: Region;
		/** Fixed popovers, such as the selection bar. They render last, inside the landmark. */
		popovers?: Region;
		/** A pointer went down on the map, not on a panel. */
		onmapdown?: () => void;
	} = $props();

	// Capture, so the map's own handlers cannot hide the event.
	const mapDown: Attachment<HTMLElement> = (el) => {
		const down = () => onmapdown?.();
		el.addEventListener('pointerdown', down, true);
		return () => el.removeEventListener('pointerdown', down, true);
	};
</script>

<main class="table">
	<div class="layer map" {@attach mapDown}>{@render map()}</div>
	{#if topLeft}<div class="region top-left">{@render topLeft()}</div>{/if}
	{#if topCenter}<div class="region top-center">{@render topCenter()}</div>{/if}
	{#if rail}<div class="region rail">{@render rail()}</div>{/if}
	{#if topRight}<div class="region top-right">{@render topRight()}</div>{/if}
	{#if side}<div class="region side">{@render side()}</div>{/if}
	{#if bottomLeft}<div class="region bottom-left">{@render bottomLeft()}</div>{/if}
	{#if bottomRight}<div class="region bottom-right">{@render bottomRight()}</div>{/if}
	{#if bottomBar}<div class="region bottom-bar">{@render bottomBar()}</div>{/if}
	{#if overlay}<div class="layer overlay">{@render overlay()}</div>{/if}
	{@render popovers?.()}
</main>

<style>
	.table {
		position: fixed;
		/* The phone bar pads the bottom inset itself. */
		inset: var(--safe-top) var(--safe-right) 0 var(--safe-left);
		display: grid;
		grid-template:
			'tl tc tr' auto
			'rail rail side' minmax(0, 1fr)
			'bl . br' auto
			/ auto minmax(0, 1fr) auto;
		gap: var(--gutter);
		padding: var(--gutter);
		overflow: hidden;
		background: var(--surface-table);
		color: var(--table-ink);
		font: var(--text-sm) var(--font);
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
	/* An open DM panel and the dice tray cover other regions.
	   The rail spans the center column, so an open panel does not widen the left column. */
	.rail {
		grid-area: rail;
		z-index: var(--z-popover);
		align-items: start;
	}
	.rail > :global(*) {
		pointer-events: none;
	}
	/* Tool options and toasts span two rows, so tall options do not push the rail down. */
	.top-center {
		grid-area: 1 / 2 / 3 / 3;
		align-items: center;
		z-index: var(--z-toast);
	}
	.top-right {
		grid-area: tr;
		align-items: end;
	}
	.side {
		grid-area: side;
		align-items: end;
	}
	.bottom-left {
		grid-area: bl;
		z-index: var(--z-popover);
		justify-content: end;
		align-items: start;
	}
	.bottom-right {
		grid-area: br;
		justify-content: end;
		align-items: end;
	}
	.bottom-bar {
		display: none;
	}
	/* Phones: the header, the turn strip, tool options, the map, one sheet, then the bottom bar.
	   The rail, side, and dice regions share the sheet cell. Only one of them holds a sheet. */
	@media (max-width: 600px) {
		.table {
			grid-template:
				'tl tl tl' auto
				'tr tr tr' auto
				'tc tc tc' auto
				'. . br' minmax(0, 1fr)
				'side side side' auto
				'bar bar bar' auto
				/ auto minmax(0, 1fr) auto;
			padding-bottom: calc(var(--gutter) + var(--safe-bottom));
		}
		.top-left,
		.top-right {
			align-items: stretch;
		}
		.top-center {
			grid-area: tc;
		}
		.rail,
		.side,
		.bottom-left {
			grid-area: side;
			align-items: stretch;
		}
		.bottom-bar {
			grid-area: bar;
			display: flex;
		}
	}
</style>
