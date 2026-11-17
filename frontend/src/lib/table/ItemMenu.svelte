<script lang="ts">
	import { Check, ChevronLeft, ChevronRight, Minus } from '@lucide/svelte';
	import {
		conditions,
		sizes,
		toggleCondition,
		type BarAction,
		type MenuView,
		type tokenActions
	} from './selection';
	import {
		auraColors,
		auraPresets,
		feetToSquares,
		lightPresets,
		matchPreset,
		maxAuras,
		visionPresets,
		type MapData,
		type Token
	} from './state';

	// The item menu for the selected tokens. It opens at a point and drills down into
	// submenus and small editors. Back returns to the main list.
	let {
		actions,
		count,
		undoable,
		x,
		y,
		view = $bindable('main'),
		send,
		run,
		close,
		combat,
		map = null,
		auraColor = $bindable(auraColors[0].color),
		custom
	}: {
		actions: ReturnType<typeof tokenActions>;
		/** Selected tokens, including ones this user cannot act on. */
		count: number;
		/** The DM can undo a delete, so a DM delete needs no confirm step. */
		undoable: boolean;
		x: number;
		y: number;
		view?: MenuView;
		send: (type: string, payload: unknown) => void;
		run: (action: BarAction) => void;
		/** `restore` returns focus to the control that opened the menu. */
		close: (restore: boolean) => void;
		/** Start combat with the selection, or add it to the running combat. DM only. */
		combat?: { label: string; run: () => void };
		/** The map scale. Light, vision, and aura sizes read in feet. */
		map?: Pick<MapData, 'feetPerGrid'> | null;
		/** The colour that the next aura gets. */
		auraColor?: string;
		/** Starts the radius handle on the canvas. */
		custom: (kind: 'light' | 'vision') => void;
	} = $props();
	let box = $state<HTMLElement>();
	let width = $state(0);
	let height = $state(0);
	// Keep the menu on screen. It flips left or up when it would cross an edge.
	let left = $derived(Math.max(8, x + width > innerWidth - 8 ? x - width : x));
	let top = $derived(Math.max(8, y + height > innerHeight - 8 ? Math.max(8, innerHeight - 8 - height) : y));
	let tokens = $derived(actions.targets);
	let one = $derived(tokens.length === 1 ? tokens[0] : undefined);
	let title = $derived(one && count === 1 ? one.name : `${count} tokens`);
	let allHidden = $derived(tokens.every((t) => t.hidden));
	let allLocked = $derived(tokens.every((t) => t.locked));
	let name = $state('');
	let hp = $state(0);
	let maxHp = $state(0);
	const update = (fields: (t: Token) => Partial<Token>) =>
		send('tokens.update', { updates: tokens.map((t) => ({ id: t.id, ...fields(t) })) });
	let scale = $derived(map ?? { feetPerGrid: 5 });
	// The shared radius of the selected tokens, in squares. Undefined when they differ.
	const shared = (field: 'lightRadius' | 'visionRadius') => {
		const first = tokens[0]?.[field] ?? 0;
		return tokens.every((t) => (t[field] ?? 0) === first) ? first : undefined;
	};
	let light = $derived(shared('lightRadius'));
	let vision = $derived(shared('visionRadius'));
	let auraFull = $derived(tokens.some((t) => (t.auras?.length ?? 0) >= maxAuras));
	let hasAuras = $derived(tokens.some((t) => t.auras?.length));
	function setRadius(field: 'lightRadius' | 'visionRadius', feet: number) {
		update(() => ({ [field]: feetToSquares(scale, feet) }));
		close(true);
	}
	function addAura(feet: number) {
		if (auraFull) return;
		const aura = { radius: feetToSquares(scale, feet), color: auraColor };
		update((t) => ({ auras: [...(t.auras ?? []), aura] }));
		close(true);
	}

	function open(next: MenuView) {
		if (next === 'name') name = one?.name ?? '';
		if (next === 'hp') [hp, maxHp] = [one?.currentHp ?? 0, one?.maxHp ?? 0];
		view = next;
	}
	// Each view focuses its first control.
	$effect(() => {
		void view;
		box?.querySelector<HTMLElement>('input, [role^="menuitem"]:not([aria-disabled="true"])')?.focus();
	});
	const items = () => [...(box?.querySelectorAll<HTMLElement>('[role^="menuitem"]') ?? [])];
	function keys(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			if (view === 'main') close(true);
			else view = 'main';
			return;
		}
		if (e.key === 'Tab') {
			// A menu has one tab stop. Tab leaves it and closes it.
			if (view === 'main' || ['size', 'conditions', 'light', 'vision', 'aura'].includes(view)) close(false);
			return;
		}
		if (e.key === 'ArrowLeft' && view !== 'main' && !(e.target instanceof HTMLInputElement)) {
			e.preventDefault();
			view = 'main';
			return;
		}
		const list = items(),
			at = list.indexOf(document.activeElement as HTMLElement);
		if (!list.length || e.target instanceof HTMLInputElement) return;
		let next = -1;
		if (e.key === 'ArrowDown') next = (at + 1) % list.length;
		else if (e.key === 'ArrowUp') next = (at - 1 + list.length) % list.length;
		else if (e.key === 'Home') next = 0;
		else if (e.key === 'End') next = list.length - 1;
		else if (e.key === 'ArrowRight' && list[at]?.getAttribute('aria-haspopup')) list[at].click();
		else if (e.key.length === 1 && /\S/.test(e.key)) {
			// Type-ahead: the next item that starts with the letter.
			const k = e.key.toLowerCase();
			for (let i = 1; i <= list.length; i++) {
				const item = list[(at + i) % list.length];
				if (item.textContent?.trim().toLowerCase().startsWith(k)) {
					next = (at + i) % list.length;
					break;
				}
			}
		}
		if (next < 0) return;
		e.preventDefault();
		list[next].focus();
	}
