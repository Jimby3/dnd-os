<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<span class="badge">{@render children()}</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		justify-self: start;
		border-radius: var(--radius-pill);
		padding: var(--space-1) var(--space-2);
		background: var(--control);
		color: var(--ink-muted);
		font-size: var(--text-xs);
		font-weight: var(--weight-medium);
		line-height: 1;
	}
</style>
