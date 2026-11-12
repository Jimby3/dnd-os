<script lang="ts">
	import type { Snippet } from 'svelte';

	type Tab = { id: string; label: string; badge?: number; panel: Snippet };
	let {
		tabs,
		active = $bindable(),
		open = $bindable(true)
	}: { tabs: Tab[]; active: string; open?: boolean } = $props();
	let current = $derived(tabs.find((tab) => tab.id === active) ?? tabs[0]);
	// Pressing the open tab again collapses the panel and shows the map.
	const choose = (id: string) => {
		if (open && id === current.id) open = false;
		else {
			active = id;
			open = true;
		}
	};
</script>

<section class="tabs" aria-label="Table panels">
	<div class="list" role="tablist">
		{#each tabs as tab (tab.id)}
			<button
				type="button"
				role="tab"
				id="tab-{tab.id}"
				aria-controls="panel-{tab.id}"
				aria-selected={open && tab.id === current.id}
				onclick={() => choose(tab.id)}
				>{tab.label}{#if tab.badge}<span class="badge" aria-label="{tab.badge} unread">{tab.badge}</span
					>{/if}</button
			>
		{/each}
	</div>
	{#each tabs as tab (tab.id)}
		<div
			class="panel"
			role="tabpanel"
			id="panel-{tab.id}"
			aria-labelledby="tab-{tab.id}"
			hidden={!open || tab.id !== current.id}
		>
			{@render tab.panel()}
		</div>
	{/each}
</section>

<style>
	.tabs {
		display: flex;
		flex-direction: column;
		width: min(22.5rem, calc(100vw - 2 * var(--gutter)));
		max-height: 100%;
		min-height: 0;
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-lg);
		background: var(--paper);
		color: var(--ink);
		box-shadow: var(--shadow);
	}
	.list {
		display: flex;
		gap: var(--space-1);
		padding: var(--space-1);
	}
	[role='tab'] {
		display: inline-flex;
		flex: 1;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-height: 2.75rem;
		border-radius: var(--radius-sm);
		font-weight: 600;
	}
	[role='tab']:hover {
		background: var(--paper-deep);
	}
	[role='tab'][aria-selected='true'] {
		background: var(--accent);
		color: var(--on-accent);
	}
	.badge {
		min-width: 1.25rem;
		border-radius: 999px;
		padding: 0 var(--space-1);
		background: var(--danger);
		color: var(--on-accent);
		font-size: var(--text-sm);
	}
	.panel {
		min-height: 0;
		overflow: auto;
		padding: var(--space-3);
		border-top: 1px solid var(--line);
	}
	.panel[hidden] {
		display: none;
	}
</style>
