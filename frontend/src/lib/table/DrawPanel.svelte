<script lang="ts">
	// Bare drawing controls for task 320. Task 359 replaces this panel.
	import { drawColors, drawWidths, type Drawing, type Pen } from './state';
	let {
		pen = $bindable(),
		drawings,
		send
	}: { pen: Pen; drawings: Drawing[]; send: (type: string, payload: unknown) => void } = $props();
</script>

<section class="draw" aria-label="Drawing tools">
	<b>Draw</b>
	<div class="row">
		{#each ['off', 'stroke', 'text'] as t (t)}<button
				aria-pressed={pen.tool === t}
				onclick={() => (pen.tool = t as Pen['tool'])}
				>{t === 'off' ? 'Off' : t === 'stroke' ? 'Stroke' : 'Note'}</button
			>{/each}
	</div>
	{#if pen.tool !== 'off'}
		<div class="row">
			{#each drawColors as c (c)}<button
					aria-label="Color {c}"
					aria-pressed={pen.color === c}
					style="background:{c}"
					onclick={() => (pen.color = c)}
				></button>{/each}
		</div>
		<div class="row">
			{#each drawWidths as w (w)}<button
					aria-label="Width {w}"
					aria-pressed={pen.width === w}
					onclick={() => (pen.width = w)}>{w}</button
				>{/each}
		</div>
		<input aria-label="Note text" maxlength="200" placeholder="Note text" bind:value={pen.text} />
	{/if}
	{#each drawings as d, i (d.id)}<div class="row">
			<span>{d.kind === 'text' ? `Note: ${d.text}` : `Stroke ${i + 1}`}</span><button
				aria-label="Remove {d.kind} {d.id}"
				onclick={() => send('drawing.remove', { id: d.id })}>✕</button
			>
		</div>{/each}
</section>

<style>
	.draw {
		position: absolute;
		z-index: var(--z-panel);
		left: max(518px, calc(50% - 110px));
		bottom: 18px;
		display: grid;
		gap: 6px;
		width: 220px;
		max-height: 40vh;
		overflow: auto;
		padding: 8px;
		border: 1px solid var(--line);
		border-radius: 12px;
		background: var(--surface-table-raised);
		font: 13px system-ui;
	}
	.row {
		display: flex;
		gap: 4px;
		align-items: center;
		justify-content: space-between;
	}
	.row span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	button {
		padding: 0 var(--space-2);
		min-width: 36px;
		min-height: 36px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--paper);
		color: var(--ink);
		cursor: pointer;
	}
	button:hover:not(:disabled) {
		background: var(--paper-deep);
	}
	button[aria-pressed='true'] {
		outline: 2px solid var(--accent);
	}
	input {
		min-height: 36px;
		padding: 4px;
	}
	@media (max-width: 600px) {
		.draw {
			right: 8px;
			bottom: 140px;
			width: min(86vw, 220px);
		}
	}
</style>
