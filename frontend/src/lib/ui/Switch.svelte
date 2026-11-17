<script lang="ts">
	// A two-state setting that applies at once. The thumb position shows the state, so color is not the only cue.
	let {
		checked,
		label,
		disabled = false,
		onchange
	}: { checked: boolean; label: string; disabled?: boolean; onchange: (checked: boolean) => void } = $props();
</script>

<button
	type="button"
	role="switch"
	class="switch"
	aria-checked={checked}
	aria-label={label}
	{disabled}
	onclick={() => onchange(!checked)}
>
	<span class={['track', { on: checked }]}><span class="thumb"></span></span>
</button>

<style>
	/* The button is the 44px tap target. The track inside is smaller. */
	.switch {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: var(--tap);
		min-height: var(--tap);
		-webkit-tap-highlight-color: transparent;
	}
	.track {
		display: flex;
		align-items: center;
		width: 2.75rem;
		height: 1.5rem;
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-pill);
		padding: var(--space-1);
		background: var(--control);
	}
	.track.on {
		border-color: var(--accent);
		background: var(--accent);
	}
	.thumb {
		width: 1rem;
		height: 1rem;
		border-radius: var(--radius-round);
		background: var(--ink);
	}
	.on .thumb {
		margin-inline-start: auto;
		background: var(--on-accent);
	}
	.switch:disabled {
		cursor: not-allowed;
		opacity: 0.55;
	}
	@media (prefers-reduced-motion: no-preference) {
		.track {
			transition:
				background-color var(--motion) ease-out,
				border-color var(--motion) ease-out;
		}
	}
</style>