</script>

<svelte:document
	onpointerdown={(e) => {
		const t = e.target as Element;
		if (!box?.contains(t) && !t.closest?.('[data-item-bar]')) close(false);
	}}
/>
<svelte:window onresize={() => close(false)} />

<div
	bind:this={box}
	bind:offsetWidth={width}
	bind:offsetHeight={height}
	class="item-menu"
	role={view === 'name' || view === 'hp' || view === 'delete' ? 'dialog' : 'menu'}
	tabindex="-1"
	aria-label={view === 'name'
		? `Rename ${title}`
		: view === 'hp'
			? `Hit points for ${title}`
			: view === 'delete'
				? `Delete ${title}`
				: view === 'size'
					? 'Size'
					: view === 'conditions'
						? 'Conditions'
						: view === 'light' || view === 'vision' || view === 'aura'
							? view[0].toUpperCase() + view.slice(1)
							: title}
	style:left="{left}px"
	style:top="{top}px"
	onkeydown={keys}
>
	{#if view === 'main'}
		<p class="title" role="presentation">{title}</p>
		{#if actions.rename}<button type="button" role="menuitem" onclick={() => open('name')}>Rename…</button
			>{/if}
		{#if actions.size}<button type="button" role="menuitem" aria-haspopup="menu" onclick={() => open('size')}
				>Size<ChevronRight class="chev" size={16} aria-hidden="true" /></button
			>{/if}
		{#if actions.conditions}<button
				type="button"
				role="menuitem"
				aria-haspopup="menu"
				onclick={() => open('conditions')}
				>Conditions<ChevronRight class="chev" size={16} aria-hidden="true" /></button
			>{/if}
		{#if actions.light}<button
				type="button"
				role="menuitem"
				aria-haspopup="menu"
				onclick={() => open('light')}>Light<ChevronRight class="chev" size={16} aria-hidden="true" /></button
			>{/if}
		{#if actions.vision}<button
				type="button"
				role="menuitem"
				aria-haspopup="menu"
				onclick={() => open('vision')}
				>Vision<ChevronRight class="chev" size={16} aria-hidden="true" /></button
			>{/if}
		{#if actions.aura}<button type="button" role="menuitem" aria-haspopup="menu" onclick={() => open('aura')}
				>Aura<ChevronRight class="chev" size={16} aria-hidden="true" /></button
			>{/if}
		{#if actions.hp}<button type="button" role="menuitem" onclick={() => open('hp')}>Hit points…</button>{/if}
		{#if combat}<button
				type="button"
				role="menuitem"
				onclick={() => {
					combat.run();
					close(true);
				}}>{combat.label}</button
			>{/if}
		{#if actions.hide || actions.lock || actions.duplicate}<hr />{/if}
		{#if actions.hide}<button type="button" role="menuitem" onclick={() => run('hide')}
				>{allHidden ? 'Show to players' : 'Hide from players'}</button
			>{/if}
		{#if actions.lock}<button type="button" role="menuitem" onclick={() => run('lock')}
				>{allLocked ? 'Unlock' : 'Lock'}</button
			>{/if}
		{#if actions.duplicate}<button type="button" role="menuitem" onclick={() => run('duplicate')}
				>Duplicate</button
			>{/if}
		{#if actions.details}<button type="button" role="menuitem" onclick={() => run('details')}
				>Edit details…</button
			>{/if}
		{#if actions.remove}<hr />
			<button
				type="button"
				role="menuitem"
				class="danger"
				onclick={() => (undoable ? run('remove') : open('delete'))}>Delete</button
			>{/if}
	{:else if view === 'size' || view === 'conditions'}
		<button type="button" role="menuitem" class="back" onclick={() => (view = 'main')}
			><ChevronLeft size={16} aria-hidden="true" />{view === 'size' ? 'Size' : 'Conditions'}</button
		>
		<hr />
		{#if view === 'size'}
			{#each sizes as [size, label] (size)}
				{@const on = tokens.every((t) => (t.size || 1) === size)}
				<button
					type="button"
					role="menuitemradio"
					aria-checked={on}
					onclick={() => {
						update(() => ({ size }));
						close(true);
					}}
					><span class="tick"
						>{#if on}<Check size={14} aria-hidden="true" />{/if}</span
					>{label}
					<small>{size}×{size}</small></button
				>
			{/each}
		{:else}
			<div class="scroll">
				{#each conditions as condition (condition)}
					{@const n = tokens.filter((t) => t.conditions?.includes(condition)).length}
					<button
						type="button"
						role="menuitemcheckbox"
						aria-checked={n === tokens.length ? true : n ? 'mixed' : false}
						onclick={() => send('tokens.update', { updates: toggleCondition(tokens, condition) })}
						><span class="tick"
							>{#if n === tokens.length}<Check size={14} aria-hidden="true" />{:else if n}<Minus
									size={14}
									aria-hidden="true"
								/>{/if}</span
						>{condition[0].toUpperCase() + condition.slice(1)}</button
					>
				{/each}
			</div>
		{/if}
	{:else if view === 'light' || view === 'vision'}
		{@const presets = view === 'light' ? lightPresets : visionPresets}
		{@const field = view === 'light' ? 'lightRadius' : 'visionRadius'}
		{@const current = view === 'light' ? light : vision}
		{@const known = current === undefined ? undefined : matchPreset(scale, presets, current)}
		<button type="button" role="menuitem" class="back" onclick={() => (view = 'main')}
			><ChevronLeft size={16} aria-hidden="true" />{view === 'light' ? 'Light' : 'Vision'}</button
		>
		<hr />
		{#each presets as preset (preset.label + preset.feet)}
			{@const on = known === preset}
			<button
				type="button"
				role="menuitemradio"
				aria-checked={on}
				onclick={() => setRadius(field, preset.feet)}
				><span class="tick"
					>{#if on}<Check size={14} aria-hidden="true" />{/if}</span
				>{preset.label}
				{#if preset.feet}<small>{preset.feet} ft</small>{/if}</button
			>
		{/each}
		{@const isCustom = current !== undefined && current > 0 && !known}
		<button
			type="button"
			role="menuitemradio"
			aria-checked={isCustom}
			aria-disabled={!one}
			onclick={() => {
				if (!one) return;
				custom(view === 'light' ? 'light' : 'vision');
				close(false);
			}}
			><span class="tick"
				>{#if isCustom}<Check size={14} aria-hidden="true" />{/if}</span
			>Custom…</button
		>
		{#if !one}<p class="hint" role="presentation">Custom needs one token.</p>{/if}
	{:else if view === 'aura'}
		<button type="button" role="menuitem" class="back" onclick={() => (view = 'main')}
			><ChevronLeft size={16} aria-hidden="true" />Aura</button
		>
		<hr />
		{#each auraPresets as feet (feet)}
			<button type="button" role="menuitem" aria-disabled={auraFull} onclick={() => addAura(feet)}
				>Add {feet} ft aura</button
			>
		{/each}
		{#if auraFull}<p class="hint" role="presentation">A token has 4 auras at most.</p>{/if}
		<hr />
		<div class="swatches" role="group" aria-label="Aura colour">
			{#each auraColors as swatch (swatch.color)}
				<button
					type="button"
					role="menuitemradio"
					class="swatch"
					aria-checked={auraColor === swatch.color}
					aria-label={swatch.name}
					style:background={swatch.color}
					onclick={() => (auraColor = swatch.color)}
					>{#if auraColor === swatch.color}<Check size={16} aria-hidden="true" />{/if}</button
				>
			{/each}
		</div>
		<hr />
		<button
			type="button"
			role="menuitem"
			aria-disabled={!hasAuras}
			onclick={() => {
				if (!hasAuras) return;
				update(() => ({ auras: [] }));
				close(true);
			}}>Remove auras</button
		>
	{:else if view === 'name' && one}
		<form
			onsubmit={(e) => {
				e.preventDefault();
				if (name.trim() && name.trim() !== one.name) send('token.update', { id: one.id, name: name.trim() });
				close(true);
			}}
		>
			<label>Name<input bind:value={name} maxlength="100" required /></label>
			<div class="row">
				<button type="button" onclick={() => (view = 'main')}>Cancel</button>
				<button type="submit" class="primary">Save</button>
			</div>
		</form>
	{:else if view === 'hp' && one}
		<form
			onsubmit={(e) => {
				e.preventDefault();
				const max = Math.max(0, Math.round(maxHp));
				send('token.update', {
					id: one.id,
					maxHp: max,
					currentHp: Math.max(0, Math.min(Math.round(hp), max))
				});
				close(true);
			}}
		>
			<div class="row">
				<label>Current<input type="number" min="0" bind:value={hp} /></label>
				<label>Max<input type="number" min="0" bind:value={maxHp} /></label>
			</div>
			<div class="row">
				<button type="button" onclick={() => (view = 'main')}>Cancel</button>
				<button type="submit" class="primary">Save</button>
			</div>
		</form>
	{:else if view === 'delete'}
		<p class="ask">Delete {title}? This cannot be undone.</p>
		<div class="row">
			<button type="button" onclick={() => (view = 'main')}>Cancel</button>
			<button
				type="button"
				class="primary danger-fill"
				{@attach (el) => el.focus()}
				onclick={() => run('remove')}>Delete</button
			>
		</div>
	{/if}
</div>

<style>
	.item-menu {
		position: fixed;
		z-index: var(--z-popover);
		display: grid;
		width: max-content;
		min-width: 13rem;
		max-width: min(18rem, calc(100vw - 2 * var(--gutter)));
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--surface-table-raised);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
		font: var(--text-sm) / 1.3 var(--font);
	}
	.item-menu:focus {
		outline: none;
	}
	.title {
		overflow: hidden;
		margin: 0;
		padding: var(--space-1) var(--space-2);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-bold);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	hr {
		width: 100%;
		margin: var(--space-1) 0;
		border: 0;
		border-top: 1px solid var(--surface-table-line);
	}
	/* Reset the global button rule. */
	button {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border: 0;
		border-radius: var(--radius-sm);
		background: none;
		color: var(--table-ink);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	[role^='menuitem'] :global(.chev) {
		margin-inline-start: auto;
		color: var(--table-ink-muted);
	}
	button:focus-visible {
		background: var(--table-control);
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-control);
		}
	}
	.back {
		color: var(--table-ink-muted);
		font-weight: var(--weight-bold);
	}
	.tick {
		display: grid;
		place-items: center;
		width: 1rem;
		flex: none;
	}
	small {
		margin-inline-start: auto;
		color: var(--table-ink-muted);
	}
	.danger {
		color: var(--table-danger);
	}
	.hint {
		margin: 0;
		padding: var(--space-1) var(--space-2);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	[aria-disabled='true'] {
		color: var(--table-ink-muted);
		cursor: default;
	}
	.swatches {
		display: flex;
		gap: var(--space-1);
		padding: var(--space-1);
	}
	/* The swatch colour is data, set inline. A tick marks the chosen one, so colour is not the only cue. */
	.swatch {
		justify-content: center;
		width: var(--table-control-size);
		padding: 0;
		border-radius: var(--radius-round);
		color: var(--on-accent);
	}
	.swatch:focus-visible,
	.swatch[aria-checked='true'] {
		box-shadow: var(--focus);
	}
	.scroll {
		display: grid;
		max-height: min(22rem, 60dvh);
		overflow-y: auto;
	}
	form {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-1);
	}
	label {
		display: grid;
		gap: var(--space-1);
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	input {
		min-height: var(--table-control-size);
		border-color: var(--surface-table-line);
		background: var(--table-control);
		color: var(--table-ink);
	}
	.row {
		display: flex;
		justify-content: end;
		gap: var(--space-2);
	}
	.row label {
		flex: 1;
	}
	.row button {
		justify-content: center;
		padding: 0 var(--space-3);
		background: var(--table-control);
	}
	@media (hover: hover) {
		.row button:hover {
			background: var(--table-control-active);
		}
	}
	.row .primary {
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-weight: var(--weight-bold);
	}
	@media (hover: hover) {
		.row .primary:hover {
			background: var(--table-accent-bright);
		}
	}
	.row .danger-fill {
		background: var(--table-danger);
	}
	@media (hover: hover) {
		.row .danger-fill:hover {
			background: var(--danger-hover);
		}
	}
	.ask {
		max-width: 16rem;
		margin: 0;
		padding: var(--space-2);
		text-wrap: pretty;
	}
	.item-menu > .row {
		padding: 0 var(--space-1) var(--space-1);
	}
</style>
