<script module lang="ts">
	import type { SheetModifier } from '#lib/table/state.ts';

	export type RollAction = {
		selector: string;
		label: string;
		expression: string;
		modifiers: SheetModifier[];
		modes: ('' | 'adv' | 'dis')[];
		unavailable?: string;
		hit_dice?: Record<string, number>;
		state?: 'stable' | 'dead';
	};
	export type RollCatalog = {
		revision: number;
		campaign_id: string | null;
		actions: RollAction[];
		private_rolls: boolean;
	};
</script>

<script lang="ts">
	import { deserialize } from '$app/forms';
	import { invalidate } from '$app/navigation';
	import { rollPayload } from '#lib/dice/roller.ts';
	import type { Mode } from '#lib/dice/parse.ts';
	import type { DiceRoll, SheetDetails } from '#lib/table/state.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import SheetRollResult from '#lib/SheetRollResult.svelte';

	// Rolls from the saved sheet. The server resolves every modifier, so the page sends only the field and the dice faces.
	let {
		catalog,
		dirty,
		incompleteEntries,
		busy = $bindable(false)
	}: { catalog: RollCatalog; dirty: boolean; incompleteEntries: boolean; busy?: boolean } = $props();

	const groups = [
		['ability/', 'Ability checks'],
		['save/', 'Saving throws'],
		['skill/', 'Skills'],
		['initiative', 'Initiative'],
		['attacks/', 'Attacks'],
		['spells/', 'Spells'],
		['equipment/', 'Equipment'],
		['features/', 'Features'],
		['proficiencies/', 'Proficiencies'],
		['resources/', 'Resources']
	];
	const sign = (n: number) => (n < 0 ? `−${-n}` : `+${n}`);
	const sum = (a: RollAction) => a.modifiers.reduce((n, m) => n + m.value, 0);

	let mode = $state<Mode>('');
	let hidden = $state(false);
	let error = $state('');
	let result = $state.raw<(DiceRoll & { sheet_details: SheetDetails }) | null>(null);
	let spend = $state<Record<string, number>>({});

	let hitDice = $derived(catalog.actions.find((a) => a.selector === 'hit_dice'));
	let deathSave = $derived(catalog.actions.find((a) => a.selector === 'death_save'));
	let grouped = $derived(
		groups
			.map(([prefix, title]) => ({
				title,
				actions: catalog.actions.filter((a) => a.selector.startsWith(prefix))
			}))
			.filter((g) => g.actions.length)
	);
	let spendTotal = $derived(Object.values(spend).reduce((n, c) => n + (c || 0), 0));

	async function roll(action: RollAction, counts?: Record<string, number>) {
		if (busy || dirty) return;
		busy = true;
		error = '';
		try {
			const url = new URL('?/roll', window.location.href);
			const { revision, campaign_id, private_rolls } = catalog;
			const isHidden = hidden && private_rolls;
			const rollMode = action.modes.includes(mode) ? mode : '';
			const hit_dice = counts && Object.fromEntries(Object.entries(counts).filter(([, n]) => n > 0));
			const expression = hit_dice
				? Object.entries(hit_dice)
						.sort(([a], [b]) => Number(a) - Number(b))
						.map(([s, n]) => `${n}d${s}`)
						.join('+')
				: action.expression;
			const { faces, throws } = await rollPayload(expression, rollMode, false);
			const body = new FormData();
			body.set(
				'roll',
				JSON.stringify({
					revision,
					campaign_id,
					selector: action.selector,
					hit_dice,
					mode: rollMode,
					hidden: isHidden,
					faces,
					throws
				})
			);
			const response = await fetch(url, {
				method: 'POST',
				body,
				headers: { 'x-sveltekit-action': 'true' }
			});
			const outcome = deserialize(await response.text());
			if (outcome.type === 'success') {
				result = (outcome.data as { rolled: { roll: DiceRoll & { sheet_details: SheetDetails } } }).rolled
					.roll;
				if (result.sheet_details.health) {
					spend = {};
					await invalidate(`app:${url.pathname}`);
				}
			} else if (outcome.type === 'failure') {
				error = String(outcome.data?.rollError ?? 'The roll failed.');
				if (outcome.status === 409) {
					spend = {};
					await invalidate(`app:${url.pathname}`);
				}
			} else error = 'The roll failed. Reload the page and try again.';
		} catch (e) {
			error = e instanceof Error ? e.message : 'The roll failed.';
		} finally {
			busy = false;
		}
	}
