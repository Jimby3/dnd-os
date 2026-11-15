<script lang="ts">
	let { children }: { children: import('svelte').Snippet } = $props();
</script>

<div class="panel-page">
	<a class="brand" href="/">dnd-os</a>
	<section class="panel">{@render children()}</section>
</div>

<style>
	.panel-page {
		display: grid;
		gap: var(--space-4);
		width: min(100% - 2 * var(--space-3), var(--panel-width));
		margin: 12vh auto var(--space-6);
	}
	.brand {
		justify-self: start;
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
		text-decoration: none;
	}
	.panel {
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-5);
		background: var(--surface);
	}
	.panel > :global(h1) {
		margin-bottom: var(--space-4);
		font-size: var(--text-xl);
		letter-spacing: normal;
	}
	@media (max-width: 600px) {
		.panel-page {
			margin-top: var(--space-5);
		}
		.panel {
			padding: var(--space-4);
		}
	}
</style>
