<script lang="ts">
	import type { Component } from 'svelte';

	// Icon buttons at the top right. Each opens one side panel. Pressing it again closes the panel.
	type Item = { id: string; label: string; tip?: string; icon: Component; badge?: number };
	let { items, active = $bindable() }: { items: Item[]; active: string | null } = $props();
</script>

<div class="buttons" role="group" aria-label="Table panels">
	{#each items as item (item.id)}
		<button
			type="button"
			id="open-{item.id}"
			aria-label={item.badge ? `${item.label}, ${item.badge} unread` : item.label}
			aria-expanded={active === item.id}
			aria-controls="panel-{item.id}"
			data-tip={item.tip ?? item.label}
			data-tip-side="bottom-end"
			onclick={() => (active = active === item.id ? null : item.id)}
			><item.icon size={20} aria-hidden="true" />{#if item.badge}<b class="badge" aria-hidden="true"
					>{item.badge > 99 ? '99+' : item.badge}</b
				>{/if}</button
		>
	{/each}
</div>

<style>
	.buttons {
		display: flex;
		gap: var(--space-1);
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
	}
	button {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--table-control-size);
		height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-control);
		}
	}
	button[aria-expanded='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	.badge {
		position: absolute;
		inset-block-start: 0;
		inset-inline-end: 0;
		translate: 30% -30%;
		min-width: 1.15rem;
		padding: 0 var(--space-1);
		border: 2px solid var(--surface-table-raised);
		border-radius: var(--radius-pill);
		background: var(--table-accent-bright);
		color: var(--table-on-accent);
		font: var(--weight-bold) var(--text-xs) / 1rem var(--font);
		text-align: center;
	}
</style>
