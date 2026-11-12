<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	import SheetFields from '#lib/SheetFields.svelte';
	let { data, form }: PageProps = $props();
	const blank = {
		version: 1,
		name: '',
		level: 1,
		abilities: { strength: 10, dexterity: 10, constitution: 10, intelligence: 10, wisdom: 10, charisma: 10 }
	};
</script>

<svelte:head><title>Characters · dnd-os</title></svelte:head>
<h1>Character sheets</h1>
{#if data.error}<p role="alert">{data.error}</p>{/if}
<ul>
	{#each data.sheets as sheet (sheet.id)}<li>
			<a href="/characters/{sheet.id}">{sheet.data.name}</a>
			{sheet.archived_at ? '(archived)' : ''}
		</li>{/each}
</ul>
<h2>Create or confirm an imported sheet</h2>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if form?.preview}
	<p role="status">
		Mapped {form.preview.mapped} PDF fields. Review and correct the sheet before creating it.
	</p>
	<ul>
		{#each form.preview.warnings as warning, i (i)}<li>{warning}</li>{/each}
	</ul>
{/if}
<form method="POST" action="?/create">
	<label for="rules">Rules version</label>
	<select id="rules" name="rules_version"
		><option value="2024">2024</option><option value="2014">2014</option></select
	>
	<label for="campaign">Campaign</label>
	<select id="campaign" name="campaign_id"
		><option value="">Unassigned</option>{#each data.campaigns as item (item.campaign.id)}<option
				value={item.campaign.id}
				selected={item.campaign.id === data.campaignID}>{item.campaign.name}</option
			>{/each}</select
	>
	{#if data.members.length}
		<label for="owner">Sheet owner</label><select id="owner" name="owner_account_id"
			><option value="">My account</option
			>{#each data.members.filter((member: { role: string }) => member.role === 'player') as member (member.account_id)}<option
					value={member.account_id}>{member.display_name}</option
				>{/each}</select
		>
	{/if}
	<SheetFields sheet={form?.preview?.data ?? form?.draft ?? blank} />
	<Button type="submit">Create sheet</Button>
</form>
<h2>Import a D&amp;D Beyond PDF</h2>
<form method="POST" action="?/preview" enctype="multipart/form-data">
	<label for="pdf">Character PDF, 10 MB maximum</label>
	<input id="pdf" name="file" type="file" accept="application/pdf,.pdf" required />
	<Button type="submit">Preview PDF</Button>
</form>
