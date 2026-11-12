<script lang="ts">
	import type { State } from './state';

	type Token = State['tokens'][string];
	let {
		token,
		members,
		send,
		close
	}: {
		token: Token;
		members: { account_id: string; display_name: string; role: string }[];
		send: (type: string, payload: unknown) => void;
		close: () => void;
	} = $props();
	let rename = $state('');
	// Edits stay local until sent. A server update resets them.
	let hp = $derived(token.currentHp ?? 0);
	let maxHp = $derived(token.maxHp ?? 0);
	let lightRadius = $derived(token.lightRadius ?? 0);
	let visionRadius = $derived(token.visionRadius ?? 0);
</script>

<div class="token-menu">
	<b>{token.name}</b><input aria-label="New token name" bind:value={rename} placeholder={token.name} /><button
		onclick={() => {
			if (rename.trim()) send('token.update', { id: token.id, name: rename.trim() });
			rename = '';
		}}>Rename</button
	>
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
					})}>×</button
			>
		</div>{/each}<button
		onclick={() =>
			send('token.update', {
				id: token.id,
				auras: [...(token.auras ?? []), { radius: 5, color: '#ffcc66' }]
			})}>Add aura</button
	>
	<button
		onclick={() => {
			send('token.update', {
				id: token.id,
				image: `/tokens/${token.image?.split('/').at(-1) === 'knight.svg' ? 'ranger' : token.image?.split('/').at(-1) === 'ranger.svg' ? 'mage' : 'knight'}.svg`
			});
		}}>Change image</button
	><button
		onclick={() => {
			send('token.update', { id: token.id, hidden: !token.hidden });
		}}>{token.hidden ? 'Show token' : 'Hide token'}</button
	><button
		onclick={() => {
			send('token.remove', { id: token.id });
			close();
		}}>Delete token</button
	>
</div>

<style>
	.token-menu {
		display: grid;
		gap: 7px;
		min-width: 260px;
		max-width: 340px;
		max-height: 100%;
		overflow: auto;
		padding: 12px;
		border: 1px solid var(--surface-table-line);
		border-radius: 14px;
		background: var(--surface-table-scrim);
		color: var(--table-ink);
		backdrop-filter: blur(16px);
		font: 13px system-ui;
	}
	.token-menu input,
	.token-menu select,
	.token-menu button {
		min-width: 0;
		padding: 7px;
		border: 1px solid var(--surface-table-line);
		border-radius: 8px;
		background: var(--surface-table);
		color: inherit;
	}
	.token-menu label {
		display: grid;
		gap: 3px;
	}
	.pair {
		display: flex;
		align-items: end;
		gap: 6px;
	}
	.pair > * {
		flex: 1;
	}
	.token-menu button {
		cursor: pointer;
	}
</style>
