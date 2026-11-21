<script lang="ts">
	import { enhance } from '$app/forms';
	import SessionCard from '#lib/schedule/SessionCard.svelte';
	import SessionDialog, { type SessionDialogMode } from '#lib/schedule/SessionDialog.svelte';
	import { nextSessionTitle } from '../../../lib/schedule/rsvp';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import CopyField from '#lib/ui/CopyField.svelte';
	import Field from '#lib/ui/Field.svelte';
	import MemberList, { type Member } from './MemberList.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();
	let pending = $state(false);
	let scheduleMode = $state<SessionDialogMode>();
	const newTitle = $derived(nextSessionTitle(data.sessions ?? []));
	let members = $derived(data.members as Member[]);
	const playerName = (id: string) => members.find((member) => member.account_id === id)?.display_name ?? '';
	let mine = $derived(
		data.sheets?.some((sheet: { owner_account_id: string }) => sheet.owner_account_id === data.viewerId)
	);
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
		<div class="next">
			<SessionCard
				campaignId={data.campaign.id}
				session={data.nextSession}
				memberCount={members.length}
				viewerId={data.viewerId}
				loadError={data.scheduleError}
				onedit={data.isDM ? () => (scheduleMode = 'edit') : undefined}
				oncreate={data.isDM ? () => (scheduleMode = 'create') : undefined}
			/>
		</div>
		<div class="column party-column">
			<section aria-labelledby="characters-heading">
				<div class="section-heading">
					<h2 id="characters-heading">Characters</h2>
					{#if data.isDM}
						<Button href="/characters?campaign={data.campaign.id}" variant="secondary" size="sm">
							New character
						</Button>
					{/if}
				</div>
				<ul class="party">
					{#each data.sheets as sheet (sheet.id)}
						<li>
							<a class="member" href="/characters/{sheet.id}">
								<strong>{sheet.data.name}</strong>
								<span class="muted">{playerName(sheet.owner_account_id)}</span>
								<span>Lv {sheet.data.level}{sheet.data.classes ? ` ${sheet.data.classes}` : ''}</span>
								<span class="muted">
									AC {sheet.data.armor_class ?? '–'} · HP {sheet.data.hit_points ?? 0}/{sheet.data
										.hit_point_maximum ?? 0}
								</span>
							</a>
						</li>
					{/each}
					{#if !mine}
						<li>
							<a class="member add" href="/characters?campaign={data.campaign.id}">
								<strong>Add your character</strong>
								<span class="muted">Create one for this campaign.</span>
							</a>
						</li>
					{/if}
				</ul>
			</section>
			<MemberList {members} ownerId={data.campaign.owner_account_id} isOwner={data.isOwner} />
		</div>
		<div class="column invites">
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
		</div>
	</div>
	{#if scheduleMode}
		<SessionDialog
			campaignId={data.campaign.id}
			mode={scheduleMode}
			session={scheduleMode === 'edit' ? data.nextSession : undefined}
			defaultTitle={newTitle}
			onclose={() => (scheduleMode = undefined)}
		/>
	{/if}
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
		grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr);
		grid-template-areas: 'party next' 'party invites';
		grid-template-rows: auto 1fr;
		gap: var(--space-5);
		align-items: start;
	}
	.next {
		grid-area: next;
		min-inline-size: 0;
	}
	.party-column {
		grid-area: party;
	}
	.invites {
		grid-area: invites;
	}
	.invites:empty {
		display: none;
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
	.error-page {
		max-width: 36rem;
		margin: 10vh 0;
	}
	@media (max-width: 720px) {
		.content-grid {
			grid-template-columns: minmax(0, 1fr);
			grid-template-areas: 'next' 'party' 'invites';
			grid-template-rows: auto;
		}
	}
	.party {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.member {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		height: 100%;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-3);
		background: var(--surface);
		color: var(--ink);
		font-size: var(--text-sm);
		text-decoration: none;
	}
	.member strong {
		overflow-wrap: anywhere;
		font-size: var(--text-base);
	}
	.member.add {
		border-style: dashed;
		align-content: center;
	}
	@media (hover: hover) {
		.member:hover {
			border-color: var(--line-strong);
		}
	}
	.member:focus-visible {
		outline: none;
		box-shadow: var(--focus);
	}
</style>
