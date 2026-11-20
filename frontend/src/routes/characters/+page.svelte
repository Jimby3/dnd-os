<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import CharacterCard from '#lib/sheet/CharacterCard.svelte';
	import type { PageProps } from './$types';
	import ImportDialog from './ImportDialog.svelte';
	import NewCharacterDialog from './NewCharacterDialog.svelte';

	let { data }: PageProps = $props();
	// The sheet link from a campaign page carries ?campaign=, so the dialog opens at once with it set.
	const linked = () => Boolean(data.campaignID);
	let creating = $state(linked());
	let importing = $state(false);
	let active = $derived(data.sheets.filter((sheet: { archived_at: string | null }) => !sheet.archived_at));
	let archived = $derived(data.sheets.filter((sheet: { archived_at: string | null }) => sheet.archived_at));
	const campaignName = (id: string | null) =>
		data.campaigns.find((item: { campaign: { id: string } }) => item.campaign.id === id)?.campaign.name;
</script>

<svelte:head><title>My characters · dnd-os</title></svelte:head>

<div class="head">
	<h1>My characters</h1>
	<div class="buttons">
		<Button variant="secondary" onclick={() => (importing = true)}>Import PDF</Button>
		<Button onclick={() => (creating = true)}>New character</Button>
	</div>
</div>
{#if data.error}<Alert>{data.error}</Alert>{/if}
{#if active.length}
	<ul class="grid">
		{#each active as sheet (sheet.id)}
			<li><CharacterCard {sheet} campaign={campaignName(sheet.campaign_id)} /></li>
		{/each}
	</ul>
{:else if !data.error}
	<EmptyState>
		<p>No characters yet. Create one from scratch, or import a D&D Beyond PDF.</p>
		<div class="buttons center">
			<Button onclick={() => (creating = true)}>New character</Button>
			<Button variant="secondary" onclick={() => (importing = true)}>Import PDF</Button>
		</div>
	</EmptyState>
{/if}
{#if archived.length}
	<details class="archived">
		<summary>Archived ({archived.length})</summary>
		<ul class="grid">
			{#each archived as sheet (sheet.id)}
				<li><CharacterCard {sheet} campaign={campaignName(sheet.campaign_id)} muted /></li>
			{/each}
		</ul>
	</details>
{/if}

<ImportDialog bind:open={importing} />
<NewCharacterDialog
	bind:open={creating}
	campaigns={data.campaigns}
	players={data.players}
	campaignID={data.campaignID}
/>

<style>
	.head {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.center {
		justify-content: center;
	}
	h1 {
		margin: 0;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 18rem), 1fr));
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.archived {
		margin-top: var(--space-5);
	}
	summary {
		margin-bottom: var(--space-3);
		color: var(--ink-muted);
	}
</style>
