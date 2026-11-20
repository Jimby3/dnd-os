<script lang="ts">
	import { tick } from 'svelte';
	import { Plus, Trash2 } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';
	import { validDice } from './entries.ts';
	import { signed } from './modifiers.ts';
	import type { EntryList, SheetStore } from './sheet.svelte.ts';

	let {
		store,
		list,
		label,
		item,
		combat = false,
		readonly
	}: {
		store: SheetStore;
		list: EntryList;
		label: string;
		item: string;
		/** Attacks and spells also have a to-hit number and damage dice. */
		combat?: boolean;
		readonly: boolean;
	} = $props();

	const id = $props.id();
	let entries = $derived(store.data[list] ?? []);
	let open: number | null = $state(null);
	let nameInput: HTMLInputElement | undefined = $state();
	const touch = () => store.touch();

	/** Opens one row (or none). A row that never got a name is dropped when it closes. */
	function show(next: number | null) {
		const from = open;
		if (from !== null && from !== next && !entries[from]?.name?.trim()) {
			entries.splice(from, 1);
			if (next !== null && next > from) next--;
		}
		open = next;
	}
	async function add() {
		// Push through the store's own array. The value of `??=` is the raw array, which the page does not watch.
		store.data[list] ??= [];
		store.data[list]!.push({ name: '' });
		show(store.data[list]!.length - 1);
		await tick();
		nameInput?.focus();
	}
	function remove(index: number) {
		const named = entries[index].name?.trim();
		if (named) store.remove(list, index);
		else entries.splice(index, 1);
		if (open === index) open = null;
		else if (open !== null && open > index) open--;
	}
	const first = (text?: string) => text?.split('\n')[0] ?? '';
</script>

<section aria-labelledby="{id}-title">
	<h2 id="{id}-title">{label}</h2>
	<ul>
		{#each entries as entry, i (entry)}
			<li class={{ open: open === i }}>
				{#if open === i}
					<div class="form">
						<label class="name">
							Name
							<input bind:value={entry.name} bind:this={nameInput} maxlength="120" oninput={touch} />
						</label>
						{#if combat}
							<label class="hit">
								To hit
								<input type="number" min="-100" max="100" bind:value={entry.modifier} oninput={touch} />
							</label>
							<div class="dice">
								<label for="{id}-{i}-damage">Damage</label>
								<input
									id="{id}-{i}-damage"
									bind:value={entry.dice}
									placeholder="1d8+3"
									maxlength="32"
									aria-invalid={Boolean(entry.dice && !validDice(entry.dice))}
									aria-describedby="{id}-{i}-dice"
									oninput={touch}
								/>
								<small id="{id}-{i}-dice" class={{ bad: entry.dice && !validDice(entry.dice) }}>
									Use dice like 1d8+3
								</small>
							</div>
						{/if}
						<label class="detail">
							Notes
							<textarea rows="3" maxlength="10000" bind:value={entry.detail} oninput={touch}></textarea>
						</label>
						<div class="done">
							<Button variant="secondary" size="sm" onclick={() => show(null)}>Done</Button>
						</div>
					</div>
				{:else if readonly}
					<div class="summary static">
						<span class="title">{entry.name}</span>
						{@render facts(entry)}
						{#if entry.detail}<span class="note full">{entry.detail}</span>{/if}
					</div>
				{:else}
					<button type="button" class="summary" onclick={() => show(i)}>
						<span class="title">{entry.name || `New ${item}`}</span>
						{@render facts(entry)}
						<span class="note">{first(entry.detail)}</span>
					</button>
				{/if}
				{#if !readonly}
					<Button
						variant="icon"
						aria-label="Remove {entry.name || `${item} ${i + 1}`}"
						onclick={() => remove(i)}
					>
						<Trash2 size={18} aria-hidden="true" />
					</Button>
				{/if}
			</li>
		{:else}
			<li class="empty muted">No {label.toLowerCase()} yet.</li>
		{/each}
	</ul>
	{#if !readonly}
		<Button variant="secondary" onclick={add}><Plus size={16} aria-hidden="true" />Add {item}</Button>
	{/if}
</section>

{#snippet facts(entry: { modifier?: number | null; dice?: string })}
	{#if combat && entry.modifier != null}<span class="fact">{signed(entry.modifier)} to hit</span>{/if}
	{#if combat && entry.dice}<span class="fact">{entry.dice}</span>{/if}
{/snippet}

<style>
	h2 {
		margin: 0 0 var(--space-2);
		font-size: var(--text-lg);
	}
	ul {
		display: grid;
		margin: 0 0 var(--space-2);
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		align-items: start;
		gap: var(--space-2);
		border-bottom: 1px solid var(--line);
		padding-block: var(--space-1);
	}
	li.empty {
		border: 0;
		padding-block: var(--space-2);
	}
	li.open {
		margin-block: var(--space-1);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		padding: var(--space-3);
		background: var(--surface);
	}
	.summary {
		display: flex;
		flex: 1;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		min-width: 0;
		min-height: var(--control-height);
		border-radius: var(--radius-sm);
		padding: var(--space-2);
		text-align: start;
	}
	@media (hover: hover) {
		button.summary:hover {
			background: var(--control);
		}
	}
	.title {
		font-weight: var(--weight-medium);
	}
	.fact {
		font-size: var(--text-sm);
		font-variant-numeric: tabular-nums;
	}
	.note {
		flex: 1 1 10rem;
		overflow: hidden;
		color: var(--ink-muted);
		font-size: var(--text-sm);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.note.full {
		white-space: pre-wrap;
	}
	.form {
		display: grid;
		flex: 1;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		align-items: start;
		gap: var(--space-2) var(--space-3);
		min-width: 0;
	}
	.name {
		grid-column: span 2;
	}
	.detail {
		grid-column: 1 / -1;
	}
	.done {
		display: flex;
		grid-column: 1 / -1;
		justify-content: end;
	}
	.dice {
		display: grid;
		gap: var(--space-1);
	}
	.dice small {
		color: var(--ink-muted);
	}
	.dice small.bad {
		color: var(--danger);
	}
	@media (max-width: 720px) {
		.form {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.name,
		.dice {
			grid-column: 1 / -1;
		}
	}
</style>
