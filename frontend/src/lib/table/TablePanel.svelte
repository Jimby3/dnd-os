<script lang="ts">
	import type { Snippet } from 'svelte';
	import { X } from '@lucide/svelte';

	// The shared shell of every table panel: ink box, scrolling body, close button.
	// The content's first h2 is the panel title. The close button sits beside it.
	let {
		label,
		id,
		hidden = false,
		close,
		children
	}: { label: string; id?: string; hidden?: boolean; close: () => void; children: Snippet } = $props();

	// Phone sheets: drag the handle down to close. The close button is the keyboard path.
	let drag = $state(0);
	let start: number | null = null;
	function release() {
		if (drag > 64) close();
		drag = 0;
		start = null;
	}
</script>

<div class="panel" {id} {hidden} style:translate={drag ? `0 ${drag}px` : undefined}>
	<div
		class="handle"
		aria-hidden="true"
		onpointerdown={(e) => {
			start = e.clientY;
			e.currentTarget.setPointerCapture(e.pointerId);
		}}
		onpointermove={(e) => {
			if (start !== null) drag = Math.max(0, e.clientY - start);
		}}
		onpointerup={release}
		onpointercancel={release}
	></div>
	<div class="body">{@render children()}</div>
	<button
		type="button"
		class="close"
		aria-label="Close {label}"
		data-tip="Close (Esc)"
		data-tip-side="bottom-end"
		onclick={close}><X size={18} aria-hidden="true" /></button
	>
</div>

<style>
	.panel {
		display: grid;
		grid-template: auto minmax(0, 1fr) / minmax(0, 1fr);
		width: var(--table-panel-width);
		max-width: 100%;
		max-height: 100%;
		min-height: 0;
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
		font: var(--text-sm) / 1.45 var(--font);
		overscroll-behavior: contain;
	}
	.panel[hidden] {
		display: none;
	}
	.body,
	.close {
		grid-area: 2 / 1;
	}
	.handle {
		display: none;
	}
	.body {
		min-height: 0;
		overflow: auto;
		padding: var(--space-3);
		border-radius: inherit;
	}
	/* The first heading is the title. It sticks at the top under the close button,
	   so the button never covers scrolled content. */
	.body > :global(:first-child > h2:first-child) {
		position: sticky;
		top: calc(-1 * var(--space-3));
		z-index: var(--z-panel);
		margin: calc(-1 * var(--space-3)) calc(-1 * var(--space-3)) calc(-1 * var(--space-2));
		padding: var(--space-3) calc(var(--table-control-size) + var(--space-3)) var(--space-2) var(--space-3);
		background: var(--surface-table-raised);
	}
	.body :global(h2) {
		margin: 0;
		padding-inline-end: var(--table-control-size);
		font: var(--weight-medium) var(--text-base) / 1.3 var(--font);
		color: var(--table-ink);
	}
	.body :global(h3) {
		margin: var(--space-2) 0 0;
		color: var(--table-ink-muted);
		font: var(--weight-medium) var(--text-xs) / 1.3 var(--font);
	}
	/* Above the sticky title, which shares its layer. */
	.close {
		position: relative;
		z-index: var(--z-panel);
		justify-self: end;
		align-self: start;
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		margin: var(--space-2);
		border-radius: var(--radius-sm);
		color: var(--table-ink-muted);
	}
	@media (hover: hover) {
		.close:hover {
			background: var(--table-control-active);
			color: var(--table-ink);
		}
	}
	@media (max-width: 600px) {
		.panel {
			width: 100%;
			max-height: var(--table-sheet-height);
		}
		.close {
			width: var(--tap);
			height: var(--tap);
			margin: var(--space-1);
		}
		.handle {
			display: grid;
			place-items: center;
			height: var(--space-4);
			touch-action: none;
			cursor: grab;
		}
		.handle::before {
			content: '';
			width: var(--space-6);
			height: var(--space-1);
			border-radius: var(--radius-pill);
			background: var(--line-strong);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.panel {
			animation: open 0.14s ease-out;
		}
		@keyframes open {
			from {
				opacity: 0;
				scale: 0.98;
			}
		}
	}
</style>
