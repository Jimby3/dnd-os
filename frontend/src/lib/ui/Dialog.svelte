<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		open = $bindable(false),
		title,
		children,
		onclose
	}: { open?: boolean; title: string; children: Snippet; onclose?: () => void } = $props();

	let dialog: HTMLDialogElement;
	const id = $props.id();

	// showModal() moves focus to the first field, traps it, and returns it to the opener on close.
	$effect(() => {
		if (open && !dialog.open) dialog.showModal();
		else if (!open && dialog.open) dialog.close();
	});
</script>

<dialog
	bind:this={dialog}
	aria-labelledby="{id}-title"
	onclose={() => {
		open = false;
		onclose?.();
	}}
	onclick={(event) => event.target === dialog && dialog.close()}
>
	{#if open}
		<div class="body">
			<h2 id="{id}-title">{title}</h2>
			{@render children()}
		</div>
	{/if}
</dialog>

<style>
	dialog {
		width: min(var(--panel-width), 100vw - 2 * var(--space-3));
		max-height: calc(100dvh - 2 * var(--space-3));
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: 0;
		background: var(--surface);
		color: var(--ink);
		box-shadow: var(--shadow-modal);
	}
	dialog::backdrop {
		background: var(--scrim);
	}
	/* The padding sits here, so a click on it does not count as a click on the backdrop. */
	.body {
		padding: var(--space-4);
	}
	h2 {
		margin: 0 0 var(--space-3);
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
	}
	/* The global form rule is a grid with a gap. Dialog forms set their own rhythm. */
	dialog :global(form) {
		display: grid;
		gap: var(--space-3);
	}
	dialog :global(.dialog-buttons) {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}
</style>
