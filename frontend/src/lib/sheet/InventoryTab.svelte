<script lang="ts">
	import CurrencyFields from './CurrencyFields.svelte';
	import EntryList from './EntryList.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
</script>

<div class="stack">
	<EntryList {store} {readonly} list="equipment" label="Equipment" item="item" />
	<CurrencyFields {store} {readonly} />
</div>

<style>
	.stack {
		display: grid;
		gap: var(--space-5);
	}
</style>
