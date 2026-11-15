<script lang="ts">
	import { X } from '@lucide/svelte';
	import { builtin, loadBuiltin } from './builtin.svelte';
	import type { State } from './state';

	type Token = State['tokens'][string];
	let {
		campaign,
		token,
		members,
		send,
		close
	}: {
		campaign: string;
		token: Token;
		members: { account_id: string; display_name: string; role: string }[];
		send: (type: string, payload: unknown) => void;
		close: () => void;
	} = $props();
	let rename = $state('');
	let picking = $state(false);
	$effect(() => {
		if (picking) void loadBuiltin(campaign);
	});
	// Edits stay local until sent. A server update resets them.
	let hp = $derived(token.currentHp ?? 0);
	let maxHp = $derived(token.maxHp ?? 0);
	let lightRadius = $derived(token.lightRadius ?? 0);
	let visionRadius = $derived(token.visionRadius ?? 0);
</script>

<div class="token-menu">
	<h2>{token.name}</h2>
	<div class="pair">
		<input aria-label="New token name" bind:value={rename} placeholder={token.name} /><button
			onclick={() => {
				if (rename.trim()) send('token.update', { id: token.id, name: rename.trim() });
				rename = '';
			}}>Rename</button
		>
	</div>
	<label
		>Owner<select
			value={token.ownerAccountId ?? ''}
			onchange={(e) => send('token.update', { id: token.id, ownerAccountId: e.currentTarget.value })}
			><option value="">Unassigned</option
			>{#each members.filter((member) => member.role === 'player') as member (member.account_id)}<option
					value={member.account_id}>{member.display_name}</option
				>{/each}</select
		></label
	>
	<div class="pair">
		<label
			>Current HP<input
				type="number"
				min="0"
				max={maxHp}
				bind:value={hp}
				onchange={() =>
					send('token.update', { id: token.id, currentHp: Math.min(Number(hp), Number(maxHp)) })}
			/></label
		><label
			>Max HP<input
				type="number"
				min="0"
				bind:value={maxHp}
				onchange={() => {
					maxHp = Math.max(0, Number(maxHp));
					hp = Math.min(Number(hp), Number(maxHp));
					send('token.update', { id: token.id, currentHp: Number(hp), maxHp: Number(maxHp) });
				}}
			/></label
		>
	</div>
	<label
		>Light radius (squares)<input
			type="number"
			min="0"
			step="0.5"
			bind:value={lightRadius}
			onchange={() => send('token.update', { id: token.id, lightRadius: Number(lightRadius) })}
		/></label
	><label
		>Vision radius (squares)<input
			type="number"
			min="0"
			step="0.5"
			bind:value={visionRadius}
			onchange={() => send('token.update', { id: token.id, visionRadius: Number(visionRadius) })}
		/></label
	>
	<h3>Auras</h3>
	{#each token.auras ?? [] as aura, index (index)}<div class="pair">
			<label
				>Radius<input
					type="number"
					min="0"
					step="0.5"
					value={aura.radius}
					onchange={(e) =>
						send('token.update', {
							id: token.id,
							auras: (token.auras ?? []).map((item, i) =>
								i === index ? { ...item, radius: e.currentTarget.valueAsNumber } : item
							)
						})}
				/></label
			><label
				>Color<input
					type="color"
					value={aura.color}
					onchange={(e) =>
						send('token.update', {
							id: token.id,
							auras: (token.auras ?? []).map((item, i) =>
								i === index ? { ...item, color: e.currentTarget.value } : item
							)
						})}
				/></label
			><button
				aria-label="Remove aura"
				onclick={() =>
					send('token.update', {
						id: token.id,
						auras: (token.auras ?? []).filter((_, i) => i !== index)
					})}><X aria-hidden="true" /></button
			>
		</div>{/each}<button
		onclick={() =>
			send('token.update', {
				id: token.id,
				auras: [...(token.auras ?? []), { radius: 5, color: '#ffcc66' }]
			})}>Add aura</button
	>
	<button aria-expanded={picking} onclick={() => (picking = !picking)}>Change image</button>
	{#if picking}<ul class="images" aria-label="Token images">
			{#each builtin.tokens as item (item.id)}<li>
					<button
						aria-label="Use {item.name} image"
						aria-pressed={token.image === item.thumb_url}
						onclick={() => send('token.update', { id: token.id, image: item.thumb_url })}
						><img src={item.thumb_url} alt="" /></button
					>
				</li>{/each}
		</ul>{/if}<button
		onclick={() => {
			send('token.update', { id: token.id, hidden: !token.hidden });
		}}>{token.hidden ? 'Show token' : 'Hide token'}</button
	><button
		class="danger"
		onclick={() => {
			send('token.remove', { id: token.id });
			close();
		}}>Delete token</button
	>
</div>

<style>
	.token-menu {
		display: grid;
		gap: var(--space-2);
	}
	h3 {
		margin: var(--space-1) 0 0;
	}
	.token-menu input,
	.token-menu select,
	.token-menu button {
		min-width: 0;
		min-height: var(--table-control-size);
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		font-size: var(--text-sm);
	}
	.token-menu input[type='color'] {
		padding: var(--space-1);
	}
	.token-menu label {
		display: grid;
		gap: var(--space-1);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-medium);
	}
	.pair {
		display: flex;
		align-items: end;
		gap: var(--space-2);
	}
	.pair > * {
		flex: 1;
	}
	.pair > button {
		flex: none;
	}
	.token-menu button {
		cursor: pointer;
	}
	.pair > button {
		display: grid;
		place-items: center;
	}
	.pair :global(svg) {
		width: 1rem;
		height: 1rem;
	}
	.token-menu .danger {
		color: var(--danger);
	}
	.images {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--table-control-size), 1fr));
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.images button {
		inline-size: 100%;
		padding: var(--space-1);
	}
	.images button[aria-pressed='true'] {
		outline: 2px solid var(--table-accent);
	}
	.images img {
		inline-size: 100%;
		block-size: auto;
	}
	@media (hover: hover) {
		.token-menu button:hover {
			background: var(--table-control-active);
		}
	}
</style>
