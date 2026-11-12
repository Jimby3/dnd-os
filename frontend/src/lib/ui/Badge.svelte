<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<span class="badge">{@render children()}</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		justify-self: start;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		padding: 0.12rem 0.65rem;
		background: var(--paper-deep);
		color: var(--ink);
		font-size: var(--text-sm);
		font-weight: 600;
		text-transform: capitalize;
	}
</style>
