<script lang="ts">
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
		title={hint(tool.label, tool.key, off)}
		onclick={() => !off && (active = id)}><Icon /></button
	>
{/snippet}

<div
	class="bar"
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
	<button type="button" aria-label="Undo" title="Undo (Ctrl+Z)" disabled={!canUndo} onclick={undo}
		><Undo2 /></button
	>
	<button type="button" aria-label="Redo" title="Redo (Ctrl+Shift+Z)" disabled={!canRedo} onclick={redo}
		><Redo2 /></button
	>
	{#if role === 'dm'}
		<hr />
		{#each panels as p (p.id)}
			<button
				type="button"
				aria-label={p.label}
				aria-pressed={panel === p.id}
				title={p.label}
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
		background: var(--surface-table-raised);
		box-shadow: var(--table-shadow);
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding-top: var(--space-1);
		border-top: 2px solid var(--table-accent);
	}
	hr {
		width: 100%;
		margin: 0;
		border: 0;
		border-top: 1px solid var(--surface-table-line);
	}
	button {
		display: flex;
		align-items: center;
		justify-content: center;
		min-width: 2.25rem;
		min-height: 2.25rem;
		padding: 0;
		border: 1px solid transparent;
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		cursor: pointer;
	}
	button:hover:not(:disabled, [aria-disabled='true']) {
		background: var(--table-control-active);
	}
	button:focus-visible {
		outline: 2px solid var(--table-accent-bright);
	}
	button[aria-pressed='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	button:disabled,
	button[aria-disabled='true'] {
		opacity: 0.4;
		cursor: not-allowed;
	}
	/* Phones get full touch targets. The bar scrolls sideways there. */
	@media (max-width: 600px) {
		button {
			min-width: 2.75rem;
			min-height: 2.75rem;
		}
		.bar,
		.group {
			flex-direction: row;
			overflow-x: auto;
		}
		.group {
			padding-top: 0;
			padding-left: var(--space-1);
			border-top: 0;
			border-left: 2px solid var(--table-accent);
		}
		hr {
			width: auto;
			align-self: stretch;
			border-top: 0;
			border-left: 1px solid var(--surface-table-line);
		}
	}
</style>
