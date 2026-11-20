<script lang="ts">
	import type { DiceRoll, SheetDetails } from '#lib/table/state.ts';
	import { healthOutcome, sign } from '#lib/sheet/rollView.ts';

	// The breakdown of a sheet roll: field, faces, kept die, each modifier, total, and any health change.
	let { roll }: { roll: DiceRoll & { sheet_details: SheetDetails } } = $props();

	let details = $derived(roll.sheet_details);
	let health = $derived(details.health);
	let outcome = $derived(healthOutcome(details));
	const dropped = (i: number) => !!roll.mode && i !== roll.kept_index;
</script>

<div class="sheet-roll">
	<p class="field"><b>{details.label}</b> <span>{details.character_name}</span></p>
	<p class="line">
		<span class="faces" aria-label="Dice {roll.dice.join(', ')}">
			{#each roll.dice as face, i (i)}<span
					class={['face', { dropped: dropped(i), kept: !!roll.mode && !dropped(i) }]}>{face}</span
				>{/each}
		</span>
		{#each details.modifiers as m (m.label)}<span class="mod">{sign(m.value)} {m.label}</span>{/each}
		<b class="total" aria-label="Total {roll.total}">= {roll.total}</b>
	</p>
	{#if roll.mode}<p class="note">
			{roll.mode === 'adv' ? 'Advantage' : 'Disadvantage'}: kept {roll.dice[roll.kept_index ?? 0]}.
		</p>{/if}
	{#if health?.contributions}<p class="note">
			Healing per die: {health.contributions.join(' + ')} = {roll.total} HP.
		</p>{/if}
	{#if outcome}<p class={['health', health?.outcome]}>{outcome}</p>{/if}
</div>

<style>
	.sheet-roll {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	p {
		margin: 0;
	}
	.field {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
		align-items: baseline;
	}
	.field b {
		font-weight: var(--weight-medium);
	}
	.field span,
	.note,
	.mod {
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}
	.faces {
		display: inline-flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}
	.face {
		min-width: 1.8em;
		padding: 0 var(--space-1);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-sm);
		font-variant-numeric: tabular-nums;
		text-align: center;
	}
	.face.kept {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
		font-weight: var(--weight-bold);
	}
	.face.dropped {
		color: var(--ink-muted);
		text-decoration: line-through;
	}
	.total {
		font: var(--weight-bold) var(--text-xl) / 1.1 var(--font);
		font-variant-numeric: tabular-nums;
	}
	.health {
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.health.dead {
		color: var(--danger);
	}
	.health.stable,
	.health.revived {
		color: var(--success);
	}
</style>
