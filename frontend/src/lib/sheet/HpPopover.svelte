<script lang="ts">
	import { tick } from 'svelte';
	import Stepper from './Stepper.svelte';
	import type { SheetStore } from './sheet.svelte.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
	let open = $state(false);
	let root: HTMLElement;
	let trigger: HTMLButtonElement | undefined = $state();
	const id = $props.id();
	let d = $derived(store.data);
	const touch = () => store.touch();

	async function show() {
		open = true;
		await tick();
		root.querySelector('input')?.focus();
	}
	function close(restore = true) {
		open = false;
		if (restore) trigger?.focus();
	}
</script>

<svelte:window
	onclick={(event) => {
		if (open && !root.contains(event.target as Node)) close(false);
	}}
/>

<div class="hp" bind:this={root}>
	{#if readonly}
		<span class="value">{d.hit_points ?? 0} / {d.hit_point_maximum ?? 0}</span>
	{:else}
		<button
			type="button"
			class="value"
			bind:this={trigger}
			aria-haspopup="dialog"
			aria-expanded={open}
			aria-controls={open ? id : undefined}
			aria-label="Hit points {d.hit_points ?? 0} of {d.hit_point_maximum ?? 0}. Edit"
			onclick={() => (open ? close() : show())}
		>
			{d.hit_points ?? 0} / {d.hit_point_maximum ?? 0}
		</button>
	{/if}
	{#if d.temporary_hit_points}<span class="temp">+{d.temporary_hit_points} temp</span>{/if}
	{#if open}
		<div
			{id}
			class="pop"
			role="dialog"
			aria-label="Hit points"
			tabindex="-1"
			onkeydown={(event) => event.key === 'Escape' && close()}
		>
			<div class="row">
				<span>Current</span><Stepper
					bind:value={store.data.hit_points}
					label="Current hit points"
					oninput={touch}
				/>
			</div>
			<div class="row">
				<span>Maximum</span><Stepper
					bind:value={store.data.hit_point_maximum}
					label="Maximum hit points"
					oninput={touch}
				/>
			</div>
			<div class="row">
				<span>Temporary</span><Stepper
					bind:value={store.data.temporary_hit_points}
					label="Temporary hit points"
					oninput={touch}
				/>
			</div>
			<div class="row">
				<span>Hit dice</span>
				<input type="text" aria-label="Hit dice" bind:value={store.data.hit_dice} oninput={touch} />
			</div>
			<div class="row">
				<span>Death saves, passed</span>
				<Stepper
					bind:value={store.data.death_save_successes}
					label="Death saves passed"
					max={3}
					oninput={touch}
				/>
			</div>
			<div class="row">
				<span>Death saves, failed</span>
				<Stepper
					bind:value={store.data.death_save_failures}
					label="Death saves failed"
					max={3}
					oninput={touch}
				/>
			</div>
		</div>
	{/if}
</div>

<style>
	.hp {
		position: relative;
		display: grid;
		justify-items: center;
	}
	button.value {
		border-radius: var(--radius-sm);
		padding: 0 var(--space-1);
		font: inherit;
		font-variant-numeric: tabular-nums;
	}
	@media (hover: hover) {
		button.value:hover {
			background: var(--control);
		}
	}
	/* Out of flow, so typing temporary hit points does not move the header. */
	.temp {
		position: absolute;
		inset-block-start: 100%;
		white-space: nowrap;
		color: var(--ink-muted);
		font-size: var(--text-xs);
		font-weight: normal;
	}
	.pop {
		position: absolute;
		inset-block-start: 100%;
		inset-inline-start: 50%;
		translate: -50% 0;
		z-index: var(--z-popover);
		display: grid;
		gap: var(--space-2);
		width: 21rem;
		margin-top: var(--space-1);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		padding: var(--space-3);
		background: var(--surface);
		box-shadow: var(--shadow-modal);
		font-size: var(--text-sm);
		font-weight: normal;
		text-align: start;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
	}
	.row input[type='text'] {
		width: 9.5rem;
	}
	/* Phones open the popover as a sheet along the bottom edge, like Menu. */
	@media (max-width: 720px) {
		.pop {
			position: fixed;
			inset-inline: var(--space-2);
			inset-block: auto var(--space-2);
			translate: none;
			width: auto;
			margin-top: 0;
		}
	}
</style>
