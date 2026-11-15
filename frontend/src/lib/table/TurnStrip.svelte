<script lang="ts">
	import { ChevronLeft, ChevronRight, Swords } from '@lucide/svelte';
	import type { Combat } from './state';

	// The compact combat strip: round and current turn. It opens the full initiative list.
	let {
		combat,
		role,
		accountId,
		canCombat,
		showStrip,
		open,
		send
	}: {
		combat: Combat;
		role: 'dm' | 'player';
		accountId: string;
		canCombat: boolean;
		/** False while the initiative panel is open. The live turn note stays. */
		showStrip: boolean;
		open: () => void;
		send: (type: string, payload: unknown) => void;
	} = $props();
	let active = $derived(combat.entries.find((entry) => entry.id === combat.active));
	let current = $derived(combat.masked || !active ? 'DM turn' : active.name);
	let mine = $derived(role === 'player' && !combat.masked && active?.owner === accountId);
	let turnNote = $derived(
		combat.round === 0
			? 'Combat has not started'
			: mine
				? 'Your turn'
				: `${current}${combat.masked ? '' : '’s turn'}`
	);
</script>

<p class="sr-only" aria-live="polite">{turnNote}</p>
{#if combat.round > 0 && showStrip}
	<div class={['strip', { mine }]} role="group" aria-label="Combat turn">
		<button
			type="button"
			class="turn"
			onclick={open}
			data-tip="Open initiative (I)"
			data-tip-side="bottom-end"
		>
			<Swords size={16} aria-hidden="true" />
			<span class="round">Round {combat.round}</span>
			<span class="name">{mine ? 'Your turn' : current}</span>
		</button>
		{#if role === 'dm'}
			<button
				type="button"
				class="step"
				aria-label="Previous turn"
				data-tip="Previous turn"
				onclick={() => send('combat.turn', { action: 'prev' })}
				><ChevronLeft size={18} aria-hidden="true" /></button
			><button
				type="button"
				class="step"
				aria-label="Next turn"
				data-tip="Next turn"
				data-tip-side="bottom-end"
				onclick={() => send('combat.turn', { action: 'next' })}
				><ChevronRight size={18} aria-hidden="true" /></button
			>
		{:else if mine}
			<button
				type="button"
				class="end"
				disabled={!canCombat}
				onclick={() => send('combat.turn', { action: 'next' })}>End turn</button
			>
		{/if}
	</div>
{/if}

<style>
	.strip {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 100%;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
	}
	.mine {
		border-color: var(--table-accent);
	}
	button {
		min-height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	button:hover:not(:disabled) {
		background: var(--table-control);
	}
	.turn {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		padding: 0 var(--space-2);
	}
	.turn :global(svg) {
		flex: none;
		color: var(--table-accent);
	}
	.round {
		flex: none;
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-variant-numeric: tabular-nums;
	}
	.name {
		max-width: 12rem;
		overflow: hidden;
		font-weight: 500;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.step {
		display: grid;
		place-items: center;
		width: var(--table-control-size);
	}
	.end {
		padding: 0 var(--space-3);
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-weight: 500;
	}
	.end:hover:not(:disabled) {
		background: var(--table-accent-bright);
	}
	.end:disabled {
		cursor: not-allowed;
		opacity: 0.5;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
	}
</style>
