<script lang="ts">
	import { onMount } from 'svelte';
	import Button from '../ui/Button.svelte';
	import { buildExpression, parseExpression, RULE, type Mode } from '../dice/parse';
	import { rollPayload } from '../dice/roller';
	import type { DiceRoll } from './state';

	let { rolls, moreRolls, error, secret, role, send }: {
		rolls: DiceRoll[]; moreRolls: boolean; error: string; secret: { id: number; name: string } | null;
		role: 'dm' | 'player' | string; send: (type: string, payload: unknown) => void;
	} = $props();

	const dice = [4, 6, 8, 10, 12, 20, 100];
	let open = $state(true);
	let sides = $state(20);
	let count = $state(1);
	let modifier = $state(0);
	let notation = $state('');
	let mode = $state<Mode>('');
	let hidden = $state(false);
	let validation = $state('');
	let busy = $state(false);
	let historyOpen = $state(false);
	let loadingOlder = $state(false);

	onMount(() => { open = !window.matchMedia('(max-width: 600px)').matches; });

	let expression = $derived(notation.trim() || buildExpression(count, sides, modifier));
	let parsed = $derived(parseExpression(expression));
	let canAdv = $derived(!!parsed && parsed.sides === 20 && parsed.count <= 2);
	let effectiveMode = $derived<Mode>(parsed?.mode || (canAdv ? mode : ''));
	let latest = $derived(rolls.at(-1));
	let label = $derived(effectiveMode && parsed ? `${effectiveMode === 'adv' ? 'Advantage' : 'Disadvantage'} ${buildExpression(1, 20, parsed.modifier)}` : expression);

	const sign = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `${n}` : '');
	const dropped = (r: DiceRoll, i: number) => !!r.mode && r.kept_index !== i;

	async function roll() {
		if (busy) return;
		if (!parseExpression(expression, effectiveMode)) { validation = RULE; return; }
		validation = '';
		busy = true;
		try { send('dice.roll', await rollPayload(expression, effectiveMode, role === 'dm' && hidden)); }
		catch (e) { validation = e instanceof Error ? e.message : 'The roll failed.'; }
		finally { busy = false; }
	}
	function pick(face: number) { sides = face; notation = ''; if (face !== 20) mode = ''; }
	function toggleMode(next: Mode) { mode = mode === next ? '' : next; notation = ''; }
	function loadOlder() {
		if (!rolls.length || loadingOlder) return;
		loadingOlder = true;
		send('dice.history', { before: rolls[0].id });
	}
	// A new page (or an error) ends the loading state.
	$effect(() => { void rolls.length; void error; loadingOlder = false; });
</script>

