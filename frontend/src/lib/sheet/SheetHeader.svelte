<script lang="ts">
	import type { Snippet } from 'svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import SaveState from '#lib/ui/SaveState.svelte';
	import HpPopover from './HpPopover.svelte';
	import Inline from './Inline.svelte';
	import { initials } from './initials.ts';
	import { signed } from './modifiers.ts';
	import type { SheetStore } from './sheet.svelte.ts';

	let {
		store,
		readonly,
		campaignName,
		draft = false,
		actions
	}: {
		store: SheetStore;
		readonly: boolean;
		campaignName?: string;
		/** A draft is not saved yet. The page offers Create in place of the save state. */
		draft?: boolean;
		actions?: Snippet;
	} = $props();
	let d = $derived(store.data);
	const touch = () => store.touch();
	const parts = [
		{ key: 'classes', label: 'Class' },
		{ key: 'species', label: 'Species' },
		{ key: 'background', label: 'Background' }
	] as const;
</script>

<header class="head">
	<div class="who">
		<span class="crest" aria-hidden="true">{initials(d.name) || '?'}</span>
		<div class="names">
			<h1><Inline bind:value={store.data.name} label="Character name" {readonly} oninput={touch} /></h1>
			<p class="sub">
				<span class="part">
					<span class="full">Level</span><span class="short" aria-hidden="true">Lv</span>
					<Inline
						type="number"
						bind:value={store.data.level}
						label="Level"
						min={1}
						max={20}
						{readonly}
						fit
						oninput={touch}
					/>
				</span>
				{#each parts as field (field.key)}
					{#if !readonly || d[field.key]}
						<span class="part">
							<Inline
								bind:value={store.data[field.key]}
								label={field.label}
								placeholder={field.label}
								{readonly}
								fit
								oninput={touch}
							/>
						</span>
					{/if}
				{/each}
			</p>
		</div>
	</div>
	<dl class="stats">
		<div>
			<dt>AC</dt>
			<dd>
				<Inline
					type="number"
					bind:value={store.data.armor_class}
					label="Armor class"
					placeholder="–"
					min={0}
					{readonly}
					oninput={touch}
				/>
			</dd>
		</div>
		<div>
			<dt>HP</dt>
			<dd><HpPopover {store} {readonly} /></dd>
		</div>
		<div class="optional">
			<dt>Speed</dt>
			<dd>
				<Inline
					type="number"
					bind:value={store.data.speed}
					label="Speed in feet"
					placeholder="–"
					min={0}
					{readonly}
					oninput={touch}
				/>
			</dd>
		</div>
		<div>
			<dt>Init</dt>
			<dd>
				<Inline
					type="number"
					bind:value={store.data.initiative_bonus}
					label="Initiative bonus"
					placeholder="–"
					{readonly}
					oninput={touch}
				/>
			</dd>
		</div>
		<div class="optional">
			<dt>Prof</dt>
			<dd>{signed(store.modifiers.proficiency)}</dd>
		</div>
	</dl>
	<div class="status">
		<Badge>{campaignName ?? 'Not in a campaign'}</Badge>
		<div class="state">
			{#if !readonly}
				{#if !draft}
					<SaveState
						state={store.status === 'conflict' ? 'idle' : store.status}
						onretry={() => store.save()}
					/>
				{/if}
				{#if store.removed}
					<p class="undo" role="status">
						Removed {store.removed.entry.name}
						<Button variant="ghost" size="sm" onclick={() => store.undo()}>Undo</Button>
					</p>
				{/if}
			{/if}
			{@render actions?.()}
		</div>
	</div>
	{#if store.status === 'error' && store.error}
		<div class="banner"><Alert>{store.error}</Alert></div>
	{/if}
	{#if store.status === 'conflict'}
		<div class="banner">
			<Alert>
				<p>This sheet changed somewhere else. Load the latest version to keep editing.</p>
				<Button size="sm" onclick={() => store.loadLatest()}>Load latest</Button>
			</Alert>
		</div>
	{/if}
</header>

<style>
	.head {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		padding-block: var(--space-3) var(--space-2);
	}
	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}
	.crest {
		display: grid;
		flex: none;
		place-items: center;
		width: 3rem;
		aspect-ratio: 1;
		border-radius: var(--radius-round);
		background: var(--control);
		font-weight: var(--weight-medium);
	}
	.names {
		min-width: 0;
	}
	h1 {
		margin: 0;
		font-size: var(--text-xl);
	}
	.sub {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		margin: 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	/* The parts of "Level 5 Wizard · Elf · Sage" are separate fields. A dot joins each to the one before. */
	.part + .part::before {
		content: '·';
		margin-inline: var(--space-1);
	}
	.short {
		display: none;
	}
	.stats {
		display: flex;
		gap: var(--space-4);
		margin: 0;
	}
	.stats div {
		display: grid;
		justify-items: center;
		min-width: 3rem;
	}
	dt {
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	dd {
		margin: 0;
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
		font-variant-numeric: tabular-nums;
		text-align: center;
	}
	dd {
		--inline-width: 3.5rem;
	}
	dd :global(input) {
		text-align: center;
	}
	.status {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		grid-column: 1 / -1;
		min-height: var(--control-height-sm);
	}
	.state {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
		margin-inline-start: auto;
	}
	.undo {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		margin: 0;
		font-size: var(--text-sm);
	}
	.banner {
		grid-column: 1 / -1;
	}
	.banner p {
		margin: 0 0 var(--space-2);
	}
	@media (max-width: 720px) {
		.head {
			grid-template-columns: 1fr;
		}
		.crest,
		.stats .optional {
			display: none;
		}
		.full {
			display: none;
		}
		.short {
			display: inline;
		}
		.stats {
			justify-content: space-between;
			gap: var(--space-2);
		}
	}
</style>
