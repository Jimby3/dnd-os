<script lang="ts">
	// The drawings list. It opens from the Draw and Text tool options. Task 359 replaces it.
	import { Trash2 } from '@lucide/svelte';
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

<section id="drawings-list" class="draw" aria-label="Drawings">
	{#each drawings as d, i (d.id)}<div class="row">
			<span>{d.kind === 'text' ? `Note: ${d.text}` : `Stroke ${i + 1}`}</span
			>{#if role === 'dm' || (d.owner && d.owner === accountId)}<button
					type="button"
					aria-label="Remove {d.kind} {d.id}"
					data-tip="Remove"
					onclick={() => send('drawing.remove', { id: d.id })}><Trash2 size={16} aria-hidden="true" /></button
				>{/if}
		</div>{:else}<p>No drawings yet.</p>{/each}
</section>

<style>
	.draw {
		display: grid;
		gap: var(--space-1);
		width: min(18rem, 100%);
		max-height: 40vh;
		overflow: auto;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-1);
		padding-inline-start: var(--space-2);
	}
	.row span {
		/* Keeps the row height when the remove button is hidden. */
		line-height: var(--table-control-size);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	p {
		margin: 0;
		padding: var(--space-2);
		color: var(--table-ink-muted);
	}
	button {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--table-control-size);
		height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink-muted);
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-control);
			color: var(--table-ink);
		}
	}
</style>
