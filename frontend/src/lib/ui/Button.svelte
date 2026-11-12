<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';

	type Props = HTMLButtonAttributes & {
		href?: string;
		variant?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'icon';
		size?: 'md' | 'sm';
		children: Snippet;
	};
	let {
		href,
		variant = 'primary',
		size = 'md',
		type = 'button',
		class: extra,
		children,
		...rest
	}: Props = $props();
</script>

{#if href}
	<a class={['button', variant, size, extra]} {href}>{@render children()}</a>
{:else}
	<button class={['button', variant, size, extra]} {type} {...rest}>{@render children()}</button>
{/if}

<style>
	.button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-height: 2.75rem;
		border: 1px solid var(--accent);
		border-radius: var(--radius-sm);
		padding: 0.55rem 1rem;
		background: var(--accent);
		color: var(--on-accent);
		text-decoration: none;
	}
	.button:hover:not(:disabled) {
		border-color: var(--accent-hover);
		background: var(--accent-hover);
		color: var(--on-accent);
	}
	.secondary {
		background: transparent;
		color: var(--accent);
	}
	.danger {
		border-color: var(--danger);
		background: var(--danger);
	}
	.danger:hover:not(:disabled) {
		border-color: var(--danger);
		background: var(--danger);
		filter: brightness(1.1);
	}
	.ghost,
	.icon {
		border-color: transparent;
		background: transparent;
		color: inherit;
	}
	.ghost:hover:not(:disabled),
	.icon:hover:not(:disabled) {
		border-color: transparent;
		background: var(--paper-deep);
		color: inherit;
	}
	.icon {
		min-width: 2.75rem;
		padding: 0;
	}
	.sm {
		min-height: 2rem;
		padding: 0.25rem 0.55rem;
	}
	.icon.sm {
		min-width: 2rem;
		padding: 0;
	}
	.button:disabled {
		cursor: not-allowed;
		opacity: 0.65;
	}
</style>
