<script lang="ts">
	// Tabs shared by the campaign pages. Settings is for DMs only.
	let {
		campaignId,
		current,
		isDM = false
	}: {
		campaignId: string;
		current: 'overview' | 'quests' | 'schedule' | 'settings';
		isDM?: boolean;
	} = $props();
	let tabs = $derived([
		{ id: 'overview', label: 'Overview', href: `/campaigns/${campaignId}` },
		{ id: 'quests', label: 'Quests', href: `/campaigns/${campaignId}/quests` },
		{ id: 'schedule', label: 'Schedule', href: `/campaigns/${campaignId}/schedule` },
		...(isDM ? [{ id: 'settings', label: 'Settings', href: `/campaigns/${campaignId}/settings` }] : [])
	]);
</script>

<nav class="tabs" aria-label="Campaign">
	{#each tabs as tab (tab.id)}
		<a href={tab.href} aria-current={tab.id === current ? 'page' : undefined}>{tab.label}</a>
	{/each}
</nav>

<style>
	/* One row. A narrow screen scrolls it sideways instead of wrapping. */
	.tabs {
		display: flex;
		gap: var(--space-1);
		margin-bottom: var(--space-4);
		border-bottom: 1px solid var(--line);
		overflow-x: auto;
	}
	a {
		display: flex;
		align-items: center;
		min-height: var(--control-height);
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		padding: 0 var(--space-3);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		text-decoration: none;
		white-space: nowrap;
	}
	a[aria-current='page'] {
		border-bottom-color: var(--accent);
		color: var(--ink);
	}
	@media (hover: hover) {
		a:not([aria-current]):hover {
			color: var(--ink);
		}
	}
</style>
