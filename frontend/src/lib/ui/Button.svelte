<script lang="ts">
	let {
		href,
		variant = '',
		type = 'button',
		disabled = false,
		onclick,
		children
	}: {
		href?: string;
		variant?: string;
		type?: 'button' | 'submit' | 'reset';
		disabled?: boolean;
		onclick?: (event: MouseEvent) => void;
		children: import('svelte').Snippet;
	} = $props();
</script>

{#if href}
	<a class={`button ${variant}`} {href}>{@render children()}</a>
{:else}
	<button class={variant} {type} {disabled} {onclick}>{@render children()}</button>
{/if}
