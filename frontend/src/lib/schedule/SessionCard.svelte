<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import { onMount, tick } from 'svelte';
	import { sessionDateTime, timeUntil } from '../time';
	import { initials } from '../sheet/initials';
	import { rsvpOptions, rsvpSummary, sessionLength, type GameSession } from './rsvp';

	let {
		campaignId,
		session,
		memberCount = 0,
		viewerId,
		compact = false,
		onedit,
		oncreate,
		loadError
	}: {
		campaignId: string;
		session?: GameSession;
		memberCount?: number;
		viewerId?: string;
		compact?: boolean;
		onedit?: () => void;
		oncreate?: () => void;
		loadError?: string;
	} = $props();

	const id = $props.id();
	let local = $state(false);
	onMount(() => {
		local = true;
	});
	const answer = $derived(session?.rsvps.find((entry) => entry.account_id === viewerId)?.response ?? '');
	let form = $state<HTMLFormElement>();
	let choice = '';
	let pending = $state<string>();
	let error = $state('');
	const length = $derived(session ? sessionLength(session) : '');

	function respond(value: string) {
		if (pending !== undefined) return;
		choice = value;
		form?.requestSubmit();
	}
</script>

{#snippet controls(item: GameSession)}
	{#if viewerId && (item.status === 'scheduled' || answer)}
		<form
			method="POST"
			action="/campaigns/{campaignId}/schedule?/rsvp"
			bind:this={form}
			aria-busy={pending !== undefined}
			use:enhance={({ formData }) => {
				formData.set('response', choice);
				pending = choice;
				error = '';
				return async ({ result }) => {
					if (result.type === 'success') await invalidateAll();
					else
						error =
							result.type === 'failure'
								? String(result.data?.error ?? 'Could not save your RSVP.')
								: 'Could not save your RSVP.';
					pending = undefined;
					if (result.type === 'success' && !choice) {
						await tick();
						form?.querySelector<HTMLInputElement>('input[type="radio"]')?.focus();
					}
				};
			}}
		>
			<input type="hidden" name="id" value={item.id} />
			<fieldset disabled={pending !== undefined}>
				{#if item.status === 'scheduled'}
					<Segmented
						name="{id}-rsvp"
						legend="Your RSVP"
						options={rsvpOptions}
						value={pending ?? answer}
						onchange={respond}
					/>
				{/if}
				{#if answer}
					<Button variant="ghost" onclick={() => respond('')}>Clear RSVP</Button>
				{/if}
			</fieldset>
			{#if error}<Alert>{error}</Alert>{/if}
		</form>
	{/if}
{/snippet}

{#if compact}
	{#if session}{@render controls(session)}{/if}
{:else}
	<Card>
		<section aria-labelledby="{id}-heading">
			<div class="heading">
				<h2 id="{id}-heading">Next session</h2>
				{#if session && onedit}<Button variant="ghost" onclick={onedit}>Edit</Button>{/if}
			</div>
			{#if loadError}
				<Alert>{loadError}</Alert>
			{:else if session}
				{#if local}
					<div class="when">
						<time datetime={session.starts_at}>{sessionDateTime(session.starts_at)}</time>
						<p class="muted">{timeUntil(session.starts_at)}</p>
					</div>
				{/if}
				<div class="description">
					<p class="title">{session.title}</p>
					{#if length}<p class="muted">{length}</p>{/if}
				</div>
				{@render controls(session)}
				<p class="muted summary" role="status">{rsvpSummary(session.rsvps, memberCount)}</p>
				{#if session.rsvps.length}
					<ul class="answers" aria-label="RSVPs">
						{#each session.rsvps as reply (reply.account_id)}
							<li>
								<span class="avatar" aria-hidden="true">{initials(reply.display_name)}</span>
								<span>{reply.display_name}</span>
								<span class="sr-only"
									>, {rsvpOptions.find((option) => option.value === reply.response)?.label}</span
								>
							</li>
						{/each}
					</ul>
				{/if}
			{:else}
				<EmptyState>
					{#if oncreate}
						<div class="empty">
							<p>No session scheduled. Pick a date so your players can plan.</p>
							<Button onclick={oncreate}>Schedule session</Button>
						</div>
					{:else}
						<p>No session scheduled yet.</p>
					{/if}
				</EmptyState>
			{/if}
		</section>
	</Card>
{/if}

<style>
	section {
		display: grid;
		gap: var(--space-3);
	}
	.heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}
	h2,
	p {
		margin: 0;
	}
	h2 {
		font-size: var(--text-lg);
	}
	time {
		font-size: var(--text-xl);
		font-weight: var(--weight-medium);
	}
	.when,
	.description {
		display: grid;
		gap: var(--space-1);
	}
	.title {
		overflow-wrap: anywhere;
		font-weight: var(--weight-medium);
	}
	.muted {
		font-size: var(--text-sm);
	}
	.answers {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.answers li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		font-size: var(--text-sm);
		overflow-wrap: anywhere;
	}
	.avatar {
		display: grid;
		flex: none;
		place-items: center;
		inline-size: var(--control-height-sm);
		aspect-ratio: 1;
		border-radius: var(--radius-round);
		background: var(--control);
		color: var(--ink);
		font-size: var(--text-xs);
	}
	form,
	fieldset {
		display: grid;
		gap: var(--space-1);
	}
	fieldset {
		min-inline-size: 0;
		margin: 0;
		border: 0;
		padding: 0;
	}
	fieldset :global(.button) {
		justify-self: start;
	}
	.empty {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
	}
	@media (max-width: 720px) {
		fieldset {
			--control-height: calc(var(--tap) + var(--space-2));
		}
	}
</style>
