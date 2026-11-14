<script lang="ts">
	import { enhance } from '$app/forms';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import CopyField from '#lib/ui/CopyField.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { PageProps } from './$types';
	type Member = { account_id: string; display_name: string; email: string; role: 'dm' | 'player' };
	let { data, form }: PageProps = $props();
	let pending = $state(false);
	let members = $derived(data.members as Member[]);
	let dms = $derived(members.filter((member) => member.role === 'dm'));
	let players = $derived(members.filter((member) => member.role === 'player'));
	const capabilities = [
		['token.move', 'Move tokens'],
		['dice.roll', 'Roll dice'],
		['combat', 'Use combat tracker'],
		['map.measure', 'Measure distances'],
		['map.pointer', 'Point at the map'],
		['quest.status', 'Change quest status'],
		['chat', 'Send chat messages'],
		['chat.private', 'Send private messages']
	] as const;
	const focusError = () =>
		requestAnimationFrame(() => document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus());
</script>

<svelte:head><title>{data.campaign?.name ?? 'Campaign'} · dnd-os</title></svelte:head>
{#if data.error}
	<div class="error-page">
		<p class="eyebrow">{data.status === 403 ? 'Access denied' : 'Campaign unavailable'}</p>
		<h1>{data.status === 403 ? 'You are not a member of this campaign' : 'Campaign not found'}</h1>
		<p class="muted">{data.error}</p>
		<Button href="/">Back to my campaigns</Button>
	</div>
{:else}
	<div class="campaign-heading">
		<div>
			<p class="eyebrow">Campaign</p>
			<h1>{data.campaign.name}</h1>
			<p class="muted">{data.members.length} {data.members.length === 1 ? 'member' : 'members'}</p>
		</div>
		<div>
			<Button href={`/campaigns/${data.campaign.id}/table`}>Open table</Button>
			<Button href={`/campaigns/${data.campaign.id}/quests`} variant="secondary">Quest board</Button>
		</div>
	</div>
	<section>
		<h2>Character sheets</h2>
		<p><a href="/characters?campaign={data.campaign.id}">Create or import a sheet</a></p>
		<ul>
			{#each data.sheets as sheet (sheet.id)}<li>
					<a href="/characters/{sheet.id}">{sheet.data.name}</a>
				</li>{/each}
		</ul>
	</section>
	<div class="content-grid">
		<section aria-labelledby="members-heading">
			<div class="section-heading">
				<h2 id="members-heading">Members</h2>
				<span class="count">{data.members.length}</span>
			</div>
			{#each [{ label: 'Dungeon Masters', people: dms }, { label: 'Players', people: players }] as group (group.label)}
				{#if group.people.length}<h3 class="group-title">{group.label}</h3>
					<ul class="member-list">
						{#each group.people as member (member.email)}<li>
								<div><strong>{member.display_name}</strong><span class="muted">{member.email}</span></div>
								<Badge>{member.role === 'dm' ? 'DM' : 'Player'}</Badge>
							</li>{/each}
					</ul>{/if}
			{/each}
		</section>
		{#if data.isOwner}<Card
				><p class="eyebrow">Grow your party</p>
				<h2>Invite someone</h2>
				<p class="muted">Choose a role and create a single-use invite link.</p>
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
					<Button type="submit" disabled={pending}>{pending ? 'Working…' : 'Create invite'}</Button>
				</form>
				{#if form?.inviteURL}<div class="invite-result">
						<p><strong>Invite link ready</strong></p>
						<CopyField value={form.inviteURL} />
					</div>{/if}
			</Card>{/if}
		{#if data.isDM}<Card
				><!-- bare UI for task 325; #362 replaces it -->
				<p class="eyebrow">Player permissions</p>
				<h2>Choose player tools</h2>
				{#if form?.permissionError}<div class="form-alert"><Alert>{form.permissionError}</Alert></div>{/if}
				{#if form?.permissionsSaved}<p role="status">Permissions saved.</p>{/if}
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
{/if}

<style>
	.eyebrow {
		margin-bottom: 0.25rem;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.campaign-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-5);
	}
	.campaign-heading h1 {
		margin-bottom: 0.3rem;
	}
	.campaign-heading > div:last-child {
		display: flex;
		gap: var(--space-2);
	}
	.campaign-heading p {
		margin-bottom: 0;
	}
	.content-grid {
		display: grid;
		grid-template-columns: minmax(0, 1.4fr) minmax(17rem, 0.9fr);
		gap: var(--space-5);
		align-items: start;
	}
	.section-heading {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.count {
		border-radius: 999px;
		padding: 0.1rem 0.55rem;
		background: var(--paper-deep);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.group-title {
		margin: var(--space-4) 0 var(--space-2);
		color: var(--ink-muted);
		font-family: inherit;
		font-size: var(--text-sm);
		font-weight: 600;
	}
	.member-list {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.member-list li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		border-bottom: 1px solid var(--line);
		padding: 0.85rem 0;
	}
	.member-list li > div {
		display: grid;
		min-width: 0;
	}
	.member-list li span.muted {
		overflow-wrap: anywhere;
		font-size: var(--text-sm);
	}
	.invite-result {
		margin-top: var(--space-4);
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
	}
	.invite-result p {
		margin-bottom: var(--space-2);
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
		padding: 0.45rem 0;
	}
	.permission-row span {
		flex: 1 1 9rem;
	}
	.permission-row select {
		flex: 0 1 12rem;
	}
	fieldset {
		margin: var(--space-3) 0;
		border: 1px solid var(--line);
		border-radius: 8px;
	}
	.error-page {
		max-width: 36rem;
		margin: 10vh auto;
	}
	.error-page :global(.button) {
		display: inline-block;
		margin-top: var(--space-2);
	}
	@media (max-width: 720px) {
		.content-grid {
			grid-template-columns: 1fr;
			gap: var(--space-4);
		}
	}
	@media (max-width: 500px) {
		.campaign-heading {
			align-items: start;
			flex-direction: column;
		}
	}
</style>
