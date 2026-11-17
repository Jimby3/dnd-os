<script lang="ts">
	import { enhance } from '$app/forms';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import CopyField from '#lib/ui/CopyField.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { capabilities } from '#lib/capabilities.ts';
	import type { PageProps } from './$types';
	type Member = { account_id: string; display_name: string; email: string; role: 'dm' | 'player' };
	let { data, form }: PageProps = $props();
	let pending = $state(false);
	let members = $derived(data.members as Member[]);
	let dms = $derived(members.filter((member) => member.role === 'dm'));
	let players = $derived(members.filter((member) => member.role === 'player'));
	const focusError = () =>
		requestAnimationFrame(() => document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus());
</script>

<svelte:head><title>{data.campaign?.name ?? 'Campaign'} · dnd-os</title></svelte:head>
{#if data.error}
	<div class="error-page">
		<h1>{data.status === 403 ? 'You are not a member of this campaign' : 'Campaign not found'}</h1>
		<p class="muted">{data.error}</p>
		<Button href="/">Back to my campaigns</Button>
	</div>
{:else}
	<div class="campaign-heading">
		<div>
			<h1>{data.campaign.name}</h1>
			<p class="muted">{data.members.length} {data.members.length === 1 ? 'member' : 'members'}</p>
		</div>
		<div class="actions">
			<Button href={`/campaigns/${data.campaign.id}/table`}>Open table</Button>
		</div>
	</div>
	<CampaignNav campaignId={data.campaign.id} current="overview" isDM={data.isDM} />
	<div class="content-grid">
		<div class="column">
			<section aria-labelledby="sheets-heading">
				<div class="section-heading">
					<h2 id="sheets-heading">Character sheets</h2>
					<Button href="/characters?campaign={data.campaign.id}" variant="secondary" size="sm"
						>New sheet</Button
					>
				</div>
				{#if data.sheets.length}<ul class="rows">
						{#each data.sheets as sheet (sheet.id)}<li>
								<a href="/characters/{sheet.id}">{sheet.data.name}</a>
							</li>{/each}
					</ul>
				{:else}<p class="muted empty">No sheets in this campaign yet.</p>{/if}
			</section>
			<section aria-labelledby="members-heading">
				<h2 id="members-heading">Members</h2>
				{#each [{ label: 'Dungeon Masters', people: dms }, { label: 'Players', people: players }] as group (group.label)}
					{#if group.people.length}<h3 class="group-title">{group.label}</h3>
						<ul class="rows">
							{#each group.people as member (member.email)}<li>
									<strong>{member.display_name}</strong><span class="muted">{member.email}</span>
								</li>{/each}
						</ul>{/if}
				{/each}
			</section>
		</div>
		<div class="column">
			{#if data.isOwner}<Card
					><h2>Invite someone</h2>
					<p class="muted">Each link works once. Pick the role it grants.</p>
					{#if form?.error}<div class="form-alert"><Alert>{form.error}</Alert></div>{/if}
					<form
						method="POST"
						action="?/invite"
						use:enhance={() => {
							pending = true;
							return async ({ update }) => {
								pending = false;
								await update();
								focusError();
							};
						}}
					>
						<Field label="Invite role" forId="invite-role"
							><select id="invite-role" name="role"
								><option value="player">Player</option><option value="dm">Dungeon Master</option></select
							></Field
						>
						<Button type="submit" disabled={pending}>{pending ? 'Creating…' : 'Create invite'}</Button>
					</form>
					{#if form?.inviteURL}<div class="invite-result">
							<p>Invite link</p>
							<CopyField value={form.inviteURL} />
						</div>{/if}
				</Card>{/if}
			{#if data.isDM}<Card
					><!-- bare UI for task 325; #362 replaces it -->
					<h2>Player permissions</h2>
					{#if form?.permissionError}<div class="form-alert"><Alert>{form.permissionError}</Alert></div>{/if}
					{#if form?.permissionsSaved}<div class="form-alert">
							<Alert tone="success">Permissions saved.</Alert>
						</div>{/if}
					<form method="POST" action="?/permissions">
						<fieldset>
							<legend>Campaign defaults</legend>
							{#each capabilities as [capability, label] (capability)}<label class="permission-row"
									><span>{label}</span><input
										type="checkbox"
										name="default:{capability}"
										checked={data.permissions?.defaults?.[capability] ?? true}
									/></label
								>{/each}
						</fieldset>
						{#each players as player (player.account_id)}<fieldset>
								<legend>{player.display_name}</legend>
								{#each capabilities as [capability, label] (capability)}<label class="permission-row"
										><span>{label}</span><select name="player:{player.account_id}:{capability}"
											><option value="default">Campaign default</option><option
												value="allow"
												selected={data.permissions?.overrides?.[player.account_id]?.[capability] === true}
												>Allow</option
											><option
												value="deny"
												selected={data.permissions?.overrides?.[player.account_id]?.[capability] === false}
												>Deny</option
											></select
										></label
									>{/each}
							</fieldset>{/each}
						<Button type="submit">Save permissions</Button>
					</form>
				</Card>{/if}
		</div>
	</div>
{/if}

<style>
	.campaign-heading {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-5);
	}
	.campaign-heading h1 {
		margin-bottom: var(--space-1);
	}
	.campaign-heading p {
		margin: 0;
	}
	.actions {
		display: flex;
		gap: var(--space-2);
	}
	.content-grid {
		display: grid;
		grid-template-columns: minmax(0, 1.4fr) minmax(17rem, 1fr);
		gap: var(--space-5);
		align-items: start;
	}
	.column {
		display: grid;
		gap: var(--space-5);
	}
	.column h2 {
		margin-bottom: var(--space-2);
		font-size: var(--text-lg);
	}
	.section-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-2);
	}
	.section-heading h2 {
		margin: 0;
	}
	.group-title {
		margin: var(--space-3) 0 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.rows {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.rows li {
		display: grid;
		min-width: 0;
		border-bottom: 1px solid var(--line);
		padding: var(--space-3) 0;
	}
	.rows .muted {
		overflow-wrap: anywhere;
		font-size: var(--text-sm);
	}
	.empty {
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
		font-size: var(--text-sm);
	}
	.invite-result {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-4);
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
	}
	.invite-result p {
		margin: 0;
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.form-alert {
		margin-bottom: var(--space-3);
	}
	.permission-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-1) var(--space-3);
		min-height: var(--control-height);
		font-weight: normal;
	}
	.permission-row span {
		flex: 1 1 9rem;
	}
	.permission-row select {
		flex: 0 1 12rem;
	}
	fieldset {
		display: grid;
	}
	.error-page {
		max-width: 36rem;
		margin: 10vh 0;
	}
	@media (max-width: 720px) {
		.content-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
