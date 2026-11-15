<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { Plus } from '@lucide/svelte';
	import { onMount } from 'svelte';
	import { newId, type Combat, type Token } from './state';
	import InitiativeRow from './InitiativeRow.svelte';
	let {
		combat,
		tokens,
		role,
		accountId,
		canCombat = true,
		send,
		hoverToken,
		locate
	}: {
		combat: Combat;
		tokens: Token[];
		role: 'dm' | 'player';
		accountId: string;
		canCombat?: boolean;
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
	// The add form opens only on request.
	let adding = $state(false);
	let activeName = $derived(combat.entries.find((entry) => entry.id === combat.active)?.name ?? 'DM turn');
	let fighting = $derived(combat.round > 0);
	let mine = $derived(
		role === 'player' &&
			!combat.masked &&
			combat.entries.some((entry) => entry.id === combat.active && entry.owner === accountId)
	);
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

<section class="tracker" aria-labelledby="initiative-title">
	<h2 id="initiative-title">Initiative</h2>
	<p class="state">
		{#if !fighting}Not in combat{:else if combat.masked}Round {combat.round}, DM turn{:else}Round {combat.round},
			{activeName}{/if}
	</p>
	{#if !canCombat && role === 'player'}<p class="muted">Combat actions are off.</p>{/if}
	{#if mine}<p class="turn">
			Your turn <Button
				size="sm"
				onclick={() => send('combat.turn', { action: 'next' })}
				disabled={!canCombat}>End turn</Button
			>
		</p>{:else if fighting && combat.masked}<p class="turn">DM turn</p>{/if}
	{#if combat.entries.length}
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
	{:else}
		<p class="empty">{dm ? 'No one is in the order yet. Add tokens or a name.' : 'No combat right now.'}</p>
	{/if}
	{#if canCombat}
		{#if adding}
			<form
				class="add"
				aria-label="Add combatant"
				onsubmit={(event) => {
					event.preventDefault();
					add();
				}}
			>
				<div class="pair">
					<label class="grow"
						>Name<input
							aria-label="Combatant name"
							placeholder="Name"
							bind:value={name}
							required
							{@attach (el) => el.focus()}
						/></label
					><label class="init"
						>Initiative<input aria-label="Add initiative" type="number" bind:value={init} /></label
					>
				</div>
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
					><label class="check"><input type="checkbox" bind:checked={hidden} />Hidden from players</label
					>{/if}
				<div class="actions">
					<Button type="submit" size="sm">Add</Button><Button
						variant="ghost"
						size="sm"
						onclick={() => (adding = false)}>Done</Button
					>
				</div>
			</form>
		{:else}
			<Button variant="ghost" size="sm" class="add-toggle" onclick={() => (adding = true)}
				><Plus size={16} aria-hidden="true" />Add combatant</Button
			>
		{/if}
		{#if dm}
			<div class="actions controls">
				{#if !fighting}<Button
						size="sm"
						disabled={!combat.entries.length}
						onclick={() => send('combat.turn', { action: 'start' })}>Start combat</Button
					><Button variant="secondary" size="sm" disabled={!tokens.length} onclick={addAll}
						>Add all tokens</Button
					>{:else}<Button
						variant="secondary"
						size="sm"
						onclick={() => send('combat.turn', { action: 'prev' })}>Previous</Button
					><Button size="sm" onclick={() => send('combat.turn', { action: 'next' })}>Next turn</Button><Button
						variant="secondary"
						size="sm"
						onclick={() => (confirm = 'end')}>End combat</Button
					>{/if}{#if combat.entries.length}<Button
						variant="ghost"
						size="sm"
						onclick={() => (confirm = 'clear')}>Clear list</Button
					>{/if}
			</div>
			{#if confirm}<div
					class="confirm"
					role="alertdialog"
					aria-label={confirm === 'end' ? 'End combat' : 'Clear list'}
				>
					<span>{confirm === 'end' ? 'End combat?' : 'Clear the list?'}</span>
					<Button
						variant="danger"
						size="sm"
						onclick={() => {
							send(
								confirm === 'end' ? 'combat.turn' : 'combat.clear',
								confirm === 'end' ? { action: 'end' } : {}
							);
							confirm = '';
						}}>Confirm</Button
					><Button variant="ghost" size="sm" onclick={() => (confirm = '')}>Cancel</Button>
				</div>{/if}
		{/if}
	{/if}
</section>

<style>
	.tracker {
		display: grid;
		gap: var(--space-2);
	}
	p {
		margin: 0;
	}
	.state {
		margin-top: calc(-1 * var(--space-2));
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.empty,
	.muted {
		color: var(--ink-muted);
	}
	ol {
		margin: 0;
		padding: 0;
	}
	.turn {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--accent);
		border-radius: var(--radius-md);
		font-weight: var(--weight-medium);
	}
	.add {
		gap: var(--space-2);
		padding: var(--space-2);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
	}
	.pair {
		display: flex;
		gap: var(--space-2);
	}
	.grow {
		flex: 1;
	}
	.init {
		width: 6rem;
	}
	label {
		font-weight: var(--weight-medium);
		font-size: var(--text-xs);
		color: var(--ink-muted);
	}
	label input,
	label select {
		min-height: var(--table-control-size);
		padding-block: var(--space-1);
		color: var(--ink);
		font-size: var(--text-sm);
	}
	.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		color: var(--ink);
		font-size: var(--text-sm);
	}
	.actions,
	.confirm {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}
	.controls {
		padding-top: var(--space-2);
		border-top: 1px solid var(--line);
	}
	.confirm span {
		margin-inline-end: auto;
	}
	.tracker :global(.add-toggle) {
		justify-self: start;
	}
</style>
