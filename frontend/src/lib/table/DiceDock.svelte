<script lang="ts">
	import { buildExpression, parseExpression, RULE, type Mode } from '../dice/parse';
	import { rollPayload } from '../dice/roller';
	import Button from '../ui/Button.svelte';
	import type { DiceRoll } from './state';

	let {
		rolls,
		moreRolls,
		error,
		secret,
		role,
		accountId,
		send,
		open = $bindable(false)
	}: {
		rolls: DiceRoll[];
		moreRolls: boolean;
		error: string;
		secret: { id: number; name: string } | null;
		role: 'dm' | 'player' | string;
		accountId: string;
		send: (type: string, payload: unknown) => void;
		open?: boolean;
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

	let fab = $state<HTMLButtonElement>();
	let flyout = $state<'' | 'bonus' | 'history'>('');
	let pool = $state<Record<number, number>>({});
	let modText = $state('');
	let mode = $state<Mode>('');
	let hidden = $state(false);
	let validation = $state('');
	let busy = $state(false);
	let loadingOlder = $state(false);
	let now = $state(Date.now());
	let secretShown = $state(false);

	let modifier = $derived(Number(modText.trim() || 0));
	let size = $derived(Object.values(pool).reduce((n, c) => n + c, 0));
	let expression = $derived(buildExpression(pool, Number.isInteger(modifier) ? modifier : 0));
	let canAdv = $derived(size === 1 && pool[20] === 1);
	let effectiveMode = $derived<Mode>(canAdv ? mode : '');
	let newest = $derived([...rolls].reverse());

	const sign = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `${n}` : '');
	const dropped = (r: DiceRoll, i: number) => !!r.mode && r.kept_index !== i;
	function ago(iso: string) {
		const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000));
		if (s < 60) return 'just now';
		if (s < 3600) return `${Math.floor(s / 60)} min ago`;
		if (s < 86400) return `${Math.floor(s / 3600)} h ago`;
		return `${Math.floor(s / 86400)} d ago`;
	}

	function add(face: number) {
		if (size < MAX) pool[face] = (pool[face] ?? 0) + 1;
		validation = '';
	}
	function removeOne(face: number) {
		if (pool[face]) pool[face]--;
	}
	function reset() {
		pool = {};
		modText = '';
		mode = '';
		validation = '';
	}
	function toggle(name: 'bonus' | 'history') {
		flyout = flyout === name ? '' : name;
	}
	function close() {
		open = false;
		flyout = '';
	}
	async function submit(expr: string, rollMode: Mode, isHidden: boolean, done: () => void) {
		if (busy) return;
		validation = '';
		busy = true;
		try {
			send('dice.roll', await rollPayload(expr, rollMode, isHidden));
			done();
		} catch (e) {
			validation = e instanceof Error ? e.message : 'The roll failed.';
		} finally {
			busy = false;
		}
	}
	function roll() {
		if (!size) return;
		if (!Number.isInteger(modifier) || !parseExpression(expression, effectiveMode)) {
			validation = RULE;
			return;
		}
		void submit(expression, effectiveMode, role === 'dm' && hidden, () => {
			reset();
			close();
		});
	}
	function rollAgain(r: DiceRoll) {
		void submit(r.expression, r.mode ?? '', role === 'dm' && !!r.hidden, close);
	}
	function loadOlder() {
		if (!rolls.length || loadingOlder) return;
		loadingOlder = true;
		send('dice.history', { before: rolls[0].id });
	}
	function scrolled(e: Event) {
		const el = e.currentTarget as HTMLElement;
		if (moreRolls && el.scrollTop + el.clientHeight >= el.scrollHeight - el.clientHeight / 4) loadOlder();
	}
	// A new page (or an error) ends the loading state.
	$effect(() => {
		void rolls.length;
		void error;
		loadingOlder = false;
	});
	// A server rejection arrives after the column closed. Show it again.
	$effect(() => {
		if (error) open = true;
	});
	// Keep "time ago" current while the history is open.
	$effect(() => {
		if (flyout !== 'history') return;
		now = Date.now();
		const t = setInterval(() => (now = Date.now()), 30000);
		return () => clearInterval(t);
	});
	// The secret-roll note fades after a while.
	$effect(() => {
		if (!secret) return;
		secretShown = true;
		const t = setTimeout(() => (secretShown = false), 7000);
		return () => clearTimeout(t);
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

{#snippet glyph(path: string)}
	<svg viewBox="0 0 24 24" aria-hidden="true"><path d={path} /></svg>
{/snippet}

<svelte:window
	onkeydown={(e) => {
		if (e.key !== 'Escape' || !open) return;
		if (flyout) flyout = '';
		else {
			close();
			fab?.focus();
		}
	}}
/>

<div class="dice">
	{#if open}
		<section id="dice-tray" class="column" aria-label="Roll dice">
			<div class="dice-list" role="group" aria-label="Add dice. Right-click a die to remove one.">
				{#each dice as face (face)}
					<div class="cell">
						<button
							class="die"
							aria-label="Add d{face}{pool[face] ? `, ${pool[face]} in pool` : ''}"
							onclick={() => add(face)}
							oncontextmenu={(e) => {
								e.preventDefault();
								removeOne(face);
							}}
						>
							{@render icon(face)}<span>d{face}</span>
						</button>
						{#if pool[face]}
							<b class="count" aria-hidden="true">{pool[face]}</b>
							<button class="minus" aria-label="Remove one d{face}" onclick={() => removeOne(face)}>−</button>
						{/if}
					</div>
				{/each}
			</div>
			<div class="tools" role="group" aria-label="Roll options">
				<button
					class="tool"
					aria-label="Modifier and advantage"
					aria-pressed={flyout === 'bonus'}
					onclick={() => toggle('bonus')}
					>{@render glyph('M12 3v8 M8 7h8 M8 17h8')}{#if modText.trim() || mode}<i class="dot"
						></i>{/if}</button
				>
				{#if role === 'dm'}
					<button
						class="tool"
						aria-label="Private roll"
						aria-pressed={hidden}
						title="Private roll. Only you see it."
						onclick={() => (hidden = !hidden)}
						>{@render glyph(
							hidden
								? 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z'
								: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z M4 4 20 20'
						)}</button
					>
				{/if}
				<button
					class="tool"
					aria-label="Roll history"
					aria-pressed={flyout === 'history'}
					onclick={() => toggle('history')}
					>{@render glyph('M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Z M12 7v5l3 2')}</button
				>
				<button
					class="tool"
					aria-label="Clear dice"
					title="Remove the dice from the table"
					onclick={() => window.dispatchEvent(new Event('dice-clear'))}
					>{@render glyph('M6 6 18 18 M18 6 6 18')}</button
				>
			</div>
			<p class="pool" aria-live="polite">
				{size ? expression.replaceAll('+', ' + ') : 'Pick dice'}{effectiveMode === 'adv'
					? ' (advantage)'
					: effectiveMode === 'dis'
						? ' (disadvantage)'
						: ''}
			</p>
			{#if validation}<p class="problem" role="alert">{validation}</p>{:else if error}<p
					class="problem"
					role="alert"
				>
					{error}
				</p>{/if}
			<Button disabled={!size || busy} onclick={roll}>{busy ? 'Rolling…' : 'Roll'}</Button>
			<Button variant="secondary" size="sm" disabled={!size && !modText} onclick={reset}>Reset</Button>
		</section>
	{/if}
	{#if open && flyout === 'bonus'}
		<section id="dice-bonus" class="flyout" aria-label="Modifier and advantage">
			<header>
				<h2>Modifier</h2>
				<button class="close" aria-label="Close modifier" onclick={() => (flyout = '')}>×</button>
			</header>
			<input
				aria-label="Modifier"
				title="Modifier, like +5 or -2"
				inputmode="numeric"
				placeholder="+0"
				bind:value={modText}
				onkeydown={(e) => e.key === 'Enter' && roll()}
			/>
			<div class="modes" role="group" aria-label="Advantage">
				<button
					class="pill"
					disabled={!canAdv}
					aria-pressed={mode === 'adv'}
					onclick={() => (mode = mode === 'adv' ? '' : 'adv')}>Advantage</button
				>
				<button
					class="pill"
					disabled={!canAdv}
					aria-pressed={mode === 'dis'}
					onclick={() => (mode = mode === 'dis' ? '' : 'dis')}>Disadvantage</button
				>
			</div>
			{#if !canAdv}<p class="hint">Advantage needs a single d20.</p>{/if}
		</section>
	{/if}
	{#if open && flyout === 'history'}
		<section id="dice-history" class="flyout history" aria-label="Recent campaign rolls">
			<header>
				<h2>Recent rolls</h2>
				<button class="close" aria-label="Close history" onclick={() => (flyout = '')}>×</button>
			</header>
			{#if rolls.length}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<ol tabindex="0" onscroll={scrolled}>
					{#each newest as r (r.id)}
						<li>
							<p class="meta">
								<b>{r.roller_name}</b>
								<span>{ago(r.created_at)}</span>
								{#if r.hidden}<em>(private)</em>{/if}
							</p>
							<p class="expr">{r.expression}</p>
							<p class="result">
								<span class="faces"
									>{#each r.dice as face, i (i)}<span
											class={['face', { dropped: dropped(r, i), kept: !!r.mode && !dropped(r, i) }]}
											>{face}</span
										>{/each}{r.modifier ? ` ${sign(r.modifier)}` : ''}</span
								>
								<b class="total" aria-label="Total {r.total}">= {r.total}</b>
							</p>
							{#if r.roller_account_id === accountId}
								<Button variant="secondary" size="sm" disabled={busy} onclick={() => rollAgain(r)}
									>Roll again<span class="sr-only">: {r.expression}</span></Button
								>
							{/if}
						</li>
					{/each}
				</ol>
			{:else}<p class="hint">No rolls yet.</p>{/if}
			{#if moreRolls}<Button variant="ghost" size="sm" disabled={loadingOlder} onclick={loadOlder}
					>{loadingOlder ? 'Loading…' : 'Load older'}</Button
				>{/if}
		</section>
	{/if}
	<div class="secret-region" role="status">
		{#if secret && secretShown}<p class="secret">{secret.name} rolled in secret.</p>{/if}
	</div>
	<button
		bind:this={fab}
		class="fab"
		aria-label="Dice"
		aria-expanded={open}
		aria-controls="dice-tray"
		onclick={() => (open ? close() : (open = true))}
	>
		{@render icon(20)}{#if size && !open}<b class="badge">{size}</b>{/if}
	</button>
</div>

<style>
	.dice {
		--column: 9rem;
		position: relative;
		z-index: var(--z-popover);
		display: grid;
		justify-items: start;
		gap: var(--space-2);
		color: var(--ink);
		font-size: var(--text-sm);
	}
	button {
		padding: 0;
		font: inherit;
		color: inherit;
		background: none;
		border: 0;
		cursor: pointer;
	}
	button:disabled {
		cursor: not-allowed;
		opacity: 0.55;
	}
	svg {
		flex: none;
		width: 1.75rem;
		height: 1.75rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.3;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	p {
		margin: 0;
	}
	h2 {
		margin: 0;
		font-size: var(--text-lg);
	}
	.fab {
		position: relative;
		display: grid;
		place-items: center;
		width: 3.5rem;
		height: 3.5rem;
		border: 1px solid var(--accent-hover);
		border-radius: 50%;
		background: var(--accent);
		color: var(--on-accent);
		box-shadow: var(--shadow);
	}
	.fab svg {
		width: 2rem;
		height: 2rem;
	}
	.badge {
		position: absolute;
		inset-block-start: 0;
		inset-inline-end: 0;
		translate: 25% -25%;
		min-width: 1.4rem;
		padding: 0 var(--space-1);
		border-radius: 999px;
		background: var(--ink);
		color: var(--paper);
		font-size: var(--text-xs);
		line-height: 1.4rem;
		text-align: center;
	}
	/* The column is a popover beside the dice button, so it never covers the tool rail. */
	.column,
	.flyout {
		position: absolute;
		bottom: 0;
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-lg);
		background: var(--paper);
		box-shadow: var(--shadow-modal);
		overscroll-behavior: contain;
	}
	.column {
		inset-inline-start: calc(100% + var(--space-2));
		max-height: calc(100dvh - 9rem);
		overflow-y: auto;
		display: grid;
		gap: var(--space-2);
		width: var(--column);
		padding: var(--space-2);
	}
	.dice-list {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(4.5rem, 1fr));
		gap: var(--space-1);
	}
	/* The − button has its own column, so its hit area never overlaps the die. */
	.cell {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 1.5rem;
	}
	.die {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		width: 100%;
		min-height: var(--tap);
		padding-inline: var(--space-1);
		border-radius: var(--radius-sm);
		font-weight: 600;
	}
	.count {
		position: absolute;
		inset-block-start: 0;
		inset-inline-end: 0;
		min-width: 1.5rem;
		padding: 0 var(--space-1);
		border-radius: 999px;
		background: var(--accent);
		color: var(--on-accent);
		font-size: var(--text-xs);
		line-height: 1.1rem;
		text-align: center;
		pointer-events: none;
	}
	.minus {
		grid-column: 2;
		align-self: end;
		width: 1.5rem;
		height: 1.5rem;
		border: 1px solid var(--line-strong);
		border-radius: 50%;
		background: var(--paper-raised);
		line-height: 1;
	}
	.tools {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--tap), 1fr));
		gap: var(--space-1);
		padding-block: var(--space-2);
		border-block: 1px solid var(--line);
	}
	.tool {
		position: relative;
		display: grid;
		place-items: center;
		min-height: var(--tap);
		border-radius: var(--radius-sm);
	}
	.tool[aria-pressed='true'] {
		background: var(--accent);
		color: var(--on-accent);
	}
	.dot {
		position: absolute;
		inset-block-start: var(--space-1);
		inset-inline-end: var(--space-1);
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--danger);
	}
	.pool {
		min-height: 2.6em;
		text-align: center;
		font-weight: 600;
		overflow-wrap: anywhere;
	}
	.problem {
		color: var(--danger);
	}
	.hint {
		color: var(--ink-muted);
	}
	/* The live region stays mounted so the note is announced, and adds no grid gap. */
	.secret-region {
		display: contents;
	}
	.secret {
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-sm);
		background: var(--paper);
		box-shadow: var(--shadow);
	}
	.flyout {
		inset-inline-start: calc(100% + var(--column) + 2 * var(--space-2));
		display: grid;
		gap: var(--space-2);
		align-content: start;
		width: 20rem;
		max-height: calc(100dvh - 9rem);
		padding: var(--space-3);
		overflow: auto;
		overflow-wrap: anywhere;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.close {
		min-width: var(--tap);
		min-height: var(--tap);
		border-radius: var(--radius-sm);
		font-size: var(--text-xl);
		line-height: 1;
	}
	.modes {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}
	.pill {
		min-height: var(--tap);
		padding: 0 var(--space-3);
		border: 1px solid var(--line-strong);
		border-radius: 999px;
	}
	.pill[aria-pressed='true'] {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--on-accent);
	}
	/* 16px keeps iOS from zooming the page on focus. */
	#dice-bonus input {
		font-size: var(--text-base);
	}
	.history ol {
		display: grid;
		margin: 0;
		padding: 0;
		list-style: none;
		overflow: auto;
		overscroll-behavior: contain;
	}
	.history li {
		display: grid;
		gap: var(--space-1);
		justify-items: start;
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--line);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		color: var(--ink-muted);
	}
	.meta b {
		color: var(--ink);
	}
	.expr {
		font-weight: 600;
	}
	.result {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}
	.total {
		font:
			600 var(--text-xl) 'Cormorant Garamond',
			Georgia,
			serif;
		font-variant-numeric: lining-nums;
	}
	.face {
		display: inline-block;
		min-width: 1.8em;
		margin-inline-end: var(--space-1);
		padding: 0 var(--space-1);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-sm);
		text-align: center;
	}
	.face.kept {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
		font-weight: 700;
	}
	.face.dropped {
		color: var(--ink-muted);
		text-decoration: line-through;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
	}
	@media (max-width: 600px) {
		.dice {
			--column: 14rem;
		}
		.column {
			bottom: 100%;
			margin-bottom: var(--space-2);
		}
		/* Flyouts become sheets across the width of the table. */
		.flyout {
			position: fixed;
			inset-inline: var(--gutter);
			bottom: calc(var(--gutter) + 3.5rem + var(--space-2));
			margin: 0;
			width: auto;
			max-height: 60dvh;
		}
	}
	@media (hover: hover) {
		.fab:hover {
			background: var(--accent-hover);
		}
		.die:hover,
		.minus:hover,
		.close:hover,
		.tool:hover:not(:disabled):not([aria-pressed='true']) {
			background: var(--paper-deep);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.column,
		.flyout {
			animation: rise 0.15s ease-out;
		}
		@keyframes rise {
			from {
				opacity: 0;
			}
		}
	}
</style>
