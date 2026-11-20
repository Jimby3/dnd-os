<script lang="ts">
	import { getAbortSignal } from 'svelte';
	import { rollPayload } from '#lib/dice/roller.ts';
	import type { Mode } from '#lib/dice/parse.ts';
	import type { Sheet } from '#lib/sheet/sheet.svelte.ts';
	import Stepper from '#lib/sheet/Stepper.svelte';
	import {
		actionGroups,
		checkGroups,
		hitDiceExpression,
		sign,
		total,
		type RollAction,
		type RollCatalog
	} from '#lib/sheet/rollView.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toast } from './toast.svelte.ts';

	// Rolls from a saved character sheet. The server builds each roll from the sheet,
	// so the panel sends only the field and the dice faces. The dice overlay and history show the result.
	let { sheets, isDM }: { sheets: { id: string; name: string }[]; isDM: boolean } = $props();

	let selected = $derived(sheets[0]?.id ?? '');
	let mode = $state<Mode>('');
	let hidden = $state(false);
	let view = $state<'checks' | 'actions' | 'health'>('checks');
	let busy = $state(false);
	let failed = $state(false);
	let catalog = $state.raw<RollCatalog | null>(null);
	let sheet = $state.raw<Sheet | null>(null);
	let spend = $state<Record<string, number>>({});
	// Each change reloads the sheet and its roll catalog.
	let version = $state(0);

	$effect(() => {
		const id = selected;
		void version;
		const signal = getAbortSignal();
		failed = false;
		const get = (path: string) =>
			fetch(path, { signal }).then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))));
		Promise.all([get(`/api/characters/${id}`), get(`/api/characters/${id}/rolls`)])
			.then(([s, c]: [Sheet, RollCatalog]) => {
				sheet = s;
				catalog = c;
			})
			.catch(() => {
				if (!signal.aborted) failed = true;
			});
	});
	function choose(id: string) {
		selected = id;
		sheet = catalog = null;
		spend = {};
	}

	let loaded = $derived(sheet?.id === selected && catalog ? { sheet, catalog } : null);
	let actions = $derived(catalog?.actions ?? []);
	let checks = $derived(checkGroups(actions));
	let attacks = $derived(actionGroups(actions));
	let hitDice = $derived(actions.find((a) => a.selector === 'hit_dice'));
	let deathSave = $derived(actions.find((a) => a.selector === 'death_save'));
	let spendTotal = $derived(Object.values(spend).reduce((n, c) => n + (c || 0), 0));
	// A grid tile sits under its group title, so it drops the repeated word.
	const short = (a: RollAction) => a.label.replace(/ (check|save)$/, '');

	async function roll(action: RollAction, event?: MouseEvent, counts?: Record<string, number>) {
		if (busy || !catalog) return;
		const want: Mode = event?.shiftKey ? 'adv' : event?.altKey ? 'dis' : mode;
		const rollMode = action.modes.includes(want) ? want : '';
		const hit_dice = counts && Object.fromEntries(Object.entries(counts).filter(([, n]) => n > 0));
		const expression = hit_dice ? hitDiceExpression(hit_dice) : action.expression;
		// Read the sheet before the dice settle: the DM may pick another sheet meanwhile.
		const id = selected;
		const { revision, campaign_id, private_rolls } = catalog;
		busy = true;
		try {
			const { faces, throws } = await rollPayload(expression, rollMode, false);
			const response = await fetch(`/api/characters/${id}/rolls`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					revision,
					campaign_id,
					selector: action.selector,
					hit_dice,
					mode: rollMode,
					hidden: hidden && private_rolls,
					faces,
					throws
				})
			});
			const body = await response.json().catch(() => ({}));
			if (response.ok) {
				if (body.roll?.sheet_details?.health) {
					spend = {};
					version++;
				}
			} else if (response.status === 403) toast('You cannot roll right now.', 'error');
			else if (response.status === 409) {
				toast('The sheet changed. Try again.', 'error');
				spend = {};
				version++;
			} else toast(String(body.error ?? 'The roll failed.'), 'error');
		} catch (e) {
			toast(e instanceof Error && e.message ? e.message : 'The roll failed.', 'error');
		} finally {
			busy = false;
			mode = '';
		}
	}
</script>

