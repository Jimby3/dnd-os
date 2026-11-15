<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	let { value }: { value: string } = $props();
	let copied = $state(false);
	let copyError = $state(false);
	async function copy() {
		try {
			await navigator.clipboard.writeText(value);
			copied = true;
			copyError = false;
			setTimeout(() => (copied = false), 1800);
		} catch {
			copyError = true;
		}
	}
</script>

<div class="copy-field">
	<input aria-label="Invite link" readonly {value} onclick={(event) => event.currentTarget.select()} />
	<Button type="button" variant="secondary" onclick={copy}>{copied ? 'Copied' : 'Copy link'}</Button>
	{#if copyError}<small role="status">Copy is unavailable. Select the link and copy it.</small>{/if}
</div>

<style>
	.copy-field {
		display: flex;
		gap: var(--space-2);
	}
	.copy-field input {
		min-width: 0;
	}
	.copy-field :global(.button) {
		flex: none;
		white-space: nowrap;
	}
	@media (max-width: 500px) {
		.copy-field {
			align-items: stretch;
			flex-direction: column;
		}
	}
</style>
