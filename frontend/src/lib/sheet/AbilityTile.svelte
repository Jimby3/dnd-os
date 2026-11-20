<script lang="ts">
	import ProfDot from './ProfDot.svelte';
	import { signed } from './modifiers.ts';
	import type { SheetStore } from './sheet.svelte.ts';
	import type { ABILITIES } from './skills.ts';

	let {
		store,
		ability,
		readonly
	}: { store: SheetStore; ability: (typeof ABILITIES)[number]; readonly: boolean } = $props();
	let proficient = $derived(Boolean(store.data.save_proficiencies?.[ability.key]));

	function toggleSave() {
		store.data.save_proficiencies = { ...store.data.save_proficiencies, [ability.key]: !proficient };
		store.touch();
	}
</script>

<div class="tile" role="group" aria-label={ability.label}>
	<span class="name">{ability.label}</span>
	<span class="mod">{signed(store.modifiers.abilities[ability.key])}</span>
	{#if readonly}
		<span class="score">{store.data.abilities[ability.key]}</span>
	{:else}
		<input
			class="score"
			type="number"
			step="1"
			min="1"
			max="30"
			aria-label="{ability.label} score"
			bind:value={store.data.abilities[ability.key]}
			oninput={() => store.touch()}
		/>
	{/if}
	<span class="save">
		<ProfDot rank={proficient ? 1 : 0} label="{ability.label} saving throw" {readonly} onclick={toggleSave} />
		Save {signed(store.modifiers.saves[ability.key])}
	</span>
</div>

<style>
	.tile {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		padding: var(--space-3) var(--space-2) var(--space-2);
	}
	.name {
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.mod {
		font-size: var(--text-2xl);
		font-weight: var(--weight-medium);
		font-variant-numeric: tabular-nums;
		line-height: 1.1;
	}
	.score {
		width: 3.5rem;
		min-height: var(--control-height-sm);
		padding: 0 var(--space-1);
		text-align: center;
		font-variant-numeric: tabular-nums;
		appearance: textfield;
	}
	.score::-webkit-inner-spin-button,
	.score::-webkit-outer-spin-button {
		appearance: none;
		margin: 0;
	}
	span.score {
		display: grid;
		place-items: center;
		color: var(--ink-muted);
	}
	.save {
		display: flex;
		align-items: center;
		font-size: var(--text-sm);
		font-variant-numeric: tabular-nums;
	}
</style>
