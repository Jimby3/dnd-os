<script lang="ts">
	import { newId, type Combat, type Token } from './state';
	let { combat, tokens, role, accountId, send }: { combat: Combat; tokens: Token[]; role: 'dm' | 'player'; accountId: string; send: (type: string, payload: unknown) => void } = $props();
	let name = $state(''); let init = $state(0); let tokenId = $state(''); let hidden = $state(false); let hiddenTouched = $state(false);
	let conditionById = $state<Record<string, string>>({}); let roundsById = $state<Record<string, number>>({});
	const conditions = ['Blinded','Charmed','Deafened','Exhaustion','Frightened','Grappled','Incapacitated','Invisible','Paralyzed','Petrified','Poisoned','Prone','Restrained','Stunned','Unconscious','Custom'];
	const canEdit = (owner: string) => role === 'dm' || owner === accountId;
	function add() { if (!name.trim()) return; send('combat.add', { id: newId(), name: name.trim(), init: Number(init), ...(role === 'dm' ? { tokenId: tokenId || undefined, ...(hiddenTouched ? { hidden } : {}) } : {}) }); name = ''; hidden = false; hiddenTouched = false; }
	function setCondition(id: string) { const condition = conditionById[id]; if (!condition) return; const entry = combat.entries.find((item) => item.id === id); if (!entry) return; const label = condition === 'Custom' ? prompt('Condition name')?.trim() : condition; if (!label) return; send('combat.conditions', { id, conditions: [...entry.conditions, { label, rounds: Number(roundsById[id] ?? 0) }] }); conditionById[id] = ''; roundsById[id] = 0; }
</script>
<details class="tracker" class:dm={role === 'dm'} open>
	<summary>Initiative {#if combat.round > 0}<span>Round {combat.round}</span>{/if}</summary>
	{#if combat.masked}<p class="masked">DM turn</p>{/if}
	<ol>{#each combat.entries as entry, index (entry.id)}
		<li class:active={entry.id === combat.active}>
			<div class="line"><b>{entry.name}</b><span>{entry.init}</span>{#if entry.hidden && role === 'dm'}<small>Hidden</small>{/if}</div>
			{#if entry.conditions.length}<div class="conditions">{#each entry.conditions as item, conditionIndex}<span>{item.label}{item.rounds > 0 ? ` · ${item.rounds}` : ''}{#if canEdit(entry.owner)} <button aria-label="Remove {item.label} from {entry.name}" onclick={() => send('combat.conditions', { id: entry.id, conditions: entry.conditions.filter((_, i) => i !== conditionIndex) })}>×</button>{/if}</span>{/each}</div>{/if}
			{#if canEdit(entry.owner)}
			<div class="actions">
				{#if role === 'dm'}<button aria-label="Move {entry.name} up" disabled={index === 0 || combat.entries[index - 1].init !== entry.init} onclick={() => send('combat.move', { id: entry.id, dir: -1 })}>↑</button><button aria-label="Move {entry.name} down" disabled={index === combat.entries.length - 1 || combat.entries[index + 1].init !== entry.init} onclick={() => send('combat.move', { id: entry.id, dir: 1 })}>↓</button><select aria-label="Token for {entry.name}" value={entry.tokenId ?? ''} onchange={(event) => send('combat.update', { id: entry.id, tokenId: event.currentTarget.value })}><option value="">No token</option>{#each tokens as token}<option value={token.id}>{token.name}</option>{/each}</select><button onclick={() => send('combat.update', { id: entry.id, hidden: !entry.hidden })}>{entry.hidden ? 'Reveal' : 'Hide'}</button>{/if}
				<button onclick={() => { const nextName = prompt('Name', entry.name); const nextInit = prompt('Initiative', String(entry.init)); if (nextName?.trim() && nextInit !== null && Number.isFinite(Number(nextInit))) send('combat.update', { id: entry.id, name: nextName.trim(), init: Number(nextInit) }); }}>Edit</button>
				<button onclick={() => send('combat.remove', { id: entry.id })}>Remove</button>
				<select aria-label="Condition for {entry.name}" bind:value={conditionById[entry.id]}><option value="">Condition</option>{#each conditions as item}<option>{item}</option>{/each}</select>
				<input aria-label="Condition rounds for {entry.name}" type="number" min="0" bind:value={roundsById[entry.id]} />
				<button onclick={() => setCondition(entry.id)}>Add</button>
				{#if entry.conditions.length}<button onclick={() => send('combat.conditions', { id: entry.id, conditions: [] })}>Clear conditions</button>{/if}
			</div>{/if}
		</li>
	{/each}</ol>
	<form onsubmit={(event) => { event.preventDefault(); add(); }}><input aria-label="Combatant name" placeholder="Name" bind:value={name} required /><input aria-label="Initiative" type="number" bind:value={init} /><button>Add</button></form>
	{#if role === 'dm'}<div class="actions"><select aria-label="Link token" bind:value={tokenId}><option value="">No token</option>{#each tokens as token}<option value={token.id}>{token.name}</option>{/each}</select><label><input type="checkbox" bind:checked={hidden} onchange={() => hiddenTouched = true} /> Hidden</label></div><div class="actions"><button onclick={() => send('combat.turn', { action: 'start' })}>Start</button><button onclick={() => send('combat.turn', { action: 'prev' })}>Previous</button><button onclick={() => send('combat.turn', { action: 'next' })}>Next</button><button onclick={() => send('combat.turn', { action: 'end' })}>End</button><button onclick={() => send('combat.clear', {})}>Clear list</button></div>{:else if combat.entries.some((entry) => entry.id === combat.active && entry.owner === accountId)}<button onclick={() => send('combat.turn', { action: 'next' })}>End turn</button>{/if}
</details>
<style>
	.tracker{position:absolute;z-index:3;right:18px;top:70px;width:min(330px,calc(100vw - 36px));max-height:calc(100vh - 90px);overflow:auto;padding:12px;border:1px solid #ffffff2a;border-radius:14px;background:#0d0f1ddd;color:#e8eaf6;backdrop-filter:blur(16px);font:13px system-ui}
	@media(max-width:600px){.tracker{top:148px;max-height:calc(100vh - 166px)}.tracker.dm{right:8px;width:calc(100vw - 108px)}}
	summary{cursor:pointer;font-weight:700}summary span{float:right;color:#c7cbe0}ol{padding-left:24px}li{margin:8px 0;padding:8px;border-radius:8px;background:#171a2a}.active{outline:2px solid #facc15}.line,.actions,form{display:flex;align-items:center;gap:5px;flex-wrap:wrap}.line span{margin-left:auto}.conditions{display:flex;gap:4px;flex-wrap:wrap;margin-top:5px}.conditions span,small{padding:2px 5px;border-radius:6px;background:#ffffff18}.actions,form{margin-top:7px}button,input,select{max-width:100%;padding:5px;border:1px solid #ffffff28;border-radius:7px;background:#171a2a;color:inherit}button{cursor:pointer}.masked{padding:7px;background:#4c1d1d;border-radius:7px}
</style>
