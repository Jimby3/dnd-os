<script lang="ts">
	let { tone = 'error', children }: { tone?: string; children: import('svelte').Snippet } = $props();
</script>

<div class={`alert ${tone}`} role={tone === 'error' ? 'alert' : 'status'}>{@render children()}</div>

<style>
	.alert {
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		padding: var(--space-2) var(--space-3);
		background: var(--control);
		font-size: var(--text-sm);
	}
	.error {
		border-color: var(--danger);
	}
	.success {
		border-color: var(--success);
	}
</style>
