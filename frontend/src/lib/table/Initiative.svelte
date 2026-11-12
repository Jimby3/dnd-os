<script lang="ts">
	import { onMount } from 'svelte';
	import { newId, type Combat, type Token } from './state';
	import InitiativeRow from './InitiativeRow.svelte';
	let {
		combat,
		tokens,
		role,
		accountId,
		canCombat = true,
		error = '',
		send,
		hoverToken,
		locate
	}: {
		combat: Combat;
		tokens: Token[];
		role: 'dm' | 'player';
		accountId: string;
		canCombat?: boolean;
		error?: string;
		send: (type: string, payload: unknown) => void;
		hoverToken: (id: string | null) => void;
		locate: (token: Token) => void;
	} = $props();
	let name = $state('');
	let init = $state(0);
	let tokenId = $state('');
	let hidden = $state(false);
	let confirm = $state('');
	let openId = $state('');
	let activeName = $derived(combat.entries.find((entry) => entry.id === combat.active)?.name ?? 'DM turn');
	let prevActive = '';
	const dm = $derived(role === 'dm');
	const editable = (entry: Combat['entries'][number]) => canCombat && (dm || entry.owner === accountId);
	function add() {
		if (!name.trim()) return;
		const chosen = tokens.find((token) => token.id === tokenId);
		send('combat.add', {
			id: newId(),
			name: name.trim() || chosen?.name || '',
			init: Number(init),
			...(dm ? { tokenId: tokenId || undefined, hidden } : {})
		});
		if (!dm) {
			try {
				localStorage.setItem('initiative-name', name.trim());
			} catch {
				// Storage is blocked. Keep the default name.
			}
		}
		name = '';
		init = 0;
		tokenId = '';
		hidden = false;
	}
	function addAll() {
		for (const token of tokens)
			if (!combat.entries.some((entry) => entry.tokenId === token.id))
				send('combat.add', { id: newId(), name: token.name, init: 0, tokenId: token.id });
	}
	function locateEntry(token: Token) {
		locate(token);
	}
	$effect(() => {
		const active = combat.active;
		if (dm && active && active !== prevActive) {
			const token = tokens.find(
				(item) => item.id === combat.entries.find((entry) => entry.id === active)?.tokenId
			);
			if (token) locate(token);
		}
		prevActive = active;
	});
	onMount(() => {
		if (role === 'player') {
			try {
				name = localStorage.getItem('initiative-name') ?? '';
			} catch {
				// Storage is blocked. Keep the default name.
			}
		}
	});
</script>

<details class="tracker" open>
	<summary
		>Initiative <span>{combat.round > 0 ? `Round ${combat.round} · ${activeName}` : 'DM turn'}</span></summary
	>
	<p class="sr-only" aria-live="polite">
		{combat.round === 0 ? 'Combat has not started' : combat.masked ? 'DM turn' : `${activeName}’s turn`}
	</p>
	{#if !canCombat && role === 'player'}<p class="muted">Combat actions are off.</p>{/if}
	{#if combat.masked}<p class="turn">
			DM turn
		</p>{:else if role === 'player' && combat.entries.some((entry) => entry.id === combat.active && entry.owner === accountId)}<p
			class="turn"
			aria-live="polite"
		>
			Your turn <button onclick={() => send('combat.turn', { action: 'next' })} disabled={!canCombat}
				>End turn</button
			>
		</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<ol>
		{#each combat.entries as entry, index (entry.id)}<InitiativeRow
				{entry}
				{index}
				entries={combat.entries}
				{tokens}
				{role}
				{accountId}
				activeId={combat.active}
				editable={editable(entry)}
				open={openId === entry.id}
				setOpen={(open) => (openId = open ? entry.id : '')}
				hovering={hoverToken}
				locate={locateEntry}
				{send}
			/>{/each}
	</ol>
	{#if canCombat}
		<form
			onsubmit={(event) => {
				event.preventDefault();
				add();
			}}
		>
			<label>Name<input aria-label="Combatant name" placeholder="Name" bind:value={name} required /></label
			><label>Initiative<input aria-label="Add initiative" type="number" bind:value={init} /></label>
			{#if dm}<label
					>Token<select
						aria-label="Link token"
						bind:value={tokenId}
						onchange={() => {
							if (!name.trim()) name = tokens.find((token) => token.id === tokenId)?.name ?? '';
						}}
						><option value="">No token</option>{#each tokens as token (token.id)}<option value={token.id}
								>{token.name}</option
							>{/each}</select
					></label
				><label class="check"><input type="checkbox" bind:checked={hidden} />Hidden</label>{/if}<button
				>Add</button
			>
		</form>
		{#if dm}<button class="secondary" onclick={addAll}>Add all tokens</button>
			<div class="turn-controls">
				{#if combat.round === 0}<button onclick={() => send('combat.turn', { action: 'start' })}
						>Start combat</button
					>{:else}<button onclick={() => send('combat.turn', { action: 'next' })}>Next turn</button><button
						class="secondary"
						onclick={() => send('combat.turn', { action: 'prev' })}>Previous</button
					><button class="secondary" onclick={() => (confirm = 'end')}>End combat</button>{/if}<button
					class="secondary"
					onclick={() => (confirm = 'clear')}>Clear list</button
				>
			</div>
			{#if confirm}<div class="confirm">
					{confirm === 'end' ? 'End combat?' : 'Clear the list?'}
					<button
						class="danger"
						onclick={() => {
							send(
								confirm === 'end' ? 'combat.turn' : 'combat.clear',
								confirm === 'end' ? { action: 'end' } : {}
							);
							confirm = '';
						}}>Confirm</button
					><button class="secondary" onclick={() => (confirm = '')}>Cancel</button>
				</div>{/if}
		{/if}
	{/if}
</details>

<style>
	.tracker {
		position: absolute;
		z-index: var(--z-panel);
		right: 18px;
		top: 70px;
		width: min(360px, calc(100vw - 36px));
		max-height: calc(100vh - 90px);
		overflow: auto;
		padding: var(--space-3);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-lg);
		background: var(--paper);
		color: var(--ink);
		box-shadow: var(--shadow);
	}
	summary {
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
		cursor: pointer;
		font-weight: 700;
	}
	.tracker ol {
		padding: 0;
	}
	.tracker form {
		display: grid;
		gap: 0.5rem;
		margin: 0.8rem 0;
	}
	.tracker form .check {
		display: flex;
		align-items: center;
	}
	.tracker form .check input {
		width: auto;
		min-height: auto;
	}
	.turn-controls {
		display: flex;
		gap: 0.4rem;
		flex-wrap: wrap;
		margin-top: 0.6rem;
	}
	.secondary {
		background: transparent;
		color: var(--accent);
	}
	.danger {
		background: var(--danger);
		border-color: var(--danger);
	}
	.turn {
		padding: 0.55rem;
		background: var(--paper-deep);
		border-radius: var(--radius-sm);
	}
	.error {
		color: var(--danger);
	}
	.confirm {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-top: 0.5rem;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}
	@media (max-width: 800px) {
		.tracker {
			right: 8px;
			width: min(360px, calc(100vw - 100px));
			max-height: calc(100vh - 90px);
		}
	}
</style>
