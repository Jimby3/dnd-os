<script lang="ts">
	let {
		label,
		forId,
		hint,
		error,
		children
	}: { label: string; forId: string; hint?: string; error?: string; children: import('svelte').Snippet } =
		$props();
</script>

<div class="field">
	<label for={forId}>{label}</label>
	{@render children()}
	{#if hint}<small class="field-help">{hint}</small>{/if}
	{#if error}<small id={`${forId}-error`} class="field-error">{error}</small>{/if}
</div>

<style>
	.field {
		display: grid;
		gap: var(--space-1);
	}
	.field-help {
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.field-error {
		color: var(--danger);
		font-size: var(--text-xs);
	}
</style>
