<script lang="ts">
	import { enhance } from '$app/forms';
	import { onMount } from 'svelte';
	import SessionDialog, { type SessionDialogMode } from '#lib/schedule/SessionDialog.svelte';
	import { nextSessionTitle, type GameSession } from '../../../../lib/schedule/rsvp';
	import SessionRow from '#lib/schedule/SessionRow.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();

	let selected = $state<{ mode: SessionDialogMode; session?: GameSession }>();
	let restoreForm = $state<HTMLFormElement>();
	let restoreId = '';
	let restoring = $state(false);
	const defaultTitle = $derived(nextSessionTitle(data.sessions));
	function restore(session: GameSession) {
		if (restoring) return;
		restoreId = session.id;
		restoreForm?.requestSubmit();
	}

	let local = $state(false);
	const now = $derived(data.loadedAt ?? 0);
	onMount(() => {
		local = true;
	});
	const month = new Intl.DateTimeFormat('en', { month: 'long', year: 'numeric' });
	const upcoming = $derived.by(() => {
		const groups: Record<string, GameSession[]> = {};
		for (const session of data.sessions) {
			if (Date.parse(session.starts_at) < now) continue;
			const name = local ? month.format(new Date(session.starts_at)) : '';
			(groups[name] ??= []).push(session);
		}
		return Object.entries(groups);
	});
	const past = $derived(data.sessions.filter((session) => Date.parse(session.starts_at) < now).reverse());
</script>

<svelte:head><title>Schedule · dnd-os</title></svelte:head>

<h1>{data.campaign?.name ?? 'Schedule'}</h1>
{#if data.campaignId}
	<CampaignNav campaignId={data.campaignId} current="schedule" isDM={data.isDM} />
{/if}
{#if data.error}
	<div class="alert"><Alert>{data.error}</Alert></div>
{:else}
	<div class="heading">
		<h2>Sessions</h2>
		{#if data.isDM}<Button onclick={() => (selected = { mode: 'create' })}>Schedule session</Button>{/if}
	</div>
	{#each upcoming as [name, sessions] (name)}
		<section class="month">
			{#if name}<h3>{name}</h3>{/if}
			<ul class="agenda">
				{#each sessions as session (session.id)}
					<SessionRow
						{session}
						memberCount={data.memberCount ?? 0}
						{local}
						isDM={data.isDM}
						campaignId={data.campaignId ?? ''}
						viewerId={data.accountId}
						onaction={(mode) => (selected = { mode, session })}
						onrestore={() => restore(session)}
					/>
				{/each}
			</ul>
		</section>
	{:else}
		<EmptyState><p>No upcoming sessions.</p></EmptyState>
	{/each}
	{#if past.length}
		<details class="past">
			<summary>Past sessions ({past.length})</summary>
			<ul class="agenda">
				{#each past as session (session.id)}
					<SessionRow
						{session}
						past
						memberCount={data.memberCount ?? 0}
						{local}
						isDM={data.isDM}
						campaignId={data.campaignId ?? ''}
						viewerId={data.accountId}
						onaction={(mode) => (selected = { mode, session })}
						onrestore={() => restore(session)}
					/>
				{/each}
			</ul>
		</details>
	{/if}
{/if}
{#if form?.error}<div class="alert"><Alert>{form.error}</Alert></div>{/if}

{#if data.isDM && data.campaignId}
	<form
		hidden
		bind:this={restoreForm}
		method="POST"
		action="?/update"
		use:enhance={({ formData }) => {
			formData.set('id', restoreId);
			restoring = true;
			return async ({ update }) => {
				await update();
				restoring = false;
			};
		}}
	>
		<input type="hidden" name="status" value="scheduled" />
	</form>
	{#if selected}
		<SessionDialog
			campaignId={data.campaignId}
			mode={selected.mode}
			session={selected.session}
			{defaultTitle}
			onclose={() => (selected = undefined)}
		/>
	{/if}
{/if}

<style>
	.heading {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	.heading h2 {
		margin: 0;
	}
	.month + .month,
	.past {
		margin-top: var(--space-4);
	}
	.month h3 {
		margin: 0;
		border-bottom: 1px solid var(--line);
		padding-bottom: var(--space-2);
		color: var(--ink-muted);
	}
	.agenda {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.alert {
		margin-bottom: var(--space-3);
	}
	.past summary {
		min-height: var(--tap);
		padding-block: var(--space-2);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		cursor: pointer;
	}
</style>
