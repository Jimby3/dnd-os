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
</script>

<div class="panel" {id} {hidden}>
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
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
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
		grid-area: 1 / 1;
	}
	.body {
		min-height: 0;
		overflow: auto;
		padding: var(--space-3);
	}
	/* The first heading is the title. It leaves room for the close button. */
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
	.close {
		justify-self: end;
		align-self: start;
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		margin: var(--space-2);
		border-radius: var(--radius-sm);
		background: var(--table-panel);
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
