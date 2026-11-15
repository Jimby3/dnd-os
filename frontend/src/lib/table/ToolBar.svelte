<script lang="ts">
	import type { Component } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import {
		BrickWall,
		Crosshair,
		Eye,
		Hand,
		Clapperboard,
		Layers,
		Library,
		Map,
		MousePointer2,
		Pencil,
		Redo2,
		Ruler,
		Type,
		Undo2,
		Users
	} from '@lucide/svelte';
	import { toolEnabled, tools, visibleTools, type ToolId } from './tools';

	let {
		role,
		perms,
		active = $bindable(),
		panel = $bindable(),
		canUndo,
		canRedo,
		undo,
		redo
	}: {
		role: string;
		perms: Record<string, boolean>;
		active: ToolId;
		panel: string | null;
		canUndo: boolean;
		canRedo: boolean;
		undo: () => void;
		redo: () => void;
	} = $props();

	const icons: Record<ToolId, Component> = {
		move: MousePointer2,
		pan: Hand,
		fog: Eye,
		walls: BrickWall,
		draw: Pencil,
		measure: Ruler,
		pointer: Crosshair,
		text: Type
	};
	const panels = [
		{ id: 'tokens', label: 'Tokens', icon: Users },
		{ id: 'assets', label: 'Asset library', icon: Library },
		{ id: 'map', label: 'Map', icon: Map },
		{ id: 'scenes', label: 'Scenes', icon: Clapperboard },
		{ id: 'shapes', label: 'Shapes', icon: Layers }
	];
	let shown = $derived(visibleTools(role));
	let common = $derived(shown.filter((t) => !t.dmOnly));
	let dm = $derived(shown.filter((t) => t.dmOnly));

	const hint = (label: string, key: string, off: boolean) =>
		off ? `${label} (${key.toUpperCase()}) is turned off by the DM` : `${label} (${key.toUpperCase()})`;

	// On phones the bar scrolls sideways. A fade marks each side that has more tools.
	let more = $state({ start: false, end: false });
	const watchScroll: Attachment<HTMLElement> = (el) => {
		const update = () => {
			const max = el.scrollWidth - el.clientWidth;
			more = { start: el.scrollLeft > 1, end: max > 1 && el.scrollLeft < max - 1 };
		};
		update();
		const observer = new ResizeObserver(update);
		observer.observe(el);
		el.addEventListener('scroll', update, { passive: true });
		return () => {
			observer.disconnect();
			el.removeEventListener('scroll', update);
		};
	};

	// Arrow keys move focus between the bar's buttons.
	function arrows(e: KeyboardEvent) {
		const step = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key];
		if (!step) return;
		const all = [...(e.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>('button')];
		const next =
			all[(all.indexOf(document.activeElement as HTMLButtonElement) + step + all.length) % all.length];
		next.focus();
		e.preventDefault();
	}
</script>

{#snippet toolButton(id: ToolId)}
	{@const tool = tools.find((t) => t.id === id)!}
	{@const Icon = icons[id]}
	{@const off = !toolEnabled(tool, role, perms)}
	<button
		type="button"
		aria-label={tool.label}
		aria-pressed={active === id}
		aria-disabled={off}
		data-tip={hint(tool.label, tool.key, off)}
		data-tip-side="right"
		onclick={() => !off && (active = id)}><Icon /></button
	>
{/snippet}

<div
	class={['bar', { 'more-start': more.start, 'more-end': more.end }]}
	{@attach watchScroll}
	role="toolbar"
	aria-label="Table tools"
	aria-orientation="vertical"
	tabindex="-1"
	onkeydown={arrows}
>
	{#each common as tool (tool.id)}{@render toolButton(tool.id)}{/each}
	{#if dm.length}
		<div class="group dm" role="group" aria-label="Dungeon master tools">
			{#each dm as tool (tool.id)}{@render toolButton(tool.id)}{/each}
		</div>
	{/if}
	<hr />
	<button
		type="button"
		aria-label="Undo"
		data-tip="Undo (Ctrl+Z)"
		data-tip-side="right"
		disabled={!canUndo}
		onclick={undo}><Undo2 /></button
	>
	<button
		type="button"
		aria-label="Redo"
		data-tip="Redo (Ctrl+Shift+Z)"
		data-tip-side="right"
		disabled={!canRedo}
		onclick={redo}><Redo2 /></button
	>
	{#if role === 'dm'}
		<hr />
		{#each panels as p (p.id)}
			<button
				type="button"
				id="open-{p.id}"
				aria-label={p.label}
				aria-pressed={panel === p.id}
				data-tip={p.label}
				data-tip-side="right"
				onclick={() => (panel = panel === p.id ? null : p.id)}><p.icon /></button
			>
		{/each}
	{/if}
</div>

<style>
	.bar {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		max-height: 100%;
		overflow: auto;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		scrollbar-width: none;
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding-top: var(--space-1);
		border-top: 1px solid var(--surface-table-line);
	}
	hr {
		width: 100%;
		margin: 0;
		border: 0;
		border-top: 1px solid var(--surface-table-line);
	}
	button {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: center;
		width: var(--table-control-size);
		height: var(--table-control-size);
		padding: 0;
		border-radius: var(--radius-md);
		color: var(--table-ink);
		cursor: pointer;
	}
	button :global(svg) {
		width: 1.25rem;
		height: 1.25rem;
	}
	@media (hover: hover) {
		button:hover:not(:disabled, [aria-disabled='true'], [aria-pressed='true']) {
			background: var(--table-control);
		}
	}
	button[aria-pressed='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	button:disabled,
	button[aria-disabled='true'] {
		opacity: 0.35;
		cursor: not-allowed;
	}
	/* Short desktop screens: smaller buttons, so the whole bar fits above the dice. */
	@media (min-width: 601px) and (max-height: 940px) {
		.bar,
		.group {
			gap: calc(var(--space-1) / 2);
		}
		button {
			width: var(--table-control-compact);
			height: var(--table-control-compact);
		}
	}
	/* Phones: one row that scrolls sideways. A fade shows there is more. */
	@media (max-width: 600px) {
		.bar,
		.group {
			flex-direction: row;
		}
		.bar {
			overflow-x: auto;
			overscroll-behavior-x: contain;
		}
		.more-end {
			mask-image: linear-gradient(to right, var(--table-ink) calc(100% - var(--space-6)), transparent);
		}
		.more-start {
			mask-image: linear-gradient(to left, var(--table-ink) calc(100% - var(--space-6)), transparent);
		}
		.more-start.more-end {
			mask-image: linear-gradient(
				to right,
				transparent,
				var(--table-ink) var(--space-6),
				var(--table-ink) calc(100% - var(--space-6)),
				transparent
			);
		}
		.group {
			padding-top: 0;
			padding-left: var(--space-1);
			border-top: 0;
			border-left: 1px solid var(--surface-table-line);
		}
		hr {
			width: auto;
			align-self: stretch;
			border-top: 0;
			border-left: 1px solid var(--surface-table-line);
		}
	}
</style>
