<script lang="ts">
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
	const id = $props.id();
	const coins = [
		['cp', 'Copper'],
		['sp', 'Silver'],
		['ep', 'Electrum'],
		['gp', 'Gold'],
		['pp', 'Platinum']
	];
	const title = (key: string) => key.replace(/[_-]+/g, ' ').replace(/^./, (c) => c.toUpperCase());
	// Known coins first, then any other key an import saved.
	let fields = $derived([
		...coins,
		...Object.keys(store.data.currency ?? {})
			.filter((key) => !coins.some(([known]) => known === key))
			.map((key) => [key, title(key)])
	]);

	function set(key: string, value: number | null) {
		store.data.currency = { ...store.data.currency, [key]: value ?? 0 };
		store.touch();
	}
</script>

<section aria-labelledby="{id}-title">
	<h2 id="{id}-title">Currency</h2>
	<div class="coins">
		{#each fields as [key, label] (key)}
			<label>
				{label}
				{#if readonly}
					<span class="value">{store.data.currency?.[key] ?? 0}</span>
				{:else}
					<input
						type="number"
						step="1"
						min="0"
						value={store.data.currency?.[key] ?? 0}
						oninput={(event) => set(key, event.currentTarget.valueAsNumber || 0)}
					/>
				{/if}
			</label>
		{/each}
	</div>
</section>

<style>
	h2 {
		margin: 0 0 var(--space-2);
		font-size: var(--text-lg);
	}
	.coins {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(7rem, 1fr));
		gap: var(--space-3);
		max-width: 40rem;
	}
	.value {
		font-size: var(--text-lg);
		font-variant-numeric: tabular-nums;
	}
</style>
