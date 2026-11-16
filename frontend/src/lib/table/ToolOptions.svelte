<script lang="ts">
	import type { Component } from 'svelte';
	import {
		Brush,
		Check,
		Circle,
		Eraser,
		Eye,
		EyeOff,
		LocateFixed,
		Pentagon,
		Pin,
		Ruler,
		Slash,
		Square,
		Trash2
	} from '@lucide/svelte';
	import { drawColors, drawWidths, type Pen } from './state';
	import { tools, type Choice, type ToolId } from './tools';

	// Each mode has an icon beside its name, by group and mode.
	const modeIcons: Record<string, Component> = {
		'fogMode.reveal': Eye,
		'fogMode.hide': EyeOff,
		'fogShape.rect': Square,
		'fogShape.poly': Pentagon,
		'measure.line': Ruler,
		'measure.range': Circle,
		'drawMode.brush': Brush,
		'drawMode.line': Slash,
		'drawMode.rect': Square,
		'drawMode.circle': Circle,
		'drawMode.eraser': Eraser
	};

	let {
		active,
		choice = $bindable(),
		pen = $bindable(),
		selectFogMode = $bindable(),
		clearFog,
		deleteWall,
		clearDrawings,
		canClearAll = false,
		canFocus = false
	}: {
		active: ToolId;
		choice: Choice;
		pen: Pen;
		selectFogMode: boolean;
		clearFog: () => void;
		/** Removes the selected wall. Unset when no wall is selected. */
		deleteWall?: () => void;
		/** Removes the user's drawings, or every drawing when `mine` is false. */
		clearDrawings: (mine: boolean) => void;
		/** The DM may clear every drawing. */
		canClearAll?: boolean;
		/** The DM may focus players on a ping. */
		canFocus?: boolean;
	} = $props();

	let tool = $derived(tools.find((t) => t.id === active)!);
	let asked = $state(false);
	// Leaving the Fog tool cancels a pending confirmation.
	let confirming = $derived(asked && active === 'fog');
	let digit = $derived(
		Object.fromEntries((tool.groups ?? []).flatMap((g) => g.modes).map((m, i) => [m.id, i + 1]))
	);
	let hasOptions = $derived(!!tool.groups || ['fog', 'walls', 'draw', 'text', 'pointer'].includes(active));
</script>

{#if hasOptions}
	<div class="options" role="group" aria-label="{tool.label} options">
		{#each tool.groups ?? [] as group (group.id)}
			<div class="row" role="group" aria-label={group.label}>
				{#each group.modes as m (m.id)}
					{@const Icon = modeIcons[`${group.id}.${m.id}`]}
					<button
						type="button"
						class="mode"
						aria-pressed={choice[group.id] === m.id}
						aria-label={m.label}
						data-tip="{m.label} ({digit[m.id]})"
						onclick={() => (choice[group.id] = m.id)}
						>{#if Icon}<Icon size={16} aria-hidden="true" />{/if}<span class="label">{m.label}</span></button
					>
				{/each}
			</div>
		{/each}
		{#if active === 'measure'}
			<span class="hint measure-hint"
				>Drag to measure.&nbsp;<span class="fine">Click adds a waypoint. Double-click ends.</span></span
			>
			<div class="row" role="group" aria-label="Measure actions">
				<button
					type="button"
					aria-pressed={choice.measureKeep === 'on'}
					data-tip="Keep the measurement on the map"
					onclick={() => (choice.measureKeep = choice.measureKeep === 'on' ? 'off' : 'on')}
					><Pin size={16} aria-hidden="true" />Keep</button
				>
				<button
					type="button"
					data-tip="Clear your measurement (Esc)"
					onclick={() => window.dispatchEvent(new Event('table-measure-clear'))}
					><Trash2 size={16} aria-hidden="true" />Clear</button
				>
			</div>
		{/if}
		{#if active === 'pointer'}
			<span class="hint phone-hidden"
				>Long-press pings.<span class="fine"
					>&nbsp;Double-click pings too.{#if canFocus}&nbsp;Shift+ping focuses players.{/if}</span
				></span
			>
			<div class="row" role="group" aria-label="Pointer settings">
				<button
					type="button"
					aria-pressed={choice.pointerShow !== 'off'}
					data-tip="Show other users' pointers"
					onclick={() => (choice.pointerShow = choice.pointerShow === 'off' ? 'on' : 'off')}
					>{#if choice.pointerShow === 'off'}<EyeOff size={16} aria-hidden="true" />{:else}<Eye
							size={16}
							aria-hidden="true"
						/>{/if}Show pointers</button
				>
				{#if canFocus}<button
						type="button"
						aria-pressed={choice.pointerFocus === 'on'}
						data-tip="Your pings pan every player view"
						onclick={() => (choice.pointerFocus = choice.pointerFocus === 'on' ? 'off' : 'on')}
						><LocateFixed size={16} aria-hidden="true" />Focus players</button
					>{/if}
			</div>
		{/if}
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
		{#if active === 'text'}
			<span class="hint">Click the map to add a note.</span>
		{/if}
		{#if active === 'draw' || active === 'text'}
			<div class="row" role="group" aria-label="Clear drawings">
				<button type="button" data-tip="Remove your drawings and notes" onclick={() => clearDrawings(true)}
					><Trash2 size={16} aria-hidden="true" />Clear mine</button
				>
				{#if canClearAll}<button
						type="button"
						data-tip="Remove every drawing and note"
						onclick={() => clearDrawings(false)}>Clear all</button
					>{/if}
			</div>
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
	.options > .row + .hint,
	.options > .hint + .row {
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
	button[aria-pressed='true'] {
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
	/* Waypoints need a mouse, and the phone strip has no room for the long hint. */
	@media (pointer: coarse), (max-width: 600px) {
		.fine {
			display: none;
		}
	}
	@media (max-width: 600px) {
		.measure-hint,
		.phone-hidden {
			display: none;
		}
		.options > :is(.measure-hint, .phone-hidden) + .row {
			padding-inline-start: 0;
			border-inline-start: none;
		}
	}
	/* On a phone the strip stays one line and scrolls sideways. Mode buttons show icons only. */
	@media (max-width: 600px) {
		.options,
		.row {
			flex-wrap: nowrap;
		}
		.options {
			justify-content: flex-start;
			overflow-x: auto;
		}
		.options > * {
			flex: none;
		}
		.hint {
			white-space: nowrap;
		}
		.mode:has(:global(svg)) .label {
			display: none;
		}
	}
</style>
