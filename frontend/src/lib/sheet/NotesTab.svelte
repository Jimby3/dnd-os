<script lang="ts">
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
	const touch = () => store.touch();
</script>

<div class="notes">
	<label>
		Alignment
		{#if readonly}<span class="value">{store.data.alignment}</span>{:else}
			<input bind:value={store.data.alignment} maxlength="120" oninput={touch} />
		{/if}
	</label>
	<label>
		Experience
		{#if readonly}<span class="value">{store.data.experience}</span>{:else}
			<input type="number" min="0" max="100000000" bind:value={store.data.experience} oninput={touch} />
		{/if}
	</label>
	<label class="wide">
		Background
		{#if readonly}<span class="value">{store.data.background}</span>{:else}
			<input bind:value={store.data.background} maxlength="120" oninput={touch} />
		{/if}
	</label>
	<label class="wide">
		Notes
		{#if readonly}<span class="value text">{store.data.notes}</span>{:else}
			<textarea rows="12" bind:value={store.data.notes} oninput={touch}></textarea>
		{/if}
	</label>
</div>

<style>
	.notes {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
		max-width: 48rem;
	}
	.wide {
		grid-column: 1 / -1;
	}
	.value {
		font-weight: normal;
		font-size: var(--text-base);
	}
	.text {
		white-space: pre-wrap;
	}
	@media (max-width: 720px) {
		.notes {
			grid-template-columns: 1fr;
		}
	}
</style>