<aside class="dock" class:open aria-label="Dice roller">
	<div class="bar">
		<button class="icon" aria-expanded={open} aria-controls="dice-body" onclick={() => (open = !open)}>{open ? 'Hide dice' : 'Dice'}</button>
		<div class="quick" role="group" aria-label="Select die">
			{#each dice as face (face)}<button class="die" class:selected={sides === face && !notation} aria-pressed={sides === face && !notation} onclick={() => pick(face)}>d{face}</button>{/each}
		</div>
		<Button onclick={roll} disabled={busy}>{busy ? 'Rolling…' : `Roll ${label}`}</Button>
		<p class="last" aria-live="off">
			{#if latest}<b>{latest.total}</b> <span>{latest.expression}</span>{:else}<span>No rolls yet</span>{/if}
		</p>
	</div>

	{#if open}
		<div id="dice-body" class="body">
			<div class="controls">
				<label>Count <input aria-label="Dice count" type="number" min="1" max="20" bind:value={count} oninput={() => (notation = '')} /></label>
				<label>Modifier <input aria-label="Dice modifier" type="number" min="-100" max="100" bind:value={modifier} oninput={() => (notation = '')} /></label>
				<label class="notation">Notation <input aria-label="Dice notation" bind:value={notation} placeholder={expression} /></label>
			</div>
			<div class="modes" role="group" aria-label="Advantage">
				<button class="secondary" aria-pressed={effectiveMode === 'adv'} disabled={!canAdv} onclick={() => toggleMode('adv')}>Advantage</button>
				<button class="secondary" aria-pressed={effectiveMode === 'dis'} disabled={!canAdv} onclick={() => toggleMode('dis')}>Disadvantage</button>
				{#if role === 'dm'}<label class="check"><input type="checkbox" bind:checked={hidden} /> Roll privately</label>{/if}
			</div>
			{#if validation}<p class="problem" role="alert">{validation}</p>{:else if error}<p class="problem" role="alert">{error}</p>{/if}
			{#if secret}{#key secret.id}<p class="secret" role="status">{secret.name} rolled in secret.</p>{/key}{/if}
			<section class="latest" aria-label="Latest roll" aria-live="polite">
				{#if latest}
					<p>
						<b>{latest.roller_name}</b>{#if latest.hidden}{' '}<em>(private)</em>{/if} rolled {latest.expression}:
						{#each latest.dice as face, i}<span class="face" class:dropped={dropped(latest, i)} class:kept={!!latest.mode && !dropped(latest, i)}>{face}</span>{/each}{latest.modifier ? ` ${sign(latest.modifier)}` : ''} = <b>{latest.total}</b>
					</p>
				{:else}<p>No rolls yet.</p>{/if}
			</section>
			<button class="secondary" aria-expanded={historyOpen} onclick={() => (historyOpen = !historyOpen)}>Recent rolls ({rolls.length})</button>
			{#if historyOpen}
				<section class="history" aria-label="Recent campaign rolls">
					<h2>Recent campaign rolls</h2>
					{#if rolls.length}
						<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
						<ol tabindex="0">
							{#each [...rolls].reverse() as r (r.id)}
								<li><b>{r.roller_name}</b>{#if r.hidden}{' '}<em>(private)</em>{/if} · {r.expression}
									{#each r.dice as face, i}<span class="face" class:dropped={dropped(r, i)}>{face}</span>{/each}{r.modifier ? ` ${sign(r.modifier)}` : ''} = <b>{r.total}</b></li>
							{/each}
						</ol>
					{:else}<p>No rolls yet.</p>{/if}
					{#if moreRolls}<button class="secondary" disabled={loadingOlder} onclick={loadOlder}>{loadingOlder ? 'Loading…' : 'Load older'}</button>{/if}
				</section>
			{/if}
		</div>
	{/if}
</aside>

<style>
	.dock { position: absolute; z-index: 4; left: 18px; bottom: 18px; width: min(430px, calc(100vw - 36px)); display: grid; gap: var(--space-2); padding: var(--space-2); border: 1px solid var(--line); border-radius: var(--radius-lg); background: var(--surface-table-raised); color: var(--paper); box-shadow: var(--shadow); font-size: var(--text-sm); }
	.bar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-1); }
	.quick { display: flex; flex-wrap: wrap; gap: 4px; }
	button { min-height: 44px; }
	button.die, button.icon { min-width: 44px; padding: 0.3rem 0.5rem; background: var(--paper); color: var(--ink); border-color: var(--line); }
	button.die:hover, button.icon:hover { background: var(--paper-deep); color: var(--ink); }
	button.die[aria-pressed='true'] { background: var(--accent); color: var(--on-accent); border-color: var(--accent); }
	button.secondary { background: transparent; color: var(--paper); border-color: var(--line-strong); }
	button.secondary:hover { background: var(--paper-deep); color: var(--ink); }
	button.secondary[aria-pressed='true'] { background: var(--accent); color: var(--on-accent); border-color: var(--accent); }
	button.secondary:disabled { opacity: 0.45; cursor: not-allowed; }
	.last { margin: 0 0 0 auto; display: flex; gap: 6px; align-items: baseline; }
	.last b { font-size: var(--text-lg); }
	.body { display: grid; gap: var(--space-2); max-height: 60vh; overflow: auto; }
	.controls, .modes { display: flex; flex-wrap: wrap; gap: var(--space-2); align-items: end; }
	label { display: grid; gap: 2px; font-weight: 600; }
	.controls input { width: 5.5rem; min-height: 44px; }
	.controls .notation input { width: 9rem; }
	label.check { display: flex; align-items: center; gap: 6px; min-height: 44px; }
	label.check input { width: 1.25rem; min-height: 0; height: 1.25rem; }
	p { margin: 0; }
	.problem { color: var(--danger); }
	.secret { padding: 6px 10px; border: 1px dashed var(--line-strong); border-radius: var(--radius-sm); }
	.latest, .history { padding-top: var(--space-2); border-top: 1px solid var(--line); }
	.face { display: inline-block; min-width: 1.7em; margin: 0 2px; padding: 0 4px; border: 1px solid var(--line-strong); border-radius: 4px; text-align: center; }
	.face.kept { border-color: var(--accent); background: var(--accent); color: var(--on-accent); font-weight: 700; }
	.face.dropped { opacity: 0.55; text-decoration: line-through; }
	.history h2 { margin: 0 0 var(--space-1); font-size: var(--text-lg); }
	.history ol { margin: 0 0 var(--space-2); padding: 0; list-style: none; max-height: 30vh; overflow: auto; }
	.history li { padding: 4px 0; border-bottom: 1px solid var(--line); }
	@media (max-width: 600px) {
		.dock { left: 8px; bottom: 8px; width: calc(100vw - 16px); }
		.dock:not(.open) .quick { display: none; }
		.dock.open .bar .quick { order: 5; width: 100%; }
	}
	@media (prefers-reduced-motion: no-preference) { .secret { animation: pop 0.25s ease-out; } @keyframes pop { from { transform: scale(0.96); opacity: 0; } } }
</style>
