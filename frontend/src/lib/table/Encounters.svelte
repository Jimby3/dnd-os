<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { onMount } from 'svelte';

	type Encounter = { id: string; name: string };
	let { campaignId }: { campaignId: string } = $props();
	let encounters = $state<Encounter[]>([]);
	let selected = $state('');
	let name = $state('');
	let error = $state('');
	let notice = $state('');
	const base = $derived(`/api/campaigns/${campaignId}/encounters`);

	async function refresh() {
		const response = await fetch(base);
		const result = await response.json();
		if (!response.ok) throw new Error(result.error ?? 'Could not load encounter presets');
		encounters = result.encounters;
		if (!encounters.some((item) => item.id === selected)) selected = encounters[0]?.id ?? '';
	}
	async function act(method: string, suffix = '', body?: object) {
		error = '';
		notice = '';
		const load = method === 'POST' && suffix.endsWith('/load');
		try {
			const response = await fetch(base + suffix, {
				method,
				...(body ? { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {})
			});
			const result = await response.json();
			if (!response.ok) throw new Error(result.error ?? 'Encounter action failed');
			if (!load) await refresh();
			notice = load ? 'Encounter loaded and autosaved.' : 'Encounter presets updated.';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Encounter action failed';
		}
	}
	onMount(() => {
		refresh().catch((err) => (error = err.message));
	});
</script>

<section class="encounters" aria-label="Encounter presets">
	<strong>Encounter presets</strong>
	<select aria-label="Saved encounter" bind:value={selected}>
		<option value="">Select a preset</option>
		{#each encounters as encounter (encounter.id)}<option value={encounter.id}>{encounter.name}</option
			>{/each}
	</select>
	<input aria-label="Encounter name" bind:value={name} maxlength="100" placeholder="Encounter name" />
	<Button size="sm" onclick={() => act('POST', '', { name })}>Save as new</Button>
	<Button size="sm" disabled={!selected} onclick={() => act('PUT', `/${selected}`)}>Overwrite</Button>
	<Button size="sm" disabled={!selected} onclick={() => act('PATCH', `/${selected}`, { name })}>Rename</Button
	>
	<Button size="sm" disabled={!selected} onclick={() => act('DELETE', `/${selected}`)}>Delete</Button>
	<p>Load replaces the live table and autosaves it. The previous live table has no recovery copy.</p>
	<Button size="sm" disabled={!selected} onclick={() => act('POST', `/${selected}/load`)}>Load</Button>
	{#if error}<p role="alert">{error}</p>{/if}
	{#if notice}<p role="status">{notice}</p>{/if}
</section>

<style>
	.encounters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		align-items: center;
		width: min(35rem, calc(100vw - 2 * var(--gutter)));
		padding: var(--space-2);
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--surface-table-raised);
	}
	p {
		width: 100%;
		margin: 0;
	}
	input,
	select {
		width: auto;
		min-height: 2.4rem;
	}
</style>
