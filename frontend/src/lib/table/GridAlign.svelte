<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { onMount } from 'svelte';
	import { fitGrid, lines, nudge, type GridFit } from './gridAlign';

	let {
		url,
		width,
		height,
		grid,
		offsetX = 0,
		offsetY = 0,
		applyLabel = 'Apply grid',
		onapply,
		onclose
	}: {
		url: string;
		width: number;
		height: number;
		grid: number;
		offsetX?: number;
		offsetY?: number;
		applyLabel?: string;
		onapply: (fit: GridFit) => void;
		onclose: () => void;
	} = $props();

	// svelte-ignore state_referenced_locally
	let fit = $state<GridFit>({ grid, offsetX, offsetY });
	let box = $state<{ left: number; top: number; width: number; height: number } | null>(null);
	let cells = $state(4);
	let dragFrom: { x: number; y: number } | null = null;
	let dialog: HTMLDialogElement;
	let svg: SVGSVGElement;
	const valid = $derived(
		fit.grid > 0 && fit.offsetX >= 0 && fit.offsetX < fit.grid && fit.offsetY >= 0 && fit.offsetY < fit.grid
	);
	const verticals = $derived(lines(width, fit.grid, fit.offsetX));
	const horizontals = $derived(lines(height, fit.grid, fit.offsetY));
	const path = $derived(
		[...verticals.map((x) => `M${x} 0V${height}`), ...horizontals.map((y) => `M0 ${y}H${width}`)].join('')
	);

	function point(event: PointerEvent) {
		const at = new DOMPoint(event.clientX, event.clientY).matrixTransform(svg.getScreenCTM()!.inverse());
		return { x: Math.min(width, Math.max(0, at.x)), y: Math.min(height, Math.max(0, at.y)) };
	}
	function fitToBox() {
		if (!box) return;
		const next = fitGrid(box, cells);
		if (next) fit = next;
	}
	function down(event: PointerEvent) {
		(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
		dragFrom = point(event);
		box = { left: dragFrom.x, top: dragFrom.y, width: 0, height: 0 };
	}
	function move(event: PointerEvent) {
		if (!dragFrom) return;
		const to = point(event);
		box = {
			left: Math.min(dragFrom.x, to.x),
			top: Math.min(dragFrom.y, to.y),
			width: Math.abs(to.x - dragFrom.x),
			height: Math.abs(to.y - dragFrom.y)
		};
		fitToBox();
	}
	function up() {
		dragFrom = null;
	}
	function key(event: KeyboardEvent) {
		const step = event.shiftKey ? 10 : 1;
		const moves: Record<string, [number, number]> = {
			ArrowLeft: [-step, 0],
			ArrowRight: [step, 0],
			ArrowUp: [0, -step],
			ArrowDown: [0, step]
		};
		const delta = moves[event.key];
		if (!delta) return;
		event.preventDefault();
		fit = nudge(fit, delta[0], delta[1]);
	}
	onMount(() => dialog.showModal());
</script>

<dialog bind:this={dialog} {onclose} aria-labelledby="align-title">
	<h2 id="align-title">Align grid</h2>
	<p>Drag a box over several printed cells, then enter how many cells it spans across.</p>
	<!-- A drag surface with arrow-key nudging has no native element. role=application is intended here. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
	<div
		class="stage"
		role="application"
		aria-label="Map preview. Drag to measure cells. Arrow keys move the grid by 1 pixel. Shift moves it by 10."
		tabindex="0"
		onpointerdown={down}
		onpointermove={move}
		onpointerup={up}
		onpointercancel={up}
		onkeydown={key}
	>
		<svg bind:this={svg} viewBox="0 0 {width} {height}" aria-hidden="true">
			<image href={url} {width} {height} />
			{#if valid}<path class="grid" d={path} />{/if}
			{#if box}<rect class="box" x={box.left} y={box.top} width={box.width} height={box.height} />{/if}
		</svg>
	</div>
	<div class="fields">
		<label
			>Cells across the box<input
				type="number"
				min="1"
				step="1"
				bind:value={cells}
				oninput={fitToBox}
			/></label
		>
		<label>Spacing (px)<input type="number" min="1" step="0.01" bind:value={fit.grid} /></label>
		<label>Offset X (px)<input type="number" min="0" step="1" bind:value={fit.offsetX} /></label>
		<label>Offset Y (px)<input type="number" min="0" step="1" bind:value={fit.offsetY} /></label>
	</div>
	{#if !valid}<p class="error" role="alert">Spacing must be above 0. Offsets must be inside one cell.</p>{/if}
	<div class="actions">
		<Button variant="secondary" onclick={onclose}>Cancel</Button>
		<Button disabled={!valid} onclick={() => onapply(fit)}>{applyLabel}</Button>
	</div>
</dialog>

<style>
	dialog {
		width: min(60rem, calc(100vw - 2 * var(--gutter)));
		max-height: calc(100dvh - 2 * var(--gutter));
		padding: var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--paper-raised);
		color: var(--ink);
		box-shadow: var(--shadow-modal);
		overflow: auto;
		pointer-events: auto;
	}
	dialog::backdrop {
		background: var(--scrim);
	}
	h2 {
		margin: 0 0 var(--space-1);
		font-size: var(--text-lg);
	}
	p {
		margin: 0 0 var(--space-2);
	}
	.stage {
		border: 1px solid var(--line-strong);
		background: var(--surface-table);
		touch-action: none;
		cursor: crosshair;
	}
	svg {
		display: block;
		width: 100%;
		max-height: 60dvh;
	}
	.stage:focus-visible {
		box-shadow: var(--focus);
		outline: 2px solid transparent;
	}
	.grid {
		fill: none;
		stroke: var(--table-accent-bright);
		stroke-width: 2;
		vector-effect: non-scaling-stroke;
		opacity: 0.8;
	}
	.box {
		fill: none;
		stroke: var(--table-danger);
		stroke-width: 2;
		vector-effect: non-scaling-stroke;
	}
	.fields {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
		gap: var(--space-2);
		margin: var(--space-2) 0;
	}
	label {
		display: grid;
		grid-template-rows: 1fr auto;
		align-items: end;
		gap: var(--space-1);
	}
	input {
		min-height: 2.75rem;
		padding: var(--space-1);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-sm);
		background: var(--paper);
		color: var(--ink);
	}
	.error {
		color: var(--danger);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		justify-content: flex-end;
	}
</style>
