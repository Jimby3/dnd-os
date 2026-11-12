<script lang="ts">
	let { tone = 'error', children }: { tone?: string; children: import('svelte').Snippet } = $props();
</script>

<div class={`alert ${tone}`} role={tone === 'error' ? 'alert' : 'status'}>{@render children()}</div>

<style>
	.alert {
		border: 1px solid var(--line);
		border-left-width: 4px;
		border-radius: var(--radius-sm);
		padding: 0.75rem 1rem;
		background: var(--paper-raised);
	}
	.error {
		border-left-color: var(--danger);
	}
	.success {
		border-left-color: var(--success);
	}
</style>
