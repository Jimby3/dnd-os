<script lang="ts">
	import {
		Copy,
		Ellipsis,
		Eye,
		EyeOff,
		HeartPulse,
		Lock,
		LockOpen,
		Pencil,
		Swords,
		Trash2
	} from '@lucide/svelte';
	import type { BarAction, MenuView, tokenActions } from './selection';

	// A small tool bar above the selected tokens. It holds the common actions.
	// More opens the item menu under the bar.
	let {
		actions,
		count,
		undoable,
		name,
		bounds,
		run,
		menu,
		combat,
		label = 'Selected tokens'
	}: {
		actions: ReturnType<typeof tokenActions>;
		count: number;
		/** The DM can undo a delete, so a DM delete needs no confirm step. */
		undoable: boolean;
		/** The token name when one token is selected. */
		name: string;
		bounds: { left: number; top: number; right: number; bottom: number };
		run: (action: BarAction) => void;
		/** Opens the item menu at a client point. */
		menu: (x: number, y: number, view: MenuView) => void;
		/** Start combat with the selection, or add it to the running combat. DM only. */
		combat?: { label: string; run: () => void };
		/** The toolbar name. */
		label?: string;
	} = $props();
	let bar = $state<HTMLElement>();
	let width = $state(0);
	let height = $state(0);
	let current = $state(0);
	// Centre the bar above the selection. Below it when there is no room above. Keep it on screen.
	let left = $derived(
		Math.max(8, Math.min(innerWidth - width - 8, (bounds.left + bounds.right) / 2 - width / 2))
	);
	let top = $derived(
		bounds.top - height - 12 >= 8
			? bounds.top - height - 12
			: Math.min(innerHeight - height - 8, bounds.bottom + 12)
	);
	let tokens = $derived(actions.targets);
	let allHidden = $derived(tokens.every((t) => t.hidden));
	let allLocked = $derived(tokens.every((t) => t.locked));
	const below = (view: MenuView) => {
		const r = bar!.getBoundingClientRect();
		menu(r.left, r.bottom + 6, view);
	};
	type Button = { label: string; tip: string; icon: typeof Pencil; onclick: () => void; pressed?: boolean };
	let buttons = $derived(
		[
			actions.rename && {
				label: 'Rename selected',
				tip: 'Rename',
				icon: Pencil,
				onclick: () => below('name')
			},
			actions.conditions && {
				label: 'Conditions for selected',
				tip: 'Conditions',
				icon: HeartPulse,
				onclick: () => below('conditions')
			},
			combat && { label: combat.label, tip: combat.label, icon: Swords, onclick: combat.run },
			actions.hide && {
				label: 'Hidden from players',
				tip: allHidden ? 'Show to players' : 'Hide from players',
				icon: allHidden ? EyeOff : Eye,
				onclick: () => run('hide'),
				pressed: allHidden
			},
			actions.lock && {
				label: 'Locked',
				tip: allLocked ? 'Unlock' : 'Lock',
				icon: allLocked ? Lock : LockOpen,
				onclick: () => run('lock'),
				pressed: allLocked
			},
			actions.duplicate && {
				label: 'Duplicate selected',
				tip: 'Duplicate',
				icon: Copy,
				onclick: () => run('duplicate')
			},
			actions.remove && {
				label: 'Delete selected',
				tip: 'Delete (Del)',
				icon: Trash2,
				onclick: () => (undoable ? run('remove') : below('delete'))
			},
			// The item menu holds token actions only.
			tokens.length > 0 && {
				label: 'More actions',
				tip: 'More (Shift+F10)',
				icon: Ellipsis,
				onclick: () => below('main')
			}
		].filter((b): b is Button => !!b)
	);
	// Arrow keys move focus between the buttons. Tab leaves the bar.
	function keys(e: KeyboardEvent) {
		const list = [...(bar?.querySelectorAll<HTMLElement>('button') ?? [])];
		const at = list.indexOf(document.activeElement as HTMLElement);
		const next =
			e.key === 'ArrowRight'
				? (at + 1) % list.length
				: e.key === 'ArrowLeft'
					? (at - 1 + list.length) % list.length
					: e.key === 'Home'
						? 0
						: e.key === 'End'
							? list.length - 1
							: -1;
		if (next < 0) return;
		e.preventDefault();
		current = next;
		list[next].focus();
	}
</script>

<div
	bind:this={bar}
	bind:offsetWidth={width}
	bind:offsetHeight={height}
	class="bar"
	role="toolbar"
	aria-label={label}
	data-item-bar
	tabindex="-1"
	style:left="{left}px"
	style:top="{top}px"
	onkeydown={keys}
	onfocusin={(e) => {
		const i = [...(bar?.querySelectorAll('button') ?? [])].indexOf(e.target as HTMLButtonElement);
		if (i >= 0) current = i;
	}}
>
	<span class="count"
		>{#if count === 1}{name}{:else}{count} <span class="word">selected</span>{/if}</span
	>
	{#each buttons as b, i (b.label)}
		<button
			type="button"
			tabindex={i === current ? 0 : -1}
			aria-label={b.label}
			aria-pressed={b.pressed}
			data-tip={b.tip}
			data-tip-side="top"
			onclick={b.onclick}><b.icon size={18} aria-hidden="true" /></button
		>
	{/each}
</div>

<style>
	.bar {
		position: fixed;
		z-index: var(--z-panel);
		display: flex;
		align-items: center;
		gap: var(--space-1);
		max-width: calc(100vw - 2 * var(--gutter));
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
	}
	.bar:focus {
		outline: none;
	}
	.count {
		overflow: hidden;
		max-width: 10rem;
		padding-inline: var(--space-2) var(--space-1);
		font: var(--weight-medium) var(--text-sm) / 1.2 var(--font);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	/* The toolbar name says "Selected tokens". A phone shows only the number,
	   and puts the name on its own row so the 44px buttons fit. */
	@media (width < 30rem) {
		.word {
			display: none;
		}
		.bar {
			flex-wrap: wrap;
		}
		.count {
			flex-basis: 100%;
			max-width: none;
			padding-block: var(--space-1) 0;
		}
	}
	/* Reset the global button rule. */
	button {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--table-control-size);
		height: var(--table-control-size);
		padding: 0;
		border: 0;
		border-radius: var(--radius-md);
		background: none;
		color: var(--table-ink);
		cursor: pointer;
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-control);
		}
	}
	button[aria-pressed='true'] {
		background: var(--table-control-active);
		color: var(--table-accent-bright);
	}
</style>
