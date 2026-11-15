<script lang="ts">
	// One tooltip for the table. A control opts in with data-tip="Name (key)".
	// data-tip-side picks the side: right, left, top, top-start, bottom-end, or bottom (the default).
	// The -start and -end sides keep a tooltip at a screen edge on screen.
	// The control keeps its own aria-label. The tooltip is visual only.
	let tip = $state<{ text: string; x: number; y: number; side: string } | null>(null);
	let timer: ReturnType<typeof setTimeout> | undefined;

	function place(el: HTMLElement) {
		const r = el.getBoundingClientRect();
		let side = el.dataset.tipSide ?? 'bottom';
		// The phone tool bar is a row at the bottom.
		if (side === 'right' && window.matchMedia('(max-width: 600px)').matches) side = 'top';
		const x =
			side === 'right' || side === 'bottom-end'
				? r.right
				: side === 'left' || side === 'top-start'
					? r.left
					: r.left + r.width / 2;
		const y = side.startsWith('top') ? r.top : side.startsWith('bottom') ? r.bottom : r.top + r.height / 2;
		tip = { text: el.dataset.tip ?? '', x, y, side };
	}
	function show(e: Event, delay: number) {
		const el = (e.target as Element | null)?.closest?.<HTMLElement>('[data-tip]');
		clearTimeout(timer);
		if (!el || !el.dataset.tip) return;
		timer = setTimeout(() => place(el), delay);
	}
	function hide() {
		clearTimeout(timer);
		tip = null;
	}
</script>

<svelte:document
	onpointerover={(e) => (e.pointerType === 'mouse' ? show(e, 350) : hide())}
	onpointerout={hide}
	onpointerdown={hide}
	onfocusin={(e) => {
		if ((e.target as Element).matches?.(':focus-visible')) show(e, 0);
	}}
	onfocusout={hide}
	onkeydown={(e) => e.key === 'Escape' && hide()}
/>
<svelte:window onscroll={hide} onresize={hide} />

{#if tip}
	<div class="tip {tip.side}" aria-hidden="true" style:left="{tip.x}px" style:top="{tip.y}px">
		{tip.text}
	</div>
{/if}

<style>
	.tip {
		position: fixed;
		z-index: var(--z-chrome);
		max-width: 16rem;
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-sm);
		background: var(--surface-table);
		box-shadow: var(--table-shadow);
		color: var(--table-ink);
		font: var(--weight-medium) var(--text-xs) / 1.3 var(--font);
		white-space: nowrap;
		pointer-events: none;
	}
	.bottom {
		translate: -50% var(--table-tip-gap);
	}
	.top {
		translate: -50% calc(-100% - var(--table-tip-gap));
	}
	.bottom-end {
		translate: -100% var(--table-tip-gap);
	}
	.top-start {
		translate: 0 calc(-100% - var(--table-tip-gap));
	}
	.right {
		translate: var(--table-tip-gap) -50%;
	}
	.left {
		translate: calc(-100% - var(--table-tip-gap)) -50%;
	}
	@media (prefers-reduced-motion: no-preference) {
		.tip {
			animation: fade 0.12s ease-out;
		}
		@keyframes fade {
			from {
				opacity: 0;
			}
		}
	}
</style>
