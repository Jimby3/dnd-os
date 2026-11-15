<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<article class="card">{@render children()}</article>

<style>
	.card {
		min-width: 0;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		background: var(--surface);
		box-shadow: var(--shadow);
	}
</style>
