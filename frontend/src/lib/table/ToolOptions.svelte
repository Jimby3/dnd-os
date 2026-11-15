<script lang="ts">
	import type { Component } from 'svelte';
	import { Check, Circle, Eye, EyeOff, List, Pentagon, Ruler, Square, Trash2 } from '@lucide/svelte';
	import { drawColors, drawWidths, type Pen } from './state';
	import { tools, type Choice, type ToolId } from './tools';

	// Each mode has an icon beside its name.
	const modeIcons: Record<string, Component> = {
		reveal: Eye,
		hide: EyeOff,
		rect: Square,
		poly: Pentagon,
		line: Ruler,
		range: Circle
	};

	let {
		active,
		choice = $bindable(),
		pen = $bindable(),
		selectFogMode = $bindable(),
		clearFog,
		deleteWall,
		drawings = 0,
		listOpen = $bindable(false)
	}: {
		active: ToolId;
		choice: Choice;
		pen: Pen;
		selectFogMode: boolean;
		clearFog: () => void;
		/** Removes the selected wall. Unset when no wall is selected. */
		deleteWall?: () => void;
		/** How many drawings and notes are on the map. */
		drawings?: number;
		/** The drawings list is open below the options. */
		listOpen?: boolean;
	} = $props();

	let tool = $derived(tools.find((t) => t.id === active)!);
	let asked = $state(false);
	// Leaving the Fog tool cancels a pending confirmation.
	let confirming = $derived(asked && active === 'fog');
	let digit = $derived(
		Object.fromEntries((tool.groups ?? []).flatMap((g) => g.modes).map((m, i) => [m.id, i + 1]))
	);
	let hasOptions = $derived(!!tool.groups || ['fog', 'walls', 'draw', 'text'].includes(active));
</script>

{#if hasOptions}
	<div class="options" role="group" aria-label="{tool.label} options">
		{#each tool.groups ?? [] as group (group.id)}
			<div class="row" role="group" aria-label={group.label}>
				{#each group.modes as m (m.id)}
					{@const Icon = modeIcons[m.id]}
					<button
						type="button"
						class="mode"
						aria-pressed={choice[group.id] === m.id}
						data-tip="{m.label} ({digit[m.id]})"
						onclick={() => (choice[group.id] = m.id)}
						>{#if Icon}<Icon size={16} aria-hidden="true" />{/if}{m.label}</button
					>
				{/each}
			</div>
		{/each}
		{#if active === 'walls'}
			<span class="hint">Click points to chain walls. Double-click or Done ends.</span>
			<div class="row" role="group" aria-label="Wall actions">
				<button type="button" onclick={() => window.dispatchEvent(new Event('table-wall-done'))}
					><Check size={16} aria-hidden="true" />Done</button
				>
				{#if deleteWall}<button type="button" onclick={deleteWall}
						><Trash2 size={16} aria-hidden="true" />Delete wall</button
					>{/if}
			</div>
		{/if}
		{#if active === 'draw' || active === 'text'}
			<div class="row" role="group" aria-label="Color">
				{#each drawColors as c (c)}
					<button
						type="button"
						class="swatch"
						aria-label="Color {c}"
						aria-pressed={pen.color === c}
						style:background={c}
						onclick={() => (pen.color = c)}
					></button>
				{/each}
			</div>
		{/if}
		{#if active === 'draw'}
			<div class="row" role="group" aria-label="Width">
				{#each drawWidths as w (w)}
					<button
						type="button"
						aria-label="Width {w}"
						aria-pressed={pen.width === w}
						onclick={() => (pen.width = w)}>{w}</button
					>
				{/each}
			</div>
		{/if}
		{#if active === 'draw' || active === 'text'}
			<button
				type="button"
				class="mode"
				aria-expanded={listOpen}
				aria-controls="drawings-list"
				data-tip="Drawings on the map"
				onclick={() => (listOpen = !listOpen)}
				><List size={16} aria-hidden="true" />Drawings {drawings}</button
			>
		{/if}
		{#if active === 'text'}
			<input
				aria-label="Note text"
				maxlength="200"
				placeholder="Note text, then click the map"
				bind:value={pen.text}
			/>
		{/if}
		{#if active === 'fog'}
			<div class="row" role="group" aria-label="Fog actions">
				<button type="button" aria-pressed={selectFogMode} onclick={() => (selectFogMode = !selectFogMode)}
					>Select fog</button
				>
				{#if confirming}
					<div class="row" role="alertdialog" aria-label="Confirm clear fog">
						<span>Clear all fog?</span>
						<button type="button" onclick={() => (asked = false)}>Cancel</button>
						<button
							type="button"
							class="danger"
							onclick={() => {
								clearFog();
								asked = false;
							}}>Clear fog</button
						>
					</div>
				{:else}
					<button type="button" onclick={() => (asked = true)}>Clear all</button>
				{/if}
			</div>
		{/if}
	</div>
{/if}

<style>
	.options {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: var(--space-1) var(--space-2);
		max-width: 100%;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}
	/* A divider between groups. */
	.options > .row + .row,
	.options > .row + .mode,
	.options > .row + input {
		padding-inline-start: var(--space-2);
		border-inline-start: 1px solid var(--surface-table-line);
	}
	button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-width: var(--table-control-size);
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	@media (hover: hover) {
		button:hover {
			background: var(--table-control);
		}
	}
	button[aria-pressed='true'],
	button[aria-expanded='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	.swatch {
		min-width: 1.75rem;
		min-height: 1.75rem;
		padding: 0;
		border: 2px solid var(--surface-table-line);
		border-radius: var(--radius-round);
	}
	.swatch[aria-pressed='true'] {
		outline: 2px solid var(--table-accent-bright);
		outline-offset: 2px;
	}
	.danger {
		background: var(--table-danger);
		color: var(--table-on-accent);
	}
	@media (hover: hover) {
		.danger:hover {
			background: var(--danger-hover);
		}
	}
	.hint {
		padding: 0 var(--space-2);
		color: var(--table-ink-muted);
	}
	input {
		width: 15rem;
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
	}
	@media (max-width: 600px) {
		input {
			width: 100%;
		}
	}
</style>
