<script lang="ts">
	import { Check, CircleAlert, LoaderCircle } from '@lucide/svelte';
	import Button from './Button.svelte';

	// The live region stays in the page, so a screen reader announces each change of text.
	let {
		state,
		onretry,
		compact = false
	}: {
		state: 'idle' | 'saving' | 'saved' | 'error';
		onretry?: () => void;
		/** On a phone, show the icon only. The text stays for screen readers. */
		compact?: boolean;
	} = $props();
</script>

<div class={['save-state', state, compact && 'compact']} role="status">
	{#if state === 'saving'}
		<LoaderCircle class="spin" size={16} aria-hidden="true" /> <span class="text">Saving…</span>
	{:else if state === 'saved'}
		<Check size={16} aria-hidden="true" /> <span class="text">Saved</span>
	{:else if state === 'error'}
		<CircleAlert size={16} aria-hidden="true" /> <span class="text">Couldn't save</span>
		{#if onretry}<Button variant="ghost" size="sm" onclick={onretry}>Retry</Button>{/if}
	{/if}
</div>

<style>
	.save-state {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--control-height-sm);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.saved {
		color: var(--success);
	}
	.error {
		color: var(--danger);
	}
	@media (max-width: 720px) {
		.compact:not(.error) .text {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.save-state :global(.spin) {
			animation: spin 1s linear infinite;
		}
	}
	@keyframes spin {
		to {
			rotate: 360deg;
		}
	}
</style>
