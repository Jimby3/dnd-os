<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Tabs from '#lib/ui/Tabs.svelte';
	import ActionsTab from '#lib/sheet/ActionsTab.svelte';
	import CoreTab from '#lib/sheet/CoreTab.svelte';
	import FeaturesTab from '#lib/sheet/FeaturesTab.svelte';
	import InventoryTab from '#lib/sheet/InventoryTab.svelte';
	import NotesTab from '#lib/sheet/NotesTab.svelte';
	import SheetHeader from '#lib/sheet/SheetHeader.svelte';
	import SheetMenu from '#lib/sheet/SheetMenu.svelte';
	import SheetRolls, { type RollCatalog } from '#lib/SheetRolls.svelte';
	import { SheetStore } from '#lib/sheet/sheet.svelte.ts';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();

	// A new store each time the server sends the sheet again (after archive, restore, or assign).
	let store = $derived(data.sheet ? new SheetStore(data.sheet) : null);
	let archived = $derived(Boolean(data.sheet?.archived_at));
	// A roll can change hit points and reload the sheet, so edits wait until it ends.
	let rolling = $state(false);
	let readonly = $derived(!data.canEdit || archived || rolling);
	let campaignName = $derived(
		data.campaigns.find((item: { campaign: { id: string } }) => item.campaign.id === data.sheet?.campaign_id)
			?.campaign.name
	);
	// The roll catalog from the load. An autosave moves the sheet revision, so the page loads the catalog again.
	let catalog = $derived(data.rolls);
	let asked = 0;
	$effect(() => {
		if (!store || !catalog || store.dirty || catalog.revision >= store.revision) return;
		const revision = store.revision;
		if (asked === revision) return;
		asked = revision;
		fetch(`/api/characters/${store.id}/rolls`)
			.then((response) => (response.ok ? response.json() : null))
			.then((next: RollCatalog | null) => {
				if (next) catalog = next;
			})
			.catch(() => {});
	});
	let tab = $state('core');
	let tabs = $derived([
		{ id: 'core', label: 'Core' },
		{ id: 'actions', label: 'Actions' },
		{ id: 'inventory', label: 'Inventory' },
		{ id: 'features', label: 'Features' },
		{ id: 'notes', label: 'Notes' },
		// Task 365 replaces this tab with the real roll UI.
		...(catalog && !archived ? [{ id: 'rolls', label: 'Rolls' }] : [])
	]);
</script>

<svelte:head><title>{data.sheet?.data.name ?? 'Character'} · dnd-os</title></svelte:head>
{#if !data.sheet || !store}
	<div class="error-page">
		<h1>{data.status === 403 ? 'You cannot open this character' : 'Character not found'}</h1>
		<p class="muted">{data.error}</p>
		<Button href="/characters">Back to my characters</Button>
	</div>
{:else}
	{#if archived}
		<div class="archived">
			<Alert tone="info">
				<p>This character is archived.</p>
				{#if data.isOwner}
					<form method="POST" action="?/restore">
						<input type="hidden" name="revision" value={data.sheet.revision} />
						<Button type="submit" size="sm">Restore</Button>
					</form>
				{/if}
			</Alert>
		</div>
	{/if}
	{#if form?.error}<div class="archived"><Alert>{form.error}</Alert></div>{/if}
	<Tabs {tabs} bind:value={tab} label="Sheet sections">
		{#snippet header()}
			<SheetHeader {store} {readonly} {campaignName}>
				{#snippet actions()}
					{#if data.isOwner && !archived}
						<SheetMenu {store} campaigns={data.campaigns} campaignId={data.sheet?.campaign_id ?? null} />
					{/if}
				{/snippet}
			</SheetHeader>
		{/snippet}
		{#snippet panel(active)}
			{#if active === 'rolls' && catalog && !archived}
				{#key store.id}
					<SheetRolls
						{catalog}
						dirty={store.dirty || catalog.revision < store.revision}
						bind:busy={rolling}
					/>
				{/key}
			{:else if active === 'actions'}
				<ActionsTab {store} {readonly} />
			{:else if active === 'inventory'}
				<InventoryTab {store} {readonly} />
			{:else if active === 'features'}
				<FeaturesTab {store} {readonly} />
			{:else if active === 'notes'}
				<NotesTab {store} {readonly} />
			{:else}
				<CoreTab {store} {readonly} />
			{/if}
		{/snippet}
	</Tabs>
{/if}

<style>
	.error-page {
		max-width: 36rem;
		margin: 10vh 0;
	}
	.archived {
		margin-bottom: var(--space-3);
	}
	.archived p {
		margin: 0 0 var(--space-2);
	}
</style>