{#snippet rollButton(action: RollAction, tile = false)}
	<li>
		<Button
			variant="secondary"
			class={['roll', { tile }]}
			disabled={busy || !!action.unavailable}
			aria-describedby={action.unavailable ? `why-${action.selector}` : undefined}
			onclick={(e) => roll(action, e)}
		>
			{#if tile}
				<span class="name small"
					><span class="sr-only">{action.label}</span><span aria-hidden="true">{short(action)}</span></span
				>
			{:else}
				<span class="name">{action.label}</span>
			{/if}
			<span class={['value', { big: tile }]}
				>{action.modes.length > 1 ? sign(total(action)) : action.expression}</span
			>
		</Button>
		{#if action.unavailable}<p class="why" id="why-{action.selector}">{action.unavailable}</p>{/if}
	</li>
{/snippet}

{#snippet groups(list: ReturnType<typeof checkGroups>)}
	{#each list as group (group.title)}
		<h3>{group.title}</h3>
		<ul class={{ grid: group.prefix === 'ability/' || group.prefix === 'save/' }}>
			{#each group.actions as action (action.selector)}
				{@render rollButton(action, group.prefix === 'ability/' || group.prefix === 'save/')}
			{/each}
		</ul>
	{/each}
{/snippet}

<div class="character" aria-busy={busy}>
	<h2>Character</h2>
	{#if isDM && sheets.length > 1}
		<Field label="Rolling for" forId="character-sheet">
			<select id="character-sheet" value={selected} onchange={(e) => choose(e.currentTarget.value)}>
				{#each sheets as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
			</select>
		</Field>
	{/if}

	{#if failed}
		<EmptyState>
			<p>Could not load the character.</p>
			<Button variant="secondary" size="sm" onclick={() => version++}>Retry</Button>
		</EmptyState>
	{:else if !loaded}
		<p class="skeleton" aria-label="Loading the character"></p>
	{:else}
		{@const data = loaded.sheet.data}
		<header class="who">
			<p class="name">{data.name}</p>
			<p class="meta">
				<span>Lv {data.level}{data.classes ? ` ${data.classes}` : ''}</span>
				{#if data.armor_class != null}<span>AC {data.armor_class}</span>{/if}
				<span>HP {data.hit_points ?? 0} / {data.hit_point_maximum ?? 0}</span>
			</p>
			<a class="open" href="/characters/{loaded.sheet.id}" target="_blank"
				>Open sheet<span class="sr-only"> (opens in a new tab)</span></a
			>
		</header>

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
			{#if isDM && loaded.catalog.private_rolls}
				<span class="private"
					><Switch label="Private roll" checked={hidden} onchange={(v) => (hidden = v)} /><span
						aria-hidden="true">Private roll</span
					></span
				>
			{/if}
		</div>

		<Segmented
			name="character-view"
			legend="Character view"
			options={[
				{ value: 'checks', label: 'Checks' },
				{ value: 'actions', label: 'Actions' },
				{ value: 'health', label: 'Health' }
			]}
			value={view}
			onchange={(v) => (view = v as typeof view)}
		/>

		{#if view === 'checks'}
			{@render groups(checks)}
		{:else if view === 'actions'}
			{#if attacks.length}{@render groups(attacks)}{:else}<EmptyState
					><p>No attacks or spells on this sheet.</p></EmptyState
				>{/if}
		{:else}
			<h3>Hit Dice</h3>
			{#if hitDice?.unavailable}<p class="why">{hitDice.unavailable}</p>{/if}
			{#if hitDice && !hitDice.unavailable}
				<ul class="dice">
					{#each Object.entries(hitDice.hit_dice ?? {}) as [sides, left] (sides)}
						<li>
							<span>d{sides} <span class="why">{left} left</span></span>
							<Stepper label="d{sides} Hit Dice to spend" max={left} bind:value={spend[sides]} />
						</li>
					{/each}
				</ul>
				<Button
					variant="secondary"
					disabled={busy || spendTotal < 1}
					onclick={() => roll(hitDice, undefined, spend)}>Spend Hit Dice</Button
				>
			{/if}
			{#if deathSave && !deathSave.unavailable}
				<h3>Death save</h3>
				<Button variant="secondary" disabled={busy} onclick={(e) => roll(deathSave, e)}
					>Roll death save</Button
				>
			{/if}
		{/if}
	{/if}
</div>

<style>
	.character {
		display: grid;
		gap: var(--space-2);
		overflow-wrap: anywhere;
	}
	p {
		margin: 0;
	}
	.skeleton {
		height: var(--control-height);
		border-radius: var(--radius-sm);
		background: var(--table-control);
	}
	.who {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 0 var(--space-2);
		align-items: baseline;
	}
	.who .name {
		font: var(--weight-bold) var(--text-lg) / 1.3 var(--font);
	}
	.meta {
		grid-column: 1 / -1;
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-3);
		color: var(--table-ink-muted);
		font-variant-numeric: tabular-nums;
	}
	.open {
		grid-row: 1;
		grid-column: 2;
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	.options {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}
	.options > :global(.segmented) {
		flex: 1 1 auto;
	}
	.private {
		display: inline-flex;
		align-items: center;
		color: var(--table-ink-muted);
	}
	ul {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	ul.grid {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
	li {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.character :global(.roll) {
		justify-content: space-between;
		width: 100%;
		text-align: start;
	}
	.character :global(.roll.tile) {
		flex-direction: column;
		gap: 0;
		padding: var(--space-1);
		text-align: center;
	}
	/* Ability names break between words only. "Constitution" fits a third of the panel at this size. */
	.name.small {
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-medium);
		overflow-wrap: normal;
	}
	.value {
		flex: none;
		font-variant-numeric: tabular-nums;
	}
	.value.big {
		font-size: var(--text-base);
		font-weight: var(--weight-bold);
	}
	.why {
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	ul.dice li {
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
	}
</style>
