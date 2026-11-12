<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { CombatEntry, Token } from './state';
	let {
		entry,
		index,
		entries,
		tokens,
		role,
		editable,
		accountId,
		activeId,
		open,
		setOpen,
		hovering,
		locate,
		send
	}: {
		entry: CombatEntry;
		index: number;
		entries: CombatEntry[];
		tokens: Token[];
		role: 'dm' | 'player';
		editable: boolean;
		accountId: string;
		activeId: string;
		open: boolean;
		setOpen: (open: boolean) => void;
		hovering: (id: string | null) => void;
		locate: (token: Token) => void;
		send: (type: string, payload: unknown) => void;
	} = $props();
	let init = $state(0);
	let name = $state('');
	let custom = $state('');
	let rounds = $state('');
	let confirm = $state('');
	let item: HTMLLIElement;
	const conditions = [
		'Blinded',
		'Charmed',
		'Deafened',
		'Exhaustion',
		'Frightened',
		'Grappled',
		'Incapacitated',
		'Invisible',
		'Paralyzed',
		'Petrified',
		'Poisoned',
		'Prone',
		'Restrained',
		'Stunned',
		'Unconscious'
	];
	$effect(() => {
		init = entry.init;
		name = entry.name;
		if (entry.id === activeId) item?.scrollIntoView({ block: 'nearest' });
	});
	function commitInit() {
		if (Number.isFinite(Number(init)) && Number(init) !== entry.init)
			send('combat.update', { id: entry.id, init: Number(init) });
	}
	function setName() {
		if (name.trim() && name.trim() !== entry.name) send('combat.update', { id: entry.id, name: name.trim() });
	}
	function addCondition(label: string) {
		send('combat.conditions', {
			id: entry.id,
			conditions: [...entry.conditions, { label, rounds: Number(rounds) || 0 }]
		});
		custom = '';
		rounds = '';
	}
	function removeCondition(index: number) {
		send('combat.conditions', { id: entry.id, conditions: entry.conditions.filter((_, i) => i !== index) });
	}
	let linkedToken = $derived(tokens.find((token) => token.id === entry.tokenId));
</script>

<li
	bind:this={item}
	class:current={entry.id === activeId}
	onmouseenter={() => hovering(entry.tokenId ?? null)}
	onmouseleave={() => hovering(null)}
>
	<div class="row">
		<button class="expand" aria-expanded={open} onclick={() => setOpen(!open)}>{entry.name}</button>
		{#if editable}<input
				aria-label="Initiative for {entry.name}"
				type="number"
				bind:value={init}
				onblur={commitInit}
				onkeydown={(event) => event.key === 'Enter' && (event.currentTarget as HTMLInputElement).blur()}
			/>{:else}<span class="init">{entry.init}</span>{/if}
		{#if role === 'dm' && entry.hidden}<span class="chip">Hidden</span>{/if}
		{#if role === 'player' && entry.owner === accountId}<span class="chip">You</span>{/if}
		{#if linkedToken && (!linkedToken.hidden || role === 'dm')}<Button
				variant="secondary"
				size="sm"
				aria-label="Locate {entry.name}"
				onclick={() => locate(linkedToken!)}>⌖</Button
			>{/if}
	</div>
	{#if entry.conditions.length}<div class="chips">
			{#each entry.conditions as condition, i (i)}<span class="chip"
					>{condition.label}{condition.rounds > 0 ? ` · ${condition.rounds}` : ''}{#if editable}<button
							aria-label="Remove {condition.label} from {entry.name}"
							onclick={() => removeCondition(i)}>×</button
						>{/if}</span
				>{/each}
		</div>{/if}
	{#if open && editable}<section aria-label="Edit {entry.name}">
			<label
				>Name<input
					aria-label="Name for {entry.name}"
					bind:value={name}
					onblur={setName}
					onkeydown={(event) => event.key === 'Enter' && (event.currentTarget as HTMLInputElement).blur()}
				/></label
			>
			{#if role === 'dm'}
				<label
					>Token<select
						aria-label="Token for {entry.name}"
						value={entry.tokenId ?? ''}
						onchange={(event) => send('combat.update', { id: entry.id, tokenId: event.currentTarget.value })}
						><option value="">No token</option>{#each tokens as token (token.id)}<option value={token.id}
								>{token.name}</option
							>{/each}</select
					></label
				>
				<Button
					variant="secondary"
					onclick={() => send('combat.update', { id: entry.id, hidden: !entry.hidden })}
					>{entry.hidden ? 'Reveal' : 'Hide'}</Button
				>
				<div class="actions">
					<Button
						variant="secondary"
						disabled={index === 0 || entries[index - 1].init !== entry.init}
						aria-label="Move {entry.name} up"
						onclick={() => send('combat.move', { id: entry.id, dir: -1 })}>↑</Button
					><Button
						variant="secondary"
						disabled={index === entries.length - 1 || entries[index + 1].init !== entry.init}
						aria-label="Move {entry.name} down"
						onclick={() => send('combat.move', { id: entry.id, dir: 1 })}>↓</Button
					>
				</div>
			{/if}
			<div class="condition-grid" aria-label="Add condition">
				{#each conditions as condition (condition)}<Button
						size="sm"
						variant="secondary"
						onclick={() => addCondition(condition)}>{condition}</Button
					>{/each}
			</div>
			<label
				>Custom condition<input aria-label="Custom condition for {entry.name}" bind:value={custom} /></label
			><label
				>Rounds<input
					aria-label="Condition rounds for {entry.name}"
					type="number"
					min="0"
					bind:value={rounds}
				/></label
			><Button variant="secondary" disabled={!custom.trim()} onclick={() => addCondition(custom.trim())}
				>Add custom condition</Button
			>
			{#if entry.conditions.length}<Button
					variant="secondary"
					onclick={() => send('combat.conditions', { id: entry.id, conditions: [] })}>Clear conditions</Button
				>{/if}
			<Button variant="danger" onclick={() => (confirm = 'remove')}>Remove</Button>
			{#if confirm === 'remove'}<div class="confirm">
					Remove {entry.name}?
					<Button variant="danger" onclick={() => send('combat.remove', { id: entry.id })}
						>Confirm remove</Button
					><Button variant="secondary" onclick={() => (confirm = '')}>Cancel</Button>
				</div>{/if}
		</section>{/if}
</li>

<style>
	li {
		list-style: none;
		margin: 0.45rem 0;
		padding: 0.55rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		background: var(--paper-raised);
	}
	li.current {
		outline: 2px solid var(--accent);
	}
	.row,
	.chips,
	.actions,
	.confirm {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		flex-wrap: wrap;
	}
	.row input {
		width: 4.5rem;
	}
	.expand {
		flex: 1;
		text-align: left;
		background: transparent;
		color: var(--ink);
		border-color: transparent;
		padding: 0.3rem;
	}
	.init {
		min-width: 2rem;
		text-align: center;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 0.2rem;
		border-radius: 999px;
		padding: 0.1rem 0.5rem;
		background: var(--paper-deep);
		font-size: 0.85em;
	}
	.chip button {
		min-height: 1.2rem;
		padding: 0 0.2rem;
		background: transparent;
		color: var(--ink);
		border: 0;
	}
	.chips {
		margin-top: 0.35rem;
	}
	section {
		display: grid;
		gap: 0.55rem;
		padding-top: 0.65rem;
	}
	.condition-grid {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
	}
</style>
