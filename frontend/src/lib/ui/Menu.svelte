<script lang="ts" module>
	export type MenuItem = {
		label: string;
		onselect: () => void;
		danger?: boolean;
		/** Draws a divider above the item. */
		separated?: boolean;
		/** A disabled item stays focusable so a screen reader can read why. */
		disabled?: boolean;
		reason?: string;
	};
</script>

<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { EllipsisVertical } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';

	// face replaces the ellipsis icon, for a menu opened from a visible value such as a status chip.
	let { label, items, face }: { label: string; items: MenuItem[]; face?: Snippet } = $props();
	let open = $state(false);
	let root: HTMLElement;
	let trigger: HTMLElement | undefined = $state();
	let typed = '';
	let typedAt = 0;
	const id = $props.id();

	const entries = () => [...root.querySelectorAll<HTMLElement>('[role="menuitem"]')];
	const focusAt = (index: number) => {
		const all = entries();
		all[(index + all.length) % all.length]?.focus();
	};
	async function show() {
		open = true;
		await tick();
		focusAt(0);
	}
	function close(restore = true) {
		open = false;
		if (restore) trigger?.focus();
	}
	function choose(item: MenuItem) {
		if (item.disabled) return;
		close();
		item.onselect();
	}
	function onkeydown(event: KeyboardEvent) {
		const all = entries();
		const at = all.indexOf(document.activeElement as HTMLElement);
		if (event.key === 'ArrowDown') focusAt(at + 1);
		else if (event.key === 'ArrowUp') focusAt(at - 1);
		else if (event.key === 'Home') focusAt(0);
		else if (event.key === 'End') focusAt(-1);
		else if (event.key === 'Escape') close();
		else if (event.key === 'Tab') return close(false);
		else if (event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
			// Type-ahead: the typed prefix picks the next matching item.
			typed = event.timeStamp - typedAt > 600 ? event.key : typed + event.key;
			typedAt = event.timeStamp;
			const lower = typed.toLowerCase();
			const next = [...all.slice(at + 1), ...all.slice(0, at + 1)].find((el) =>
				el.textContent?.trim().toLowerCase().startsWith(lower)
			);
			next?.focus();
		} else return;
		event.preventDefault();
	}
</script>

<svelte:window
	onclick={(event) => {
		if (open && !root.contains(event.target as Node)) close(false);
	}}
/>

<div class="menu" bind:this={root}>
	<Button
		variant={face ? 'ghost' : 'icon'}
		class={face ? 'custom-face' : undefined}
		aria-label={label}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-controls={open ? id : undefined}
		onclick={() => (open ? close() : show())}
		onkeydown={(event) => {
			if (event.key === 'ArrowDown' && !open) {
				event.preventDefault();
				void show();
			}
		}}
		{@attach (el: HTMLElement) => void (trigger = el)}
	>
		{#if face}{@render face()}{:else}<EllipsisVertical size={18} aria-hidden="true" />{/if}
	</Button>
	{#if open}
		<div class="list" {id} role="menu" aria-label={label} tabindex="-1" {onkeydown}>
			{#each items as item (item.label)}
				{#if item.separated}<div class="divider" role="separator"></div>{/if}
				<button
					type="button"
					role="menuitem"
					tabindex="-1"
					class={['item', item.danger && 'danger']}
					aria-disabled={item.disabled || undefined}
					onclick={() => choose(item)}
				>
					{item.label}
					{#if item.disabled && item.reason}<span class="reason">{item.reason}</span>{/if}
				</button>
			{/each}
		</div>
	{/if}
</div>

<style>
	.menu {
		position: relative;
	}
	.menu :global(.custom-face) {
		padding: 0 var(--space-1);
	}
	.list {
		position: absolute;
		inset-block-start: 100%;
		inset-inline-end: 0;
		z-index: var(--z-popover);
		display: grid;
		min-width: 12rem;
		margin-top: var(--space-1);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		padding: var(--space-1);
		background: var(--surface);
		box-shadow: var(--shadow-modal);
	}
	/* Phones open the menu as a sheet along the bottom edge. */
	@media (max-width: 720px) {
		.menu :global(.button) {
			min-width: var(--tap);
			min-height: var(--tap);
		}
		.list {
			position: fixed;
			inset-inline: var(--space-2);
			inset-block: auto var(--space-2);
			margin-top: 0;
		}
	}
	.item {
		display: grid;
		gap: var(--space-1);
		min-height: var(--control-height);
		align-content: center;
		border-radius: var(--radius-sm);
		padding: var(--space-2) var(--space-3);
		background: transparent;
		color: var(--ink);
		font-size: var(--text-sm);
		text-align: start;
	}
	@media (max-width: 720px) {
		.item {
			min-height: var(--tap);
		}
	}
	.item:focus-visible {
		background: var(--control);
	}
	@media (hover: hover) {
		.item:hover:not([aria-disabled]) {
			background: var(--control);
		}
	}
	.danger {
		color: var(--danger);
	}
	.item[aria-disabled] {
		color: var(--ink-muted);
		cursor: not-allowed;
	}
	.reason {
		font-size: var(--text-xs);
	}
	.divider {
		margin: var(--space-1) 0;
		border-top: 1px solid var(--line);
	}
</style>
