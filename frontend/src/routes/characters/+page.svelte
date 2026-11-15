<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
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
{#if data.error}<Alert>{data.error}</Alert>{/if}
{#if data.sheets.length}
	<ul class="sheets">
		{#each data.sheets as sheet (sheet.id)}<li>
				<a href="/characters/{sheet.id}">{sheet.data.name}</a>
				{#if sheet.archived_at}<span class="muted">Archived</span>{/if}
			</li>{/each}
	</ul>
{:else if !data.error}
	<p class="muted">
		You have no character sheets yet. Import a D&amp;D Beyond PDF or fill in a new sheet below.
	</p>
{/if}

<div class="sections">
	<section aria-labelledby="import-heading">
		<Card>
			<h2 id="import-heading">Import a D&amp;D Beyond PDF</h2>
			<p class="muted">The import fills in the new sheet below. Check it, then create the sheet.</p>
			<form method="POST" action="?/preview" enctype="multipart/form-data">
				<label for="pdf">Character PDF, 10 MB maximum</label>
				<input id="pdf" name="file" type="file" accept="application/pdf,.pdf" required />
				<Button type="submit" variant="secondary">Preview PDF</Button>
			</form>
		</Card>
	</section>

	<section aria-labelledby="new-heading">
		<h2 id="new-heading">New sheet</h2>
		{#if form?.error}<div class="form-alert"><Alert>{form.error}</Alert></div>{/if}
		{#if form?.preview}
			<div class="form-alert">
				<Alert tone="success">
					Mapped {form.preview.mapped} PDF fields. Review and correct the sheet before creating it.
					{#if form.preview.warnings.length}<ul>
							{#each form.preview.warnings as warning, i (i)}<li>{warning}</li>{/each}
						</ul>{/if}
				</Alert>
			</div>
		{/if}
		<form method="POST" action="?/create">
			<div class="meta">
				<label
					>Rules version<select id="rules" name="rules_version"
						><option value="2024">2024</option><option value="2014">2014</option></select
					></label
				>
				<label
					>Campaign<select id="campaign" name="campaign_id"
						><option value="">Unassigned</option>{#each data.campaigns as item (item.campaign.id)}<option
								value={item.campaign.id}
								selected={item.campaign.id === data.campaignID}>{item.campaign.name}</option
							>{/each}</select
					></label
				>
				{#if data.members.length}
					<label
						>Sheet owner<select id="owner" name="owner_account_id"
							><option value="">My account</option
							>{#each data.members.filter((member: { role: string }) => member.role === 'player') as member (member.account_id)}<option
									value={member.account_id}>{member.display_name}</option
								>{/each}</select
						></label
					>
				{/if}
			</div>
			<SheetFields sheet={form?.preview?.data ?? form?.draft ?? blank} />
			<Button type="submit">Create sheet</Button>
		</form>
	</section>
</div>

<style>
	.sheets {
		max-width: 40rem;
		margin: 0 0 var(--space-5);
		padding: 0;
		list-style: none;
	}
	.sheets li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		border-bottom: 1px solid var(--line);
		padding: var(--space-3) 0;
	}
	.sections {
		display: grid;
		gap: var(--space-5);
		margin-top: var(--space-5);
	}
	h2 {
		font-size: var(--text-lg);
	}
	.form-alert {
		margin-bottom: var(--space-3);
	}
	.form-alert ul {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-4);
	}
	.meta {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 14rem), 1fr));
		gap: var(--space-3);
	}
</style>
