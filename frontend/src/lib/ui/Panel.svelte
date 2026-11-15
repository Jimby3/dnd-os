<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<section class="panel">{@render children()}</section>

<style>
	.panel {
		width: min(100% - 2 * var(--space-3), 31rem);
		margin: 8vh auto;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: clamp(1.25rem, 4vw, 2rem);
		background: var(--surface);
		box-shadow: var(--shadow);
	}
	@media (max-width: 600px) {
		.panel {
			margin: 5vh auto;
		}
	}
</style>
