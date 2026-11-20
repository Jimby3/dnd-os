<script lang="ts">
	import { enhance } from '$app/forms';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';

	type Player = { account_id: string; display_name: string };
	let {
		close,
		campaigns,
		players,
		campaignID
	}: {
		close: () => void;
		campaigns: { campaign: { id: string; name: string } }[];
		players: Record<string, Player[]>;
		campaignID: string | null;
	} = $props();

	let rules = $state('2024');
	const preset = () => (campaigns.some((item) => item.campaign.id === campaignID) ? (campaignID ?? '') : '');
	let campaign = $state(preset());
	let owner = $state('');
	let pending = $state(false);
	let error = $state('');
	let field = $state('');
	const id = $props.id();

	let who = $derived(players[campaign] ?? []);
</script>

<form
	method="POST"
	action="?/create"
	use:enhance={() => {
		pending = true;
		error = field = '';
		return async ({ result, update }) => {
			pending = false;
			if (result.type === 'failure') {
				error = String(result.data?.error ?? 'Could not create the character.');
				field = String(result.data?.field ?? '');
			} else await update();
		};
	}}
>
	<Field label="Name" forId="{id}-name" error={field === 'name' ? error : undefined}>
		<input id="{id}-name" name="name" required maxlength="120" autocomplete="off" />
	</Field>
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
	<Field label="Campaign" forId="{id}-campaign" error={field === 'campaign' ? error : undefined}>
		<select id="{id}-campaign" name="campaign_id" bind:value={campaign}>
			<option value="">Not in a campaign</option>
			{#each campaigns as item (item.campaign.id)}
				<option value={item.campaign.id}>{item.campaign.name}</option>
			{/each}
		</select>
	</Field>
	{#if who.length}
		<Field label="Played by" forId="{id}-owner">
			<select id="{id}-owner" name="owner_account_id" bind:value={owner}>
				<option value="">Me</option>
				{#each who as player (player.account_id)}
					<option value={player.account_id}>{player.display_name}</option>
				{/each}
			</select>
		</Field>
	{/if}
	{#if error && !field}<Alert>{error}</Alert>{/if}
	<div class="dialog-buttons">
		<Button variant="secondary" onclick={close}>Cancel</Button>
		<Button type="submit" disabled={pending}>{pending ? 'Creating…' : 'Create character'}</Button>
	</div>
</form>

<style>
	.rules {
		display: grid;
		gap: var(--space-1);
	}
	.legend {
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
</style>
