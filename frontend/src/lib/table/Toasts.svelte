<script lang="ts">
	import { CircleAlert, CircleCheck, X } from '@lucide/svelte';
	import { dismiss, toasts } from './toast.svelte';

	let info = $derived(toasts.filter((t) => t.tone === 'info'));
	let errors = $derived(toasts.filter((t) => t.tone === 'error'));
</script>

<!-- Both live regions stay mounted, so a new message is announced. -->
<div class="toasts">
	<div role="alert" class="stack">
		{#each errors as t (t.id)}
			<p class="toast error">
				<CircleAlert size={16} aria-hidden="true" /><span>{t.text}</span><button
					type="button"
					aria-label="Dismiss message"
					onclick={() => dismiss(t.id)}><X size={14} aria-hidden="true" /></button
				>
			</p>
		{/each}
	</div>
	<div role="status" class="stack">
		{#each info as t (t.id)}
			<p class="toast">
				<CircleCheck size={16} aria-hidden="true" /><span>{t.text}</span>{#if t.action}<button
						type="button"
						class="action"
						onclick={() => {
							t.action?.run();
							dismiss(t.id);
						}}>{t.action.label}</button
					>{/if}
			</p>
		{/each}
	</div>
</div>

<style>
	.toasts {
		z-index: var(--z-toast);
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		pointer-events: none;
	}
	.stack {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
	}
	.toast {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		max-width: min(28rem, 100%);
		min-height: 2.25rem;
		margin: 0;
		padding: var(--space-1) var(--space-3);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-pill);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
		font-size: var(--text-sm);
		line-height: 1.3;
		pointer-events: auto;
	}
	.toast :global(svg) {
		flex: none;
		color: var(--table-success);
	}
	.error {
		border-color: var(--table-danger);
	}
	.error > :global(svg) {
		color: var(--table-danger);
	}
	button {
		display: grid;
		place-items: center;
		flex: none;
		width: 1.75rem;
		height: 1.75rem;
		margin-inline-end: calc(-1 * var(--space-2));
		border-radius: var(--radius-round);
		color: var(--table-ink-muted);
	}
	.action {
		width: auto;
		padding: 0 var(--space-2);
		border-radius: var(--radius-pill);
		color: var(--table-accent-bright);
		font: var(--weight-medium) var(--text-sm) var(--font);
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-hover);
			color: var(--table-ink);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.toast {
			animation: drop 0.18s ease-out;
		}
		@keyframes drop {
			from {
				opacity: 0;
				translate: 0 -0.5rem;
			}
		}
	}
</style>
