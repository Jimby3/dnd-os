<script lang="ts">
	// The pen controls live in the tool bar. Task 359 replaces this drawing list.
	import type { Drawing } from './state';
	let {
		drawings,
		send,
		role,
		accountId
	}: {
		drawings: Drawing[];
		send: (type: string, payload: unknown) => void;
		role: string;
		accountId: string;
	} = $props();
</script>

{#if drawings.length}
	<section class="draw" aria-label="Drawings">
		<b>Drawings</b>
		{#each drawings as d, i (d.id)}<div class="row">
				<span>{d.kind === 'text' ? `Note: ${d.text}` : `Stroke ${i + 1}`}</span>
				{#if role === 'dm' || (d.owner && d.owner === accountId)}<button
						aria-label="Remove {d.kind} {d.id}"
						onclick={() => send('drawing.remove', { id: d.id })}>✕</button
					>{/if}
			</div>{/each}
	</section>
{/if}

<style>
	.draw {
		display: grid;
		gap: 6px;
		width: min(220px, 100%);
		max-height: 40vh;
		overflow: auto;
		padding: 8px;
		border: 1px solid var(--line);
		border-radius: 12px;
		background: var(--surface-table-raised);
		font: 13px system-ui;
	}
	.row {
		display: flex;
		gap: 4px;
		align-items: center;
		justify-content: space-between;
	}
	.row span {
		/* Keeps the row height when the remove button is hidden. */
		line-height: 36px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	button {
		padding: 0 var(--space-2);
		min-width: 36px;
		min-height: 36px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--paper);
		color: var(--ink);
		cursor: pointer;
	}
	button:hover:not(:disabled) {
		background: var(--paper-deep);
	}
</style>
