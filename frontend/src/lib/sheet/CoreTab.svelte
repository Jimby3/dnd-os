<script lang="ts">
	import AbilityTile from './AbilityTile.svelte';
	import SkillList from './SkillList.svelte';
	import type { SheetStore } from './sheet.svelte.ts';
	import { ABILITIES } from './skills.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
</script>

<div class="abilities">
	{#each ABILITIES as ability (ability.key)}
		<AbilityTile {store} {ability} {readonly} />
	{/each}
</div>
<h2>Skills</h2>
<SkillList {store} {readonly} />

<style>
	.abilities {
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: var(--space-2);
	}
	h2 {
		margin: var(--space-4) 0 var(--space-2);
		font-size: var(--text-lg);
	}
	@media (max-width: 720px) {
		.abilities {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
