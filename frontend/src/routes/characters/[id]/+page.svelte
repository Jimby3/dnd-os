<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	import SheetFields from '#lib/SheetFields.svelte';
	import SheetRolls from '#lib/SheetRolls.svelte';
	let { data, form }: PageProps = $props();
	// Rolls use the saved sheet, so unsaved edits and a failed save block them.
	let dirty = $state(false);
	let rolling = $state(false);
	function markEntryEdit(event: MouseEvent) {
		// The entry buttons add or remove rows without an input event.
		if (event.target instanceof Element && event.target.closest('button[type="button"]')) dirty = true;
	}
</script>

<svelte:head><title>{data.sheet?.data.name ?? 'Character'} · dnd-os</title></svelte:head>
{#if data.error}<Alert>{data.error}</Alert>
{:else}
	<div class="heading">
		<div>
			<h1>{data.sheet.data.name}</h1>
			<p class="muted">
				Level {data.sheet.data.level}. Proficiency bonus +{data.sheet.modifiers
					.proficiency}.{#if data.sheet.archived_at}
					Archived.{/if}
			</p>
		</div>
		{#if !data.sheet.archived_at}
			<form method="POST" action="?/archive">
				<input type="hidden" name="revision" value={data.sheet.revision} /><Button
					type="submit"
					variant="secondary">Archive sheet</Button
				>
			</form>
		{:else}
			<form method="POST" action="?/restore">
				<input type="hidden" name="revision" value={data.sheet.revision} /><Button type="submit"
					>Restore sheet</Button
				>
			</form>
		{/if}
	</div>
	{#if form?.error}<div class="form-alert"><Alert>{form.error}</Alert></div>{/if}
	{#if form?.message}<div class="form-alert"><Alert tone="success">{form.message}</Alert></div>{/if}
	{#if !data.sheet.archived_at}
		<form class="assign" method="POST" action="?/assign">
			<input type="hidden" name="revision" value={data.sheet.revision} />
			<label
				>Assign to campaign<select id="campaign" name="campaign_id"
					><option value="">Unassigned</option>{#each data.campaigns as item (item.campaign.id)}<option
							value={item.campaign.id}
							selected={item.campaign.id === data.sheet.campaign_id}>{item.campaign.name}</option
						>{/each}</select
				></label
			>
			<Button type="submit" variant="secondary">Save assignment</Button>
		</form>
	{/if}
	{#if data.rolls && !data.sheet.archived_at}{#key data.sheet.id}<SheetRolls
				catalog={data.rolls}
				dirty={dirty || !!form?.draft}
				bind:busy={rolling}
			/>{/key}{/if}
	<form
		method="POST"
		action="?/update"
		inert={rolling}
		onclickcapture={markEntryEdit}
		oninput={() => (dirty = true)}
		onchange={() => (dirty = true)}
	>
		<input type="hidden" name="revision" value={data.sheet.revision} />
		<label class="rules"
			>Rules version<select id="rules" name="rules_version"
				><option value="2024" selected={data.sheet.rules_version === 2024}>2024</option><option
					value="2014"
					selected={data.sheet.rules_version === 2014}>2014</option
				></select
			></label
		>
		<SheetFields sheet={form?.draft ?? data.sheet.data} />
		<Button type="submit">Save sheet</Button>
	</form>
{/if}

<style>
	.heading {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	.heading h1 {
		margin-bottom: var(--space-1);
	}
	.heading p {
		margin: 0;
	}
	.form-alert {
		margin-bottom: var(--space-3);
	}
	.assign {
		grid-template-columns: minmax(0, 20rem) auto;
		align-items: end;
		margin-bottom: var(--space-5);
	}
	.rules {
		max-width: 14rem;
	}
	@media (max-width: 500px) {
		.assign {
			grid-template-columns: 1fr;
		}
	}
</style>
