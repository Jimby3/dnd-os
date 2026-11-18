<script lang="ts">
	import { Plus, Trash2 } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';
	import Stepper from './Stepper.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
	const id = $props.id();
	const levels = ['1', '2', '3', '4', '5', '6', '7', '8', '9'];
	let shown = $derived(levels.filter((level) => store.data.spell_slots?.[level] !== undefined));
	let missing = $derived(levels.find((level) => !shown.includes(level)));

	function add() {
		store.data.spell_slots = { ...store.data.spell_slots, [missing!]: 0 };
		store.touch();
	}
	function remove(level: string) {
		const rest = { ...store.data.spell_slots };
		delete rest[level];
		store.data.spell_slots = rest;
		store.touch();
	}
</script>

<section aria-labelledby="{id}-title">
	<h2 id="{id}-title">Spell slots</h2>
	<ul>
		{#each shown as level (level)}
			<li>
				<span>Level {level}</span>
				{#if readonly}
					<span class="count">{store.data.spell_slots![level]}</span>
				{:else}
					<Stepper
						bind:value={store.data.spell_slots![level]}
						label="Level {level} spell slots"
						max={100}
						oninput={() => store.touch()}
					/>
					<Button variant="icon" aria-label="Remove level {level} spell slots" onclick={() => remove(level)}>
						<Trash2 size={18} aria-hidden="true" />
					</Button>
				{/if}
			</li>
		{:else}
			<li class="muted">No spell slots yet.</li>
		{/each}
	</ul>
	{#if !readonly && missing}
		<Button variant="secondary" onclick={add}><Plus size={16} aria-hidden="true" />Add slot level</Button>
	{/if}
</section>

<style>
	h2 {
		margin: 0 0 var(--space-2);
		font-size: var(--text-lg);
	}
	ul {
		display: grid;
		margin: 0 0 var(--space-2);
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		max-width: 28rem;
		border-bottom: 1px solid var(--line);
		padding-block: var(--space-1);
	}
	.count {
		font-variant-numeric: tabular-nums;
	}
</style>
