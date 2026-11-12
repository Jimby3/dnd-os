<script lang="ts">
	import { buildExpression, parseExpression, RULE, type Mode } from '../dice/parse';
	import { rollPayload } from '../dice/roller';
	import type { DiceRoll } from './state';

	let {
		rolls,
		moreRolls,
		error,
		secret,
		role,
		send
	}: {
		rolls: DiceRoll[];
		moreRolls: boolean;
		error: string;
		secret: { id: number; name: string } | null;
		role: 'dm' | 'player' | string;
		send: (type: string, payload: unknown) => void;
	} = $props();

	const D10 = 'M12 2 21 11 12 22 3 11Z M3 11 12 14 21 11 M12 14V22';
	const icons: Record<number, string> = {
		20: 'M12 2 21 7V17L12 22 3 17V7Z M12 7 17 15H7Z M12 2V7 M21 7 17 15 M21 17 17 15 M12 22 17 15 M12 22 7 15 M3 17 7 15 M3 7 7 15',
		12: 'M12 2 21.5 9 18 20.5H6L2.5 9Z M12 6.5 16.3 9.6 14.6 14.6H9.4L7.7 9.6Z M12 2V6.5 M21.5 9 16.3 9.6 M18 20.5 14.6 14.6 M6 20.5 9.4 14.6 M2.5 9 7.7 9.6',
		10: D10,
		8: 'M12 2 20 12 12 22 4 12Z M4 12H20',
		6: 'M12 3 20 7.5V16.5L12 21 4 16.5V7.5Z M4 7.5 12 12 20 7.5 M12 12V21',
		4: 'M12 3 21 19H3Z M12 3V19'
	};
	const dice = [20, 12, 100, 10, 8, 6, 4];
	const MAX = 20;

	let open = $state(false);
	let pool = $state<Record<number, number>>({});
	let modText = $state('');
	let mode = $state<Mode>('');
	let hidden = $state(false);
	let validation = $state('');
	let busy = $state(false);
	let historyOpen = $state(false);
	let loadingOlder = $state(false);

	let modifier = $derived(Number(modText.trim() || 0));
	let size = $derived(Object.values(pool).reduce((n, c) => n + c, 0));
	let expression = $derived(buildExpression(pool, Number.isInteger(modifier) ? modifier : 0));
	let canAdv = $derived(size === 1 && pool[20] === 1);
	let effectiveMode = $derived<Mode>(canAdv ? mode : '');
	let latest = $derived(rolls.at(-1));

	const sign = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `${n}` : '');
	const dropped = (r: DiceRoll, i: number) => !!r.mode && r.kept_index !== i;

	function add(face: number) {
		if (size < MAX) pool[face] = (pool[face] ?? 0) + 1;
		validation = '';
	}
	function remove(e: Event, face: number) {
		e.preventDefault();
		if (pool[face]) pool[face]--;
	}
	function reset() {
		pool = {};
		modText = '';
		mode = '';
		validation = '';
	}
	async function roll() {
		if (busy || !size) return;
		if (!Number.isInteger(modifier) || !parseExpression(expression, effectiveMode)) {
			validation = RULE;
			return;
		}
		validation = '';
		busy = true;
		try {
			send('dice.roll', await rollPayload(expression, effectiveMode, role === 'dm' && hidden));
		} catch (e) {
			validation = e instanceof Error ? e.message : 'The roll failed.';
		} finally {
			busy = false;
		}
	}
	function loadOlder() {
		if (!rolls.length || loadingOlder) return;
		loadingOlder = true;
		send('dice.history', { before: rolls[0].id });
	}
	// A new page (or an error) ends the loading state.
	$effect(() => {
		void rolls.length;
		void error;
		loadingOlder = false;
	});
</script>

