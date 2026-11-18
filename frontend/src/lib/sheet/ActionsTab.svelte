<script lang="ts">
	import EntryList from './EntryList.svelte';
	import SlotSteppers from './SlotSteppers.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
</script>

<div class="stack">
	<EntryList {store} {readonly} list="attacks" label="Attacks" item="attack" combat />
	<EntryList {store} {readonly} list="spells" label="Spells" item="spell" combat />
	<SlotSteppers {store} {readonly} />
</div>

<style>
	.stack {
		display: grid;
		gap: var(--space-5);
	}
</style>
