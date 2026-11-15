<script lang="ts" module>
	import type { Component } from 'svelte';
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
	import type { ToolId } from './tools';

	export const toolIcons: Record<ToolId, Component> = {
		move: MousePointer2,
		pan: Hand,
		fog: Eye,
		walls: BrickWall,
		draw: Pencil,
		measure: Ruler,
		pointer: Crosshair,
		text: Type
	};
</script>

<script lang="ts">
	import { toolEnabled, tools, visibleTools } from './tools';

	let {
		role,
		perms,
		active = $bindable(),
		panel = $bindable(),
		canUndo,
		canRedo,
		undo,
		redo,
		layout = 'bar'
	}: {
		role: string;
		perms: Record<string, boolean>;
		active: ToolId;
		panel: string | null;
		canUndo: boolean;
		canRedo: boolean;
		undo: () => void;
		redo: () => void;
		/** 'grid' is the phone tools sheet: named tools, no DM panel buttons. */
		layout?: 'bar' | 'grid';
	} = $props();
	let grid = $derived(layout === 'grid');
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
	{@const Icon = toolIcons[id]}
	{@const off = !toolEnabled(tool, role, perms)}
	<button
		type="button"
		aria-label={tool.label}
		aria-pressed={active === id}
		aria-disabled={off}
		data-tip={hint(tool.label, tool.key, off)}
		data-tip-side="right"
		onclick={() => !off && (active = id)}
		><Icon />{#if grid}<span>{tool.label}</span>{/if}</button
	>
{/snippet}

<div
	class={grid ? 'grid' : 'bar'}
	role="toolbar"
	aria-label="Table tools"
	aria-orientation={grid ? undefined : 'vertical'}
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
		onclick={undo}
		><Undo2 />{#if grid}<span>Undo</span>{/if}</button
	>
	<button
		type="button"
		aria-label="Redo"
		data-tip="Redo (Ctrl+Shift+Z)"
		data-tip-side="right"
		disabled={!canRedo}
		onclick={redo}
		><Redo2 />{#if grid}<span>Redo</span>{/if}</button
	>
	{#if role === 'dm' && !grid}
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
	/* The phone tools sheet: named tools in a grid. */
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(4.5rem, 1fr));
		gap: var(--space-1);
	}
	.grid .group {
		display: contents;
	}
	.grid hr {
		grid-column: 1 / -1;
	}
	.grid button {
		flex-direction: column;
		gap: var(--space-1);
		width: auto;
		height: auto;
		min-height: calc(var(--tap) + var(--space-4));
		padding: var(--space-1);
		font: var(--weight-medium) var(--text-xs) / 1.2 var(--font);
	}
	/* Short desktop screens: smaller buttons, so the whole bar fits above the dice. */
	@media (min-width: 601px) and (max-height: 940px) {
		.bar,
		.group {
			gap: calc(var(--space-1) / 2);
		}
		.bar button {
			width: var(--table-control-compact);
			height: var(--table-control-compact);
		}
	}
</style>
