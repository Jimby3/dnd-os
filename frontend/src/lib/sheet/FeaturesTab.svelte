<script lang="ts">
	import EntryList from './EntryList.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
</script>

<div class="stack">
	<EntryList {store} {readonly} list="features" label="Features" item="feature" />
	<EntryList {store} {readonly} list="proficiencies" label="Proficiencies" item="proficiency" />
	<EntryList {store} {readonly} list="resources" label="Resources" item="resource" />
</div>

<style>
	.stack {
		display: grid;
		gap: var(--space-5);
	}
</style>
