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
		gap: var(--space-2);
		min-height: var(--control-height);
		border-radius: var(--radius-md);
		padding: 0 var(--space-3);
		background: var(--accent);
		color: var(--on-accent);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		line-height: 1.2;
		text-decoration: none;
		-webkit-tap-highlight-color: transparent;
	}
	.secondary {
		background: var(--control);
		color: var(--ink);
	}
	.danger {
		background: var(--danger);
	}
	.ghost,
	.icon {
		background: transparent;
		color: inherit;
	}
	@media (hover: hover) {
		.button:hover:not(:disabled) {
			background: var(--accent-hover);
			color: var(--on-accent);
		}
		.secondary:hover:not(:disabled) {
			background: var(--control-active);
			color: var(--ink);
		}
		.danger:hover:not(:disabled) {
			background: var(--danger-hover);
		}
		.ghost:hover:not(:disabled),
		.icon:hover:not(:disabled) {
			background: var(--control);
			color: inherit;
		}
	}
	.icon {
		min-width: var(--control-height);
		padding: 0;
	}
	.sm {
		min-height: var(--control-height-sm);
		border-radius: var(--radius-sm);
		padding: 0 var(--space-2);
	}
	.icon.sm {
		min-width: var(--control-height-sm);
		padding: 0;
	}
	.button:disabled {
		cursor: not-allowed;
		opacity: 0.55;
	}
	@media (prefers-reduced-motion: no-preference) {
		.button {
			transition:
				background-color var(--motion) ease-out,
				color var(--motion) ease-out,
				box-shadow var(--motion) ease-out,
				scale 150ms ease-out;
		}
		.button:active:not(:disabled) {
			scale: 0.96;
		}
	}
</style>
