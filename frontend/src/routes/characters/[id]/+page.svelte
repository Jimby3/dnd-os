<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Tabs from '#lib/ui/Tabs.svelte';
	import SheetFields from '#lib/SheetFields.svelte';
	import ActionsTab from '#lib/sheet/ActionsTab.svelte';
	import CoreTab from '#lib/sheet/CoreTab.svelte';
	import FeaturesTab from '#lib/sheet/FeaturesTab.svelte';
	import InventoryTab from '#lib/sheet/InventoryTab.svelte';
	import NotesTab from '#lib/sheet/NotesTab.svelte';
	import SheetHeader from '#lib/sheet/SheetHeader.svelte';
	import SheetMenu from '#lib/sheet/SheetMenu.svelte';
	import { SheetStore } from '#lib/sheet/sheet.svelte.ts';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();

	// A new store each time the server sends the sheet again (after archive, restore, or assign).
	let store = $derived(data.sheet ? new SheetStore(data.sheet) : null);
	let archived = $derived(Boolean(data.sheet?.archived_at));
	let readonly = $derived(!data.canEdit || archived);
	let campaignName = $derived(
		data.campaigns.find((item: { campaign: { id: string } }) => item.campaign.id === data.sheet?.campaign_id)
			?.campaign.name
	);
	let tab = $state('core');
	const tabs = [
		{ id: 'core', label: 'Core' },
		{ id: 'actions', label: 'Actions' },
		{ id: 'inventory', label: 'Inventory' },
		{ id: 'features', label: 'Features' },
		{ id: 'notes', label: 'Notes' }
	];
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
			{#if active === 'core'}
				<CoreTab {store} {readonly} />
			{:else if active === 'actions'}
				<ActionsTab {store} {readonly} />
			{:else if active === 'inventory'}
				<InventoryTab {store} {readonly} />
			{:else if active === 'features'}
				<FeaturesTab {store} {readonly} />
			{:else}
				<NotesTab {store} {readonly} />
			{/if}
		{/snippet}
	</Tabs>

	<details class="legacy">
		<summary>Legacy editor</summary>
		<div class="heading">
			{#if !data.sheet.archived_at}
				<form method="POST" action="?/archive">
					<input type="hidden" name="revision" value={data.sheet.revision} /><Button
						type="submit"
						variant="secondary">Archive sheet</Button
					>
				</form>
			{:else}
				<form method="POST" action="?/restore">
					<input type="hidden" name="revision" value={data.sheet.revision} /><Button type="submit"
						>Restore sheet</Button
					>
				</form>
			{/if}
		</div>
		{#if form?.error}<div class="form-alert"><Alert>{form.error}</Alert></div>{/if}
		{#if form?.message}<div class="form-alert"><Alert tone="success">{form.message}</Alert></div>{/if}
		{#if !data.sheet.archived_at}
			<form class="assign" method="POST" action="?/assign">
				<input type="hidden" name="revision" value={data.sheet.revision} />
				<label
					>Assign to campaign<select id="campaign" name="campaign_id"
						><option value="">Unassigned</option>{#each data.campaigns as item (item.campaign.id)}<option
								value={item.campaign.id}
								selected={item.campaign.id === data.sheet.campaign_id}>{item.campaign.name}</option
							>{/each}</select
					></label
				>
				<Button type="submit" variant="secondary">Save assignment</Button>
			</form>
		{/if}
		<form method="POST" action="?/update">
			<input type="hidden" name="revision" value={data.sheet.revision} />
			<label class="rules"
				>Rules version<select id="rules" name="rules_version"
					><option value="2024" selected={data.sheet.rules_version === 2024}>2024</option><option
						value="2014"
						selected={data.sheet.rules_version === 2014}>2014</option
					></select
				></label
			>
			<SheetFields sheet={form?.draft ?? data.sheet.data} />
			<Button type="submit">Save sheet</Button>
		</form>
	</details>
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
	.legacy {
		margin-top: var(--space-6);
	}
	.heading {
		margin-block: var(--space-3);
	}
	.form-alert {
		margin-bottom: var(--space-3);
	}
	.assign {
		grid-template-columns: minmax(0, 20rem) auto;
		align-items: end;
		margin-bottom: var(--space-5);
	}
	.rules {
		max-width: 14rem;
	}
	@media (max-width: 500px) {
		.assign {
			grid-template-columns: 1fr;
		}
	}
</style>
