<script lang="ts">
	// Rank 0 is an empty circle, 1 is filled (proficient), 2 is filled with a ring (expertise).
	let {
		rank,
		label,
		readonly = false,
		onclick
	}: { rank: number; label: string; readonly?: boolean; onclick?: () => void } = $props();
	const names = ['not proficient', 'proficient', 'expertise'];
</script>

{#if readonly}
	<span class="cell"
		><span class={['dot', `rank-${rank}`]} role="img" aria-label="{label}, {names[rank]}"></span></span
	>
{:else}
	<button type="button" class="cell" aria-label="{label}, {names[rank]}" {onclick}>
		<span class={['dot', `rank-${rank}`]}></span>
	</button>
{/if}

<style>
	.cell {
		display: grid;
		flex: none;
		place-items: center;
		min-width: var(--control-height-sm);
		min-height: var(--control-height-sm);
	}
	button.cell {
		border-radius: var(--radius-round);
	}
	.dot {
		width: 0.875rem;
		aspect-ratio: 1;
		border: 2px solid var(--line-strong);
		border-radius: var(--radius-round);
	}
	.rank-1,
	.rank-2 {
		border-color: var(--accent);
		background: var(--accent);
	}
	.rank-2 {
		box-shadow:
			0 0 0 0.125rem var(--bg),
			0 0 0 0.25rem var(--accent);
	}
	@media (hover: hover) {
		button.cell:hover .rank-0 {
			border-color: var(--accent);
		}
	}
	@media (max-width: 720px) {
		button.cell {
			min-width: var(--tap);
			min-height: var(--tap);
		}
	}
</style>
