<script lang="ts">
	// One choice from a few. Native radios keep arrow-key and form behavior.
	type Option = { value: string; label: string; short?: string };
	let {
		name,
		legend,
		options,
		value,
		onchange
	}: {
		name: string;
		legend: string;
		options: Option[];
		value: string;
		onchange: (value: string) => void;
	} = $props();
</script>

<div class="segmented" role="radiogroup" aria-label={legend}>
	{#each options as option (option.value)}
		<label class={{ selected: option.value === value }}>
			<input
				class="sr-only"
				type="radio"
				{name}
				value={option.value}
				checked={option.value === value}
				onchange={() => onchange(option.value)}
			/>
			<span class="full">{option.label}</span><span class="short">{option.short ?? option.label}</span>
		</label>
	{/each}
</div>

<style>
	.segmented {
		display: flex;
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-md);
		padding: var(--space-1);
		background: var(--bg);
	}
	/* Reset the global label rule: a segment is one centered cell. */
	label {
		position: relative;
		display: flex;
		flex: 1 1 0;
		align-items: center;
		justify-content: center;
		min-height: calc(var(--control-height) - var(--space-2));
		border-radius: var(--radius-sm);
		padding: 0 var(--space-3);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		white-space: nowrap;
		cursor: pointer;
	}
	label.selected {
		background: var(--control-active);
		color: var(--ink);
	}
	label:has(:focus-visible) {
		outline: 2px solid transparent;
		box-shadow: var(--focus);
	}
	.short {
		display: none;
	}
	@media (hover: hover) {
		label:not(.selected):hover {
			background: var(--hover);
			color: var(--ink);
		}
	}
	@media (max-width: 600px) {
		.full {
			display: none;
		}
		.short {
			display: inline;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		label {
			transition:
				background-color var(--motion) ease-out,
				color var(--motion) ease-out;
		}
	}
</style>
