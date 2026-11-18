<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import ActionsTab from '#lib/sheet/ActionsTab.svelte';
	import CoreTab from '#lib/sheet/CoreTab.svelte';
	import FeaturesTab from '#lib/sheet/FeaturesTab.svelte';
	import InventoryTab from '#lib/sheet/InventoryTab.svelte';
	import NotesTab from '#lib/sheet/NotesTab.svelte';
	import SheetHeader from '#lib/sheet/SheetHeader.svelte';
	import { modifiers } from '#lib/sheet/modifiers.ts';
	import { SheetStore, type SheetData } from '#lib/sheet/sheet.svelte.ts';
	import Tabs from '#lib/ui/Tabs.svelte';
	import { IMPORT_KEY } from '../import.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	type Preview = { data: SheetData; warnings: string[]; mapped: number };
	let preview: Preview | null = $state(null);
	let store: SheetStore | null = $state(null);
	let rules = $state('2024');
	let campaign = $state('');
	let pending = $state(false);
	let tab = $state('core');
	const id = $props.id();
	const tabs = [
		{ id: 'core', label: 'Core' },
		{ id: 'actions', label: 'Actions' },
		{ id: 'inventory', label: 'Inventory' },
		{ id: 'features', label: 'Features' },
		{ id: 'notes', label: 'Notes' }
	];
	// Only the ability warnings name a place that has the value.
	const tabFor = (warning: string) => (/score/i.test(warning) ? 'core' : null);

	// The preview comes from the import dialog through sessionStorage. Without it there is nothing to show.
	onMount(() => {
		try {
			preview = JSON.parse(sessionStorage.getItem(IMPORT_KEY) ?? 'null');
		} catch {
			preview = null;
		}
		if (!preview) return void goto('/characters', { replaceState: true });
		store = new SheetStore(
			{
				id: '',
				owner_account_id: '',
				campaign_id: null,
				rules_version: 2024,
				data: preview.data,
				modifiers: modifiers(preview.data),
				revision: 0,
				archived_at: null
			},
			{ draft: true }
		);
	});
</script>

<svelte:head><title>Import character · dnd-os</title></svelte:head>
{#if store && preview}
	{@const sheet = store}
	<form
		id="{id}-form"
		method="POST"
		action="?/create"
		use:enhance={({ formData }) => {
			pending = true;
			formData.set('data', JSON.stringify(store?.clean()));
			return async ({ result, update }) => {
				pending = false;
				if (result.type !== 'failure') {
					sessionStorage.removeItem(IMPORT_KEY);
				}
				await update();
			};
		}}
	>
		<Alert tone="info">
			<p>
				Imported {preview.mapped} fields.
				{#if preview.warnings.length}Check these {preview.warnings.length}:{/if}
			</p>
			{#if preview.warnings.length}
				<ul>
					{#each preview.warnings as warning, i (i)}
						<li>
							{warning}
							{#if tabFor(warning)}<a href="#{tabFor(warning)}">Go to the Core tab</a>{/if}
						</li>
					{/each}
				</ul>
			{/if}
			<div class="choices">
				<div class="rules">
					<span class="legend">Rules</span>
					<Segmented
						name="rules_version"
						legend="Rules version"
						options={[
							{ value: '2024', label: '2024' },
							{ value: '2014', label: '2014' }
						]}
						value={rules}
						onchange={(value) => (rules = value)}
					/>
				</div>
				<Field label="Campaign" forId="{id}-campaign">
					<select id="{id}-campaign" name="campaign_id" bind:value={campaign}>
						<option value="">Not in a campaign</option>
						{#each data.campaigns as item (item.campaign.id)}
							<option value={item.campaign.id}>{item.campaign.name}</option>
						{/each}
					</select>
				</Field>
			</div>
		</Alert>
		{#if form?.error}<div class="error"><Alert>{form.error}</Alert></div>{/if}
	</form>
	<Tabs {tabs} bind:value={tab} label="Sheet sections">
		{#snippet header()}
			<SheetHeader store={sheet} readonly={false} draft>
				{#snippet actions()}
					<Button type="submit" form="{id}-form" disabled={pending}>
						{pending ? 'Creating…' : 'Create character'}
					</Button>
				{/snippet}
			</SheetHeader>
		{/snippet}
		{#snippet panel(active)}
			{#if active === 'core'}
				<CoreTab store={sheet} readonly={false} />
			{:else if active === 'actions'}
				<ActionsTab store={sheet} readonly={false} />
			{:else if active === 'inventory'}
				<InventoryTab store={sheet} readonly={false} />
			{:else if active === 'features'}
				<FeaturesTab store={sheet} readonly={false} />
			{:else}
				<NotesTab store={sheet} readonly={false} />
			{/if}
		{/snippet}
	</Tabs>
{/if}

<style>
	form {
		margin-bottom: var(--space-3);
	}
	p {
		margin: 0 0 var(--space-2);
	}
	ul {
		margin: 0 0 var(--space-3);
		padding-inline-start: var(--space-4);
	}
	.choices {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 14rem), 1fr));
		gap: var(--space-3);
	}
	.rules {
		display: grid;
		gap: var(--space-1);
	}
	.legend {
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.error {
		margin-top: var(--space-3);
	}
</style>