</script>

{#snippet rollButton(action: RollAction)}
	<li>
		<Button
			variant="secondary"
			disabled={busy || dirty || !!action.unavailable}
			aria-describedby={action.unavailable ? `why-${action.selector}` : undefined}
			onclick={() => roll(action)}
		>
			<span>{action.label}</span>
			<span class="value">{action.modes.length > 1 ? sign(sum(action)) : action.expression}</span>
		</Button>
		{#if action.unavailable}<p class="why" id="why-{action.selector}">{action.unavailable}</p>{/if}
	</li>
{/snippet}

<section class="sheet-rolls" aria-labelledby="sheet-rolls-title" aria-busy={busy}>
	<h2 id="sheet-rolls-title">Roll from sheet</h2>
	<div class="options">
		<Segmented
			name="roll-mode"
			legend="Roll mode for d20 rolls"
			options={[
				{ value: '', label: 'Normal' },
				{ value: 'adv', label: 'Advantage', short: 'Adv.' },
				{ value: 'dis', label: 'Disadvantage', short: 'Dis.' }
			]}
			value={mode}
			onchange={(v) => (mode = v as Mode)}
		/>
		{#if catalog.private_rolls}
			<span class="private"
				><Switch label="Private roll" checked={hidden} onchange={(v) => (hidden = v)} />Private roll</span
			>
		{/if}
	</div>
	{#if incompleteEntries}
		<p class="why">Name or remove incomplete rows before rolling.</p>
	{:else if dirty}
		<p class="why">Rolls wait until the sheet is saved.</p>
	{/if}
	{#if !catalog.campaign_id}<p class="why">This sheet has no campaign. Only you see its rolls.</p>{/if}
	<div class="status" role="status">
		{#if busy}<p class="why">Rolling…</p>{:else if result}<SheetRollResult roll={result} />{/if}
	</div>
	{#if error}<Alert>{error}</Alert>{/if}

	{#each grouped as group (group.title)}
		<h3>{group.title}</h3>
		<ul>
			{#each group.actions as action (action.selector)}{@render rollButton(action)}{/each}
		</ul>
	{/each}

	<h3>Health</h3>
	{#if hitDice}
		<fieldset class="hit-dice" disabled={busy || dirty || !!hitDice.unavailable}>
			<legend>Hit Dice</legend>
			{#if hitDice.unavailable}<p class="why">{hitDice.unavailable}</p>{:else}
				{#each Object.entries(hitDice.hit_dice ?? {}) as [sides, left] (sides)}
					<label
						>d{sides} <span class="why">({left} left)</span><input
							type="number"
							min="0"
							max={left}
							inputmode="numeric"
							bind:value={spend[sides]}
						/></label
					>
				{/each}
				<Button variant="secondary" disabled={spendTotal < 1} onclick={() => roll(hitDice, spend)}
					>Spend Hit Dice</Button
				>
			{/if}
		</fieldset>
	{/if}
	{#if deathSave}<ul>
			{@render rollButton(deathSave)}
		</ul>{/if}
</section>

<style>
	.sheet-rolls {
		display: grid;
		gap: var(--space-2);
		margin-block: var(--space-5);
		overflow-wrap: anywhere;
	}
	h2,
	h3 {
		margin: 0;
	}
	h3 {
		margin-top: var(--space-2);
		font-size: var(--text-base);
	}
	.options {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}
	.private {
		display: inline-flex;
		align-items: center;
		font-size: var(--text-sm);
	}
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		gap: var(--space-1);
		align-content: start;
	}
	.value {
		flex: none;
		font-variant-numeric: tabular-nums;
	}
	.why {
		margin: 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.hit-dice {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-2) var(--space-3);
		margin: 0;
		padding: 0;
		border: 0;
	}
	.hit-dice legend {
		margin-bottom: var(--space-2);
		padding: 0;
		font-weight: var(--weight-medium);
	}
	.hit-dice label {
		display: grid;
		gap: var(--space-1);
	}
	.hit-dice input {
		width: 6rem;
	}
</style>
