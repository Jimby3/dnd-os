<script lang="ts">
	import { ChevronLeft, ChevronRight, Swords } from '@lucide/svelte';
	import { stripOrder } from './combat';
	import { conditionBadge } from './selection';
	import type { Combat, Token } from './state';

	// The compact combat strip: round, current turn, and the turn order. It opens the full initiative list.
	let {
		combat,
		tokens,
		role,
		accountId,
		canCombat,
		showStrip,
		open,
		send
	}: {
		combat: Combat;
		tokens: Record<string, Token>;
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
	let badge = $derived(conditionBadge(active?.tokenId ? tokens[active.tokenId]?.conditions : []));
	let order = $derived(stripOrder(combat));
	let turnNote = $derived(
		combat.round === 0
			? 'Combat has not started'
			: mine
				? 'Your turn'
				: `${current}${combat.masked ? '' : '’s turn'}`
	);
	const initials = (name: string) =>
		name
			.split(/\s+/)
			.slice(0, 2)
			.map((word) => word[0]?.toUpperCase() ?? '')
			.join('');
</script>

<p class="sr-only" aria-live="polite">{turnNote}</p>
{#if combat.round > 0 && showStrip}
	<div class={['strip', { mine }]} role="group" aria-label="Combat turn">
		<button
			type="button"
			id="open-initiative"
			class="turn"
			aria-label="Initiative, round {combat.round}, {mine ? 'your turn' : current}"
			aria-expanded="false"
			aria-controls="panel-initiative"
			onclick={open}
			data-tip="Open initiative (I)"
			data-tip-side="bottom-end"
		>
			<Swords size={16} aria-hidden="true" />
			<span class="round">Round {combat.round}</span>
			<span class="name">{mine ? 'Your turn' : current}</span>
			{#if badge}<span class="badge">{badge}</span>{/if}
		</button>
		<ol class="order" aria-label="Turn order">
			{#each order.shown as entry (entry.id)}
				{@const image = entry.tokenId ? tokens[entry.tokenId]?.image : undefined}
				<li
					class={['face', { current: entry.id === combat.active, hidden: entry.hidden }]}
					aria-current={entry.id === combat.active ? 'step' : undefined}
					data-tip="{entry.name}, {entry.init}"
				>
					{#if image}<img src={image} alt="" />{:else}<span aria-hidden="true">{initials(entry.name)}</span
						>{/if}
					<span class="sr-only">{entry.name}, initiative {entry.init}{entry.hidden ? ', hidden' : ''}</span>
				</li>
			{/each}
			{#if order.more}<li class="face more">
					<span aria-hidden="true">+{order.more}</span><span class="sr-only">{order.more} more</span>
				</li>{/if}
		</ol>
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
		flex: none;
		min-height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	@media (hover: hover) {
		button:hover:not(:disabled) {
			background: var(--table-control);
		}
	}
	.turn {
		display: flex;
		flex: 0 1 auto;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		padding: 0 var(--space-2);
	}
	.turn :global(svg) {
		flex: none;
		color: var(--table-ink-muted);
	}
	.round {
		flex: none;
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-variant-numeric: tabular-nums;
	}
	.name {
		max-width: 10rem;
		overflow: hidden;
		font-weight: var(--weight-medium);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.badge {
		flex: none;
		color: var(--table-warning);
		font-size: var(--text-xs);
	}
	.order {
		display: flex;
		flex: 0 1 auto;
		gap: var(--space-1);
		min-width: 0;
		margin: 0;
		/* Room for the current ring inside the scroll box. */
		padding: var(--space-1);
		overflow-x: auto;
		list-style: none;
		scrollbar-width: none;
	}
	.face {
		display: grid;
		flex: none;
		place-items: center;
		width: var(--table-face-size);
		height: var(--table-face-size);
		overflow: hidden;
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-round);
		background: var(--table-control);
		color: var(--table-ink-muted);
		font: var(--weight-medium) var(--text-xs) / 1 var(--font);
	}
	.face img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.current {
		border-color: var(--table-accent);
		outline: 2px solid var(--table-accent);
		color: var(--table-ink);
	}
	/* Hidden from players: the DM sees a dashed edge, not only a dimmer face. */
	.hidden {
		border-style: dashed;
		opacity: 0.6;
	}
	.more {
		border-color: transparent;
		background: none;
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
		font-weight: var(--weight-medium);
	}
	@media (hover: hover) {
		.end:hover:not(:disabled) {
			background: var(--table-accent-bright);
		}
	}
	.end:disabled {
		cursor: not-allowed;
		opacity: 0.5;
	}
	@media (max-width: 600px) {
		.order {
			flex: 1 1 0;
		}
	}
</style>
