<script lang="ts">
	// A value that reads as text and becomes an input on hover and focus. Readers get plain text.
	let {
		value = $bindable(),
		label,
		type = 'text',
		readonly = false,
		fit = false,
		oninput,
		placeholder,
		min,
		max
	}: {
		value?: string | number | null;
		label: string;
		type?: 'text' | 'number';
		readonly?: boolean;
		/** Shrink the input to its text. Use it for a value that sits in a sentence. */
		fit?: boolean;
		oninput?: () => void;
		placeholder?: string;
		min?: number;
		max?: number;
	} = $props();
	let width = $derived(
		fit ? `${Math.max(String(value ?? '').length, placeholder?.length ?? 0, 2) + 1}ch` : undefined
	);
</script>

{#if readonly}
	<span class="inline">{value ?? ''}</span>
{:else if type === 'number'}
	<input
		class="inline"
		type="number"
		step="1"
		{placeholder}
		{min}
		{max}
		aria-label={label}
		bind:value
		{oninput}
		style:width
	/>
{:else}
	<input class="inline" type="text" {placeholder} aria-label={label} bind:value {oninput} style:width />
{/if}

<style>
	.inline {
		font: inherit;
		color: inherit;
		text-align: inherit;
	}
	input.inline {
		width: var(--inline-width, 100%);
		/* The global input rule sets a control height. Inline fields sit in a line of text. */
		min-height: 0;
		min-width: 0;
		border: 1px solid transparent;
		border-radius: var(--radius-sm);
		padding: 0 var(--space-1);
		background: transparent;
		font-variant-numeric: tabular-nums;
	}
	input.inline::placeholder {
		color: var(--ink-muted);
	}
	input[type='number'].inline {
		appearance: textfield;
	}
	input.inline::-webkit-inner-spin-button,
	input.inline::-webkit-outer-spin-button {
		appearance: none;
		margin: 0;
	}
	input.inline:focus {
		border-color: var(--line-strong);
		background: var(--bg);
	}
	@media (hover: hover) {
		input.inline:hover:not(:focus) {
			border-color: var(--line);
		}
	}
</style>
