<script lang="ts">
	import { enhance } from '$app/forms';
	import { tick } from 'svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let {
		store,
		campaigns,
		campaignId
	}: {
		store: SheetStore;
		campaigns: { campaign: { id: string; name: string } }[];
		campaignId: string | null;
	} = $props();

	let form: HTMLFormElement;
	let action = $state('assign');
	let target = $state('');
	// Save pending edits first, so the revision the server checks is the one on screen.
	async function submit(next: string, campaign = '') {
		await store.save();
		// Unsaved edits would be lost on reload. The header already shows why the save failed.
		if (store.status === 'error' || store.status === 'conflict') return;
		action = next;
		target = campaign;
		await tick();
		form.requestSubmit();
	}
	let items = $derived<MenuItem[]>([
		...campaigns
			.filter((item) => item.campaign.id !== campaignId)
			.map((item) => ({
				label: `Move to ${item.campaign.name}`,
				onselect: () => submit('assign', item.campaign.id)
			})),
		...(campaignId ? [{ label: 'Remove from campaign', onselect: () => submit('assign') }] : []),
		{ label: 'Archive character', danger: true, separated: true, onselect: () => submit('archive') }
	]);
</script>

<Menu label="Character actions" {items} />
<form bind:this={form} method="POST" action="?/{action}" use:enhance hidden>
	<input type="hidden" name="revision" value={store.revision} />
	<input type="hidden" name="campaign_id" value={target} />
</form>
