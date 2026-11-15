<script lang="ts">
	import { Plus, Trash2 } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';

	type Entry = { name?: string; detail?: string; dice?: string; modifier?: number };
	let {
		name,
		label,
		item,
		entries = [],
		combat = false
	}: { name: string; label: string; item: string; entries?: Entry[]; combat?: boolean } = $props();

	let next = 0;
	const row = (entry: Entry, fresh = false) => ({ ...entry, id: next++, fresh });
	// Rows start from the saved entries, then the user adds and removes them here.
	let rows = $derived.by(() => {
		const list = $state(entries.map((entry) => row(entry)));
		return list;
	});
	const focusIfFresh = (fresh: boolean) => (el: HTMLInputElement) => {
		if (fresh) el.focus();
	};
</script>

<fieldset class="entries">
	<legend>{label}</legend>
	{#each rows as entry, i (entry.id)}
		<div class={['entry', combat && 'combat']}>
			<label class="name"
				>Name<input
					name="{name}.name"
					bind:value={entry.name}
					maxlength="120"
					required
					{@attach focusIfFresh(entry.fresh)}
				/></label
			>
			{#if combat}
				<label class="hit"
					>To hit<input
						name="{name}.modifier"
						type="number"
						min="-100"
						max="100"
						bind:value={entry.modifier}
					/></label
				>
				<label class="dice"
					>Damage<input
						name="{name}.dice"
						bind:value={entry.dice}
						placeholder="1d8+3"
						title="Use dice like 1d8+3"
						pattern={'\\d{1,2}d(4|6|8|10|12|20|100)([+\\-]\\d{1,3})?'}
						aria-describedby="{name}-{entry.id}-dice"
					/><small id="{name}-{entry.id}-dice">Use dice like 1d8+3</small></label
				>
			{:else}
				<input type="hidden" name="{name}.modifier" value={entry.modifier ?? ''} />
				<input type="hidden" name="{name}.dice" value={entry.dice ?? ''} />
			{/if}
			<label class="detail"
				>Notes<textarea name="{name}.detail" rows="2" maxlength="10000" bind:value={entry.detail}
				></textarea></label
			>
			<div class="remove">
				<Button
					variant="icon"
					aria-label="Remove {entry.name || `${item} ${i + 1}`}"
					onclick={() => rows.splice(i, 1)}><Trash2 size={18} aria-hidden="true" /></Button
				>
			</div>
		</div>
	{:else}
		<p class="muted empty">No {label.toLowerCase()} yet.</p>
	{/each}
	<div class="add">
		<Button variant="secondary" onclick={() => rows.push(row({}, true))}
			><Plus size={16} aria-hidden="true" />Add {item}</Button
		>
	</div>
</fieldset>

<style>
	.entries {
		display: grid;
		gap: var(--space-3);
	}
	.entry {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		grid-template-areas: 'name remove' 'detail detail';
		gap: var(--space-2) var(--space-3);
	}
	.entry + .entry {
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
	}
	.combat {
		grid-template-columns: minmax(0, 1fr) 6rem 9rem auto;
		grid-template-areas: 'name hit dice remove' 'detail detail detail detail';
	}
	.name {
		grid-area: name;
	}
	.hit {
		grid-area: hit;
	}
	.dice {
		grid-area: dice;
	}
	.detail {
		grid-area: detail;
	}
	/* Rows keep their inputs level when the dice error adds a line. */
	.entry > * {
		align-self: start;
	}
	.remove {
		grid-area: remove;
		margin-block-start: calc(var(--text-sm) * 1.5 + var(--space-1));
	}
	.dice small {
		display: none;
		color: var(--danger);
		font-size: var(--text-xs);
		font-weight: normal;
	}
	.dice input:user-invalid {
		border-color: var(--danger);
	}
	.dice input:user-invalid + small {
		display: block;
	}
	.empty {
		margin: 0;
		font-size: var(--text-sm);
	}
	.add {
		justify-self: start;
	}
	@media (max-width: 40rem) {
		.combat {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto;
			grid-template-areas: 'name name remove' 'hit dice dice' 'detail detail detail';
		}
	}
</style>
