<script lang="ts">
	import { drawColors, drawWidths, type Pen } from './state';
	import { tools, type Choice, type ToolId } from './tools';

	let {
		active,
		choice = $bindable(),
		pen = $bindable(),
		selectFogMode = $bindable(),
		clearFog
	}: {
		active: ToolId;
		choice: Choice;
		pen: Pen;
		selectFogMode: boolean;
		clearFog: () => void;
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
					<button
						type="button"
						aria-pressed={choice[group.id] === m.id}
						title="{m.label} ({digit[m.id]})"
						onclick={() => (choice[group.id] = m.id)}>{m.label}</button
					>
				{/each}
			</div>
		{/each}
		{#if active === 'walls'}<span>Drag on the map to draw a wall.</span>{/if}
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
		gap: var(--space-2);
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--surface-table-raised);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}
	button {
		min-width: 2.75rem;
		min-height: 2.75rem;
		padding: 0 var(--space-2);
		border: 1px solid transparent;
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
		cursor: pointer;
	}
	button:hover {
		background: var(--table-control-active);
	}
	button:focus-visible,
	input:focus-visible {
		outline: 2px solid var(--table-accent-bright);
	}
	button[aria-pressed='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	.swatch[aria-pressed='true'] {
		outline: 2px solid var(--table-accent-bright);
		outline-offset: 2px;
	}
	.danger {
		background: var(--table-action);
	}
	input {
		min-height: 2.75rem;
		padding: 0 var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		color: var(--table-ink);
	}
</style>
