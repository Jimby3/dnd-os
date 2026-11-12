<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	import SheetFields from '#lib/SheetFields.svelte';
	let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{data.sheet?.data.name ?? 'Character'} · dnd-os</title></svelte:head>
<p><a href="/characters">All characters</a></p>
{#if data.error}<p role="alert">{data.error}</p>
{:else}
	<h1>{data.sheet.data.name}</h1>
	{#if form?.error}<p role="alert">{form.error}</p>{/if}
	{#if form?.message}<p role="status">{form.message}</p>{/if}
	<p>
		Level {data.sheet.data.level}. Proficiency bonus +{data.sheet.modifiers.proficiency}. Revision {data.sheet
			.revision}.
	</p>
	<h2>Edit sheet</h2>
	<form method="POST" action="?/update">
		<input type="hidden" name="revision" value={data.sheet.revision} />
		<label for="rules">Rules version</label>
		<select id="rules" name="rules_version"
			><option value="2024" selected={data.sheet.rules_version === 2024}>2024</option><option
				value="2014"
				selected={data.sheet.rules_version === 2014}>2014</option
			></select
		>
		<SheetFields sheet={form?.draft ?? data.sheet.data} />
		<Button type="submit">Save sheet</Button>
	</form>
	{#if !data.sheet.archived_at}
		<h2>Campaign</h2>
		<form method="POST" action="?/assign">
			<input type="hidden" name="revision" value={data.sheet.revision} />
			<label for="campaign">Assign to campaign</label>
			<select id="campaign" name="campaign_id"
				><option value="">Unassigned</option>{#each data.campaigns as item (item.campaign.id)}<option
						value={item.campaign.id}
						selected={item.campaign.id === data.sheet.campaign_id}>{item.campaign.name}</option
					>{/each}</select
			>
			<Button type="submit">Save assignment</Button>
		</form>
		<form method="POST" action="?/archive">
			<input type="hidden" name="revision" value={data.sheet.revision} /><Button type="submit"
				>Archive sheet</Button
			>
		</form>
	{:else}
		<form method="POST" action="?/restore">
			<input type="hidden" name="revision" value={data.sheet.revision} /><Button type="submit"
				>Restore sheet</Button
			>
		</form>
	{/if}
{/if}
