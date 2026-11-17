<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<div class="empty">{@render children()}</div>

<style>
	.empty {
		border: 1px dashed var(--line-strong);
		border-radius: var(--radius-md);
		padding: var(--space-4) var(--space-3);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		text-align: center;
	}
	.empty :global(p) {
		margin: 0;
	}
</style>
