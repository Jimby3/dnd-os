<script lang="ts">
	import { Check, CircleAlert, LoaderCircle } from '@lucide/svelte';
	import Button from './Button.svelte';

	// The live region stays in the page, so a screen reader announces each change of text.
	let { state, onretry }: { state: 'idle' | 'saving' | 'saved' | 'error'; onretry?: () => void } = $props();
</script>

<div class={['save-state', state]} role="status">
	{#if state === 'saving'}
		<LoaderCircle class="spin" size={16} aria-hidden="true" /> Saving…
	{:else if state === 'saved'}
		<Check size={16} aria-hidden="true" /> Saved
	{:else if state === 'error'}
		<CircleAlert size={16} aria-hidden="true" /> Couldn't save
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
