<script lang="ts">
	import { onMount, type Snippet } from 'svelte';

	let {
		tabs,
		value = $bindable(),
		label,
		header,
		panel
	}: {
		tabs: { id: string; label: string }[];
		value: string;
		label: string;
		/** Sits above the tab list. Header and tab list stick together while the page scrolls. */
		header?: Snippet;
		panel: Snippet<[string]>;
	} = $props();

	const id = $props.id();
	let buttons: Record<string, HTMLButtonElement> = {};

	// The hash keeps the open tab through a reload and in a shared link.
	const fromHash = () => {
		const hash = location.hash.slice(1);
		if (tabs.some((tab) => tab.id === hash)) value = hash;
	};
	const select = (next: string, focus = false) => {
		value = next;
		history.replaceState(null, '', `#${next}`);
		if (focus) buttons[next]?.focus();
	};
	onMount(fromHash);
	function onkeydown(event: KeyboardEvent) {
		const at = tabs.findIndex((tab) => tab.id === value);
		const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: tabs.length - 1 }[event.key];
		if (to === undefined) return;
		event.preventDefault();
		select(tabs[(to + tabs.length) % tabs.length].id, true);
	}
</script>

<svelte:window onhashchange={fromHash} />

<div class="sticky">
	{@render header?.()}
	<div class="tablist" role="tablist" aria-label={label}>
		{#each tabs as tab (tab.id)}
			<button
				bind:this={buttons[tab.id]}
				id="{id}-{tab.id}"
				role="tab"
				type="button"
				aria-selected={tab.id === value}
				aria-controls={tab.id === value ? `${id}-panel` : undefined}
				tabindex={tab.id === value ? 0 : -1}
				onclick={() => select(tab.id)}
				{onkeydown}
			>
				{tab.label}
			</button>
		{/each}
	</div>
</div>
<div id="{id}-panel" role="tabpanel" aria-labelledby="{id}-{value}" tabindex="-1">
	{@render panel(value)}
</div>

<style>
	.sticky {
		position: sticky;
		top: 0;
		z-index: var(--z-panel);
		margin-inline: calc(-1 * var(--space-3));
		padding-inline: var(--space-3);
		background: var(--bg);
	}
	.tablist {
		display: flex;
		gap: var(--space-1);
		overflow-x: auto;
		border-bottom: 1px solid var(--line);
		scrollbar-width: none;
	}
	button {
		flex: none;
		min-height: var(--control-height);
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		padding: 0 var(--space-3);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		-webkit-tap-highlight-color: transparent;
	}
	button[aria-selected='true'] {
		border-bottom-color: var(--accent);
		color: var(--ink);
	}
	@media (hover: hover) {
		button:hover {
			color: var(--ink);
		}
	}
	@media (max-width: 480px) {
		.tablist {
			gap: 0;
		}
		button {
			padding: 0 var(--space-2);
		}
	}
	[role='tabpanel'] {
		padding-top: var(--space-4);
	}
	[role='tabpanel']:focus-visible {
		outline: none;
		box-shadow: var(--focus);
	}
</style>
