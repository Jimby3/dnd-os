<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import { IMPORT_KEY } from './import.ts';

	let { open = $bindable(false) }: { open?: boolean } = $props();
	let file = $state('');
	let pending = $state(false);
	let error = $state('');
</script>

<Dialog bind:open title="Import from D&D Beyond" onclose={() => (file = error = '')}>
	<form
		method="POST"
		action="?/preview"
		enctype="multipart/form-data"
		use:enhance={() => {
			pending = true;
			error = '';
			return async ({ result }) => {
				if (result.type === 'success' && result.data?.preview) {
					try {
						sessionStorage.setItem(IMPORT_KEY, JSON.stringify(result.data.preview));
						await goto('/characters/new?import=1');
					} catch {
						error = 'Your browser blocked the import. Allow site storage and try again.';
					}
				} else
					error = String((result.type === 'failure' && result.data?.error) || 'Could not read that PDF.');
				pending = false;
			};
		}}
	>
		<div class="drop">
			<span>{file || 'Drop a character PDF here, or choose a file'}</span>
			<input
				aria-label="Character PDF"
				type="file"
				name="file"
				accept="application/pdf,.pdf"
				required
				onchange={(event) => (file = event.currentTarget.files?.[0]?.name ?? '')}
			/>
		</div>
		<p class="note">PDF only, 10 MB at most.</p>
		<details>
			<summary>How to export</summary>
			<p>
				Open the character on D&D Beyond. Select <strong>Manage</strong> beside the character name, then
				<strong>Export to PDF</strong>.
			</p>
		</details>
		{#if error}<Alert>{error}</Alert>{/if}
		<div class="dialog-buttons">
			<Button variant="secondary" onclick={() => (open = false)}>Cancel</Button>
			<Button type="submit" disabled={pending || !file}>{pending ? 'Reading PDF…' : 'Read PDF'}</Button>
		</div>
	</form>
</Dialog>

<style>
	.drop {
		position: relative;
		display: grid;
		place-items: center;
		min-height: 8rem;
		border: 1px dashed var(--line-strong);
		border-radius: var(--radius-md);
		padding: var(--space-4);
		color: var(--ink-muted);
		text-align: center;
	}
	/* The input covers the zone, so a dropped file lands in it and a click opens the picker. */
	.drop input {
		position: absolute;
		inset: 0;
		width: 100%;
		min-height: 0;
		opacity: 0;
		cursor: pointer;
	}
	.drop:has(:focus-visible) {
		box-shadow: var(--focus);
	}
	@media (hover: hover) {
		.drop:hover {
			border-color: var(--accent);
		}
	}
	.note {
		margin: 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	details p {
		margin: var(--space-2) 0 0;
		font-size: var(--text-sm);
	}
</style>
