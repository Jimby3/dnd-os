<script lang="ts">
	import { Minus, Plus } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';

	let {
		value = $bindable(),
		label,
		min = 0,
		max,
		oninput
	}: { value?: number | null; label: string; min?: number; max?: number; oninput?: () => void } = $props();

	function step(by: number) {
		value = Math.min(max ?? Infinity, Math.max(min, (value ?? 0) + by));
		oninput?.();
	}
</script>

<div class="stepper">
	<Button variant="secondary" aria-label="Decrease {label}" onclick={() => step(-1)}>
		<Minus size={16} aria-hidden="true" />
	</Button>
	<input type="number" step="1" placeholder="0" {min} {max} aria-label={label} bind:value {oninput} />
	<Button variant="secondary" aria-label="Increase {label}" onclick={() => step(1)}>
		<Plus size={16} aria-hidden="true" />
	</Button>
</div>

<style>
	.stepper {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	.stepper :global(.button) {
		min-width: var(--control-height);
		padding: 0;
	}
	input {
		width: 4.5rem;
		text-align: center;
		appearance: textfield;
	}
	input::-webkit-inner-spin-button,
	input::-webkit-outer-spin-button {
		appearance: none;
		margin: 0;
	}
</style>
