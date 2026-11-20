<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();

	// datetime-local gives local time without a zone. The API needs RFC 3339.
	const toUTC: SubmitFunction = ({ formData }) => {
		for (const key of ['starts_at', 'ends_at']) {
			const value = formData.get(key);
			if (typeof value !== 'string' || !value) continue;
			const date = new Date(value);
			if (!Number.isNaN(date.getTime())) formData.set(key, date.toISOString());
		}
	};
</script>

<svelte:head><title>Schedule · dnd-os</title></svelte:head>

{#if data.campaignId}<CampaignNav campaignId={data.campaignId} current="schedule" isDM={data.isDM} />{/if}
<div class="heading">
	<h1>Schedule</h1>
	{#if data.campaignId}<Button href="/campaigns/{data.campaignId}" variant="secondary"
			>Back to campaign</Button
		>{/if}
</div>
{#if data.error}<div class="alert"><Alert>{data.error}</Alert></div>{/if}
{#if form?.error}<div class="alert"><Alert>{form.error}</Alert></div>{/if}
{#if data.isDM}
	<div class="dm-tools">
		<Card>
			<h2>Add a session</h2>
			<form method="POST" action="?/create" use:enhance={toUTC}>
				<Field label="Title" forId="new-session-title"
					><input id="new-session-title" name="title" required /></Field
				>
				<Field label="Starts" forId="new-session-starts"
					><input id="new-session-starts" name="starts_at" type="datetime-local" required /></Field
				>
				<Field label="Ends" forId="new-session-ends"
					><input id="new-session-ends" name="ends_at" type="datetime-local" /></Field
				>
				<Field label="Notes" forId="new-session-notes"
					><textarea id="new-session-notes" name="notes"></textarea></Field
				>
				<Button type="submit">Create session</Button>
			</form>
		</Card>
	</div>
{/if}
{#if !data.sessions.length && !data.error}
	<p class="muted empty">
		{data.isDM ? 'Sessions you add appear here.' : 'The DM has not scheduled a session yet.'}
	</p>
{/if}
<div class="sessions">
	{#each data.sessions as session (session.id)}
		<Card>
			<div class="session-title">
				<h2>{session.title}</h2>
				<Badge>{session.status}</Badge>
			</div>
			<p>Starts {session.starts_at}</p>
			<p>Ends {session.ends_at ?? 'not set'}</p>
			{#if session.notes}<p>{session.notes}</p>{/if}
			<h3>RSVPs</h3>
			{#if session.rsvps.length}
				<ul class="rows">
					{#each session.rsvps as rsvp (rsvp.account_id)}
						<li>{rsvp.display_name}: {rsvp.response}</li>
					{/each}
				</ul>
			{:else}
				<p class="muted small">No answers yet.</p>
			{/if}
			<form class="inline" method="POST" action="?/rsvp">
				<input type="hidden" name="id" value={session.id} />
				<Field label="Your answer" forId="rsvp-{session.id}"
					><select
						id="rsvp-{session.id}"
						name="response"
						value={session.rsvps.find((r: { account_id: string }) => r.account_id === data.accountId)
							?.response ?? ''}
						><option value="">No answer</option><option value="yes">yes</option><option value="no">no</option
						><option value="maybe">maybe</option></select
					></Field
				>
				<Button type="submit" variant="secondary">Save RSVP</Button>
			</form>
			{#if data.isDM}
				<details class="edit">
					<summary>Edit session</summary>
					<form method="POST" action="?/update" use:enhance={toUTC}>
						<input type="hidden" name="id" value={session.id} />
						<Field label="Title" forId="title-{session.id}"
							><input id="title-{session.id}" name="title" value={session.title} required /></Field
						>
						<Field label="New start (blank keeps current)" forId="starts-{session.id}"
							><input id="starts-{session.id}" name="starts_at" type="datetime-local" /></Field
						>
						<Field label="New end (blank keeps current)" forId="ends-{session.id}"
							><input id="ends-{session.id}" name="ends_at" type="datetime-local" /></Field
						>
						<label class="check"><input type="checkbox" name="clear_ends_at" /> Clear end time</label>
						<Field label="Notes" forId="notes-{session.id}"
							><textarea id="notes-{session.id}" name="notes">{session.notes}</textarea></Field
						>
						<Field label="Status" forId="status-{session.id}"
							><select id="status-{session.id}" name="status" value={session.status}
								><option value="scheduled">scheduled</option><option value="cancelled">cancelled</option
								></select
							></Field
						>
						<Button type="submit" variant="secondary">Save session</Button>
					</form>
					<form method="POST" action="?/delete">
						<input type="hidden" name="id" value={session.id} />
						<Button type="submit" variant="danger">Delete session</Button>
					</form>
				</details>
			{/if}
		</Card>
	{/each}
</div>

<style>
	.heading {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	.heading h1 {
		margin: 0;
	}
	.alert {
		margin-bottom: var(--space-3);
	}
	.dm-tools,
	.sessions {
		display: grid;
		gap: var(--space-4);
		margin-bottom: var(--space-4);
		max-inline-size: 44rem;
	}
	h2 {
		margin: 0;
		font-size: var(--text-lg);
	}
	.dm-tools h2 {
		margin-bottom: var(--space-3);
	}
	h3 {
		margin: var(--space-4) 0 var(--space-2);
		font-size: var(--text-base);
	}
	.session-title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-2);
	}
	.session-title h2 {
		margin-inline-end: var(--space-1);
	}
	.small {
		font-size: var(--text-sm);
	}
	.empty {
		margin-top: var(--space-4);
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
	}
	form > :global(.button) {
		justify-self: start;
	}
	form + form,
	form + details,
	.rows + form,
	.small + form {
		margin-top: var(--space-3);
	}
	.inline {
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: end;
	}
	.rows {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.rows li {
		border-bottom: 1px solid var(--line);
		padding: var(--space-2) 0;
	}
	.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--control-height);
		font-weight: normal;
		font-size: var(--text-base);
	}
	.check input {
		flex: none;
	}
	details {
		margin-top: var(--space-1);
	}
	summary {
		display: list-item;
		list-style-position: inside;
		padding-block: var(--space-2);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		cursor: pointer;
	}
	.edit > :global(form) {
		margin-top: var(--space-2);
	}
	@media (max-width: 600px) {
		.inline {
			grid-template-columns: 1fr;
			align-items: stretch;
		}
	}
</style>