{#snippet icon(face: number)}
	<svg viewBox="0 0 24 24" aria-hidden="true">
		{#if face === 100}<path d={D10} transform="translate(-3 1) scale(.85)" /><path
				d={D10}
				transform="translate(6 2) scale(.85)"
			/>{:else}<path d={icons[face]} />{/if}
	</svg>
{/snippet}

<div class="dice">
	{#if open}
		<section id="dice-tray" class="tray" aria-label="Roll dice">
			<header>
				<h2>Roll dice</h2>
				<button class="close" aria-label="Close dice" onclick={() => (open = false)}>×</button>
			</header>
			<div class="grid" role="group" aria-label="Add dice. Right-click a die to remove one.">
				{#each dice as face (face)}
					<button
						class="die"
						aria-label="Add d{face}{pool[face] ? `, ${pool[face]} in pool` : ''}"
						onclick={() => add(face)}
						oncontextmenu={(e) => remove(e, face)}
					>
						{@render icon(face)}<span>d{face}</span>{#if pool[face]}<b class="badge">{pool[face]}</b>{/if}
					</button>
				{/each}
			</div>
			<p class="pool" aria-live="polite">{size ? expression.replaceAll('+', ' + ') : 'Pick dice to roll.'}</p>
			{#if canAdv}
				<div class="modes" role="group" aria-label="Advantage">
					<button
						class="pill"
						aria-pressed={mode === 'adv'}
						onclick={() => (mode = mode === 'adv' ? '' : 'adv')}>Advantage</button
					>
					<button
						class="pill"
						aria-pressed={mode === 'dis'}
						onclick={() => (mode = mode === 'dis' ? '' : 'dis')}>Disadvantage</button
					>
				</div>
			{/if}
			<div class="actions">
				<input
					class="mod"
					aria-label="Modifier"
					title="Modifier, like +5 or -2"
					inputmode="numeric"
					placeholder="+0"
					bind:value={modText}
					onkeydown={(e) => e.key === 'Enter' && roll()}
				/>
				<button class="reset" disabled={!size && !modText} onclick={reset}>Reset</button>
				<button class="roll" disabled={!size || busy} onclick={roll}>{busy ? 'Rolling…' : 'Roll'}</button>
			</div>
			{#if validation}<p class="problem" role="alert">{validation}</p>{:else if error}<p
					class="problem"
					role="alert"
				>
					{error}
				</p>{/if}
			{#if secret}{#key secret.id}<p class="secret" role="status">
						{secret.name} rolled in secret.
					</p>{/key}{/if}
			<footer>
				{#if role === 'dm'}
					<div class="audience" role="group" aria-label="Who sees the roll">
						<button aria-pressed={hidden} onclick={() => (hidden = true)}>Me</button>
						<button aria-pressed={!hidden} onclick={() => (hidden = false)}>Everyone</button>
					</div>
				{/if}
				<button class="link" onclick={() => window.dispatchEvent(new Event('dice-clear'))}>Clear dice</button>
			</footer>
			<section class="latest" aria-label="Latest roll" aria-live="polite">
				{#if latest}
					<p>
						<b>{latest.roller_name}</b>{#if latest.hidden}
							<em>(private)</em>{/if} · {latest.expression}
						{#each latest.dice as face, i (i)}<span
								class="face"
								class:dropped={dropped(latest, i)}
								class:kept={!!latest.mode && !dropped(latest, i)}>{face}</span
							>{/each}{latest.modifier ? ` ${sign(latest.modifier)}` : ''} =
						<b class="total">{latest.total}</b>
					</p>
				{:else}<p>No rolls yet.</p>{/if}
				<button class="link" aria-expanded={historyOpen} onclick={() => (historyOpen = !historyOpen)}
					>Recent rolls ({rolls.length})</button
				>
			</section>
			{#if historyOpen}
				<section class="history" aria-label="Recent campaign rolls">
					{#if rolls.length}
						<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
						<ol tabindex="0">
							{#each [...rolls].reverse() as r (r.id)}
								<li>
									<b>{r.roller_name}</b>{#if r.hidden}
										<em>(private)</em>{/if} · {r.expression}
									{#each r.dice as face, i (i)}<span class="face" class:dropped={dropped(r, i)}>{face}</span
										>{/each}{r.modifier ? ` ${sign(r.modifier)}` : ''} = <b>{r.total}</b>
								</li>
							{/each}
						</ol>
					{:else}<p>No rolls yet.</p>{/if}
					{#if moreRolls}<button class="link" disabled={loadingOlder} onclick={loadOlder}
							>{loadingOlder ? 'Loading…' : 'Load older'}</button
						>{/if}
				</section>
			{/if}
		</section>
	{/if}
	<button
		class="fab"
		aria-label="Dice"
		aria-expanded={open}
		aria-controls="dice-tray"
		onclick={() => (open = !open)}
	>
		{@render icon(20)}{#if size && !open}<b class="badge">{size}</b>{/if}
	</button>
</div>

<style>
	.dice {
		position: relative;
		z-index: var(--z-popover);
		display: grid;
		justify-items: start;
		gap: 10px;
		color: var(--table-ink);
		font-size: var(--text-sm);
	}
	button {
		min-height: 44px;
		padding: 0;
		font: inherit;
		color: inherit;
		background: none;
		border: 0;
		border-radius: 6px;
		cursor: pointer;
	}
	button:hover:not(:disabled) {
		background: var(--table-hover);
		color: inherit;
	}
	button:disabled {
		cursor: not-allowed;
	}
	svg {
		width: 34px;
		height: 34px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.2;
		stroke-linejoin: round;
	}
	.badge {
		grid-area: 1 / 1;
		place-self: start end;
		min-width: 20px;
		height: 20px;
		padding: 0 5px;
		border-radius: 10px;
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-size: 12px;
		line-height: 20px;
		text-align: center;
	}
	.fab {
		position: relative;
		width: 56px;
		height: 56px;
		border-radius: 50%;
		background: var(--table-accent);
		color: var(--table-on-accent);
		display: grid;
		place-items: center;
		box-shadow: var(--shadow);
	}
	.fab:hover:not(:disabled) {
		background: var(--table-accent);
		color: var(--table-on-accent);
		filter: brightness(1.08);
	}
	.fab svg {
		width: 30px;
		height: 30px;
		stroke-width: 1.6;
	}
	.fab .badge {
		translate: 25% -25%;
		background: var(--table-ink);
		color: var(--table-on-accent);
	}
	/* The tray is a popover above the dice button. */
	.tray {
		position: absolute;
		bottom: 100%;
		left: 0;
		margin-bottom: var(--space-2);
		width: min(340px, calc(100vw - 2 * var(--gutter)));
		max-height: calc(100dvh - 120px);
		overflow: hidden auto;
		overflow-wrap: anywhere;
		display: grid;
		gap: 12px;
		padding: 14px 16px;
		border: 1px solid var(--surface-table-line);
		border-radius: 10px;
		background: var(--surface-table-raised);
		box-shadow: var(--shadow);
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	h2 {
		margin: 0;
		font:
			600 var(--text-base) system-ui,
			sans-serif;
	}
	.close {
		min-width: 44px;
		font-size: 26px;
		line-height: 1;
		opacity: 0.8;
	}
	.grid {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 4px 6px;
		padding: 10px 0;
		border-block: 1px solid var(--surface-table-line);
	}
	.die {
		position: relative;
		width: 70px;
		padding: 6px 0;
		display: grid;
		justify-items: center;
		gap: 2px;
		border-radius: 8px;
	}
	.die span {
		font-weight: 700;
		opacity: 0.85;
	}
	.die:hover {
		background: var(--table-hover);
	}
	.pool {
		margin: 0;
		min-height: 1.4em;
		text-align: center;
		font-weight: 600;
		letter-spacing: 0.02em;
	}
	.modes {
		display: flex;
		gap: 8px;
		justify-content: center;
	}
	.pill {
		padding: 0 14px;
		border: 1px solid var(--surface-table-line);
		border-radius: 22px;
	}
	.pill[aria-pressed='true'],
	.pill[aria-pressed='true']:hover {
		background: var(--table-accent);
		border-color: var(--table-accent);
		color: var(--table-on-accent);
	}
	.actions {
		display: grid;
		grid-template-columns: 64px 1fr 1fr;
		gap: 8px;
	}
	.mod {
		min-height: 44px;
		width: 100%;
		padding: 0 8px;
		border: 1px solid var(--surface-table-line);
		border-radius: 6px;
		background: var(--surface-table);
		color: inherit;
		font: inherit;
		text-align: center;
	}
	.reset,
	.roll {
		border-radius: 6px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.reset {
		background: var(--table-control);
	}
	.roll,
	.roll:hover:not(:disabled) {
		background: var(--table-action);
	}
	.roll:hover:not(:disabled) {
		filter: brightness(1.12);
	}
	.reset:disabled,
	.roll:disabled {
		opacity: 0.4;
	}
	footer {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.audience {
		display: flex;
		padding: 3px;
		border-radius: 8px;
		background: var(--surface-table);
	}
	.audience button {
		min-height: 36px;
		padding: 0 10px;
		border-radius: 6px;
	}
	.audience button[aria-pressed='true'] {
		background: var(--table-control-active);
	}
	.link:hover:not(:disabled) {
		background: none;
		text-decoration: underline;
	}
	.link {
		white-space: nowrap;
		margin-left: auto;
		color: var(--table-accent);
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		font-size: 12px;
	}
	p {
		margin: 0;
	}
	.problem {
		color: var(--table-danger);
	}
	.secret {
		padding: 6px 10px;
		border: 1px dashed var(--surface-table-line);
		border-radius: 6px;
	}
	.latest {
		display: grid;
		gap: 4px;
		padding-top: 10px;
		border-top: 1px solid var(--surface-table-line);
	}
	.latest .link {
		margin-left: 0;
		justify-self: start;
		min-height: 32px;
	}
	.total {
		font-size: var(--text-lg);
		color: var(--table-accent);
	}
	.face {
		display: inline-block;
		min-width: 1.7em;
		margin: 0 2px;
		padding: 0 4px;
		border: 1px solid var(--surface-table-line);
		border-radius: 4px;
		text-align: center;
	}
	.face.kept {
		border-color: var(--table-accent);
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-weight: 700;
	}
	.face.dropped {
		opacity: 0.55;
		text-decoration: line-through;
	}
	.history ol {
		margin: 0;
		padding: 0;
		list-style: none;
		max-height: 30vh;
		overflow: auto;
	}
	.history li {
		padding: 4px 0;
		border-bottom: 1px solid var(--surface-table-line);
	}
	@media (max-width: 600px) {
		.tray {
			width: calc(100vw - 2 * var(--gutter));
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.tray {
			animation: rise 0.15s ease-out;
		}
		@keyframes rise {
			from {
				transform: translateY(8px);
				opacity: 0;
			}
		}
	}
</style>
