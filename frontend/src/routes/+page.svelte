<script lang="ts">
	import { enhance } from '$app/forms';
	import { Plus } from '@lucide/svelte';
	import { onMount, tick } from 'svelte';
	import { sessionDateTime } from '../lib/time';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();
	let creating = $state(false);
	let pending = $state(false);
	let local = $state(false);
	onMount(() => {
		local = true;
	});
	let nameInput = $state<HTMLInputElement>();
	const empty = $derived(!data.error && data.campaigns.length === 0);
	const showForm = $derived(empty || creating || !!form?.nameError || !!form?.error);
	async function open() {
		creating = true;
		await tick();
		nameInput?.focus();
	}
	const focusError = () =>
		requestAnimationFrame(() =>
			document.querySelector<HTMLElement>('[aria-invalid="true"], .summary')?.focus()
		);
</script>

<svelte:head><title>My campaigns · dnd-os</title></svelte:head>
{#snippet createForm()}
	<form
		method="POST"
		action="?/create"
		use:enhance={() => {
			pending = true;
			return async ({ update }) => {
				pending = false;
				await update({ reset: false });
				focusError();
			};
		}}
	>
		<h2>New campaign</h2>
		{#if form?.error}<div class="summary" tabindex="-1"><Alert>{form.error}</Alert></div>{/if}
		<Field label="Campaign name" forId="campaign-name" error={form?.nameError}>
			<input
				id="campaign-name"
				name="name"
				bind:this={nameInput}
				autocomplete="off"
				maxlength="80"
				required
				value={form?.name ?? ''}
				aria-invalid={form?.nameError ? 'true' : undefined}
				aria-describedby={form?.nameError ? 'campaign-name-error' : undefined}
			/>
		</Field>
		<Button type="submit" disabled={pending}>{pending ? 'Creating…' : 'Create campaign'}</Button>
	</form>
{/snippet}
<div class="heading">
	<h1>My campaigns</h1>
	<div class="actions">
		{#if !empty && !data.error}
			<Button onclick={open} aria-expanded={showForm} aria-controls="campaign-name"
				><Plus aria-hidden="true" size={18} />New campaign</Button
			>
		{/if}
		<Button href="/characters" variant="secondary">My characters</Button>
	</div>
</div>
{#if data.error}
	<Alert>{data.error}</Alert>
{:else}
	{#if empty}
		<div class="empty">
			<h2>No campaigns yet</h2>
			<p>Campaigns you create or join appear here. Name one to start your own.</p>
			{@render createForm()}
			<form method="POST" action="?/join" class="join">
				<h2>Or join with an invite link</h2>
				<Field label="Invite link" forId="invite-link" error={form?.joinError}>
					<input
						id="invite-link"
						name="link"
						autocomplete="off"
						required
						value={form?.link ?? ''}
						aria-invalid={form?.joinError ? 'true' : undefined}
						aria-describedby={form?.joinError ? 'invite-link-error' : undefined}
					/>
				</Field>
				<Button type="submit" variant="secondary">Join campaign</Button>
			</form>
		</div>
	{:else}
		{#if showForm}<div class="create"><Card>{@render createForm()}</Card></div>{/if}
		<ul class="campaign-grid">
			{#each data.campaigns as item (item.campaign.id)}
				<li>
					<div>
						<h2><a href={`/campaigns/${item.campaign.id}`}>{item.campaign.name}</a></h2>
						{#if local && item.next_session_at}
							<p class="next-session">
								Next session: <time datetime={item.next_session_at}
									>{sessionDateTime(item.next_session_at)}</time
								>
							</p>
						{/if}
					</div>
					<Badge>{item.role === 'dm' ? 'DM' : 'Player'}</Badge>
				</li>
			{/each}
		</ul>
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
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.create {
		max-width: var(--panel-width);
		margin-bottom: var(--space-4);
	}
	.join {
		margin-top: var(--space-5);
		border-top: 1px solid var(--line);
		padding-top: var(--space-4);
	}
	.heading h1 {
		margin: 0;
	}
	.campaign-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 17rem), 1fr));
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* The whole tile is the campaign link. */
	.campaign-grid li {
		position: relative;
		display: grid;
		align-content: space-between;
		gap: var(--space-4);
		min-height: 8rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		background: var(--surface);
	}
	.campaign-grid h2 {
		margin: 0;
	}
	.next-session {
		margin: var(--space-1) 0 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.campaign-grid a {
		text-decoration: none;
	}
	.campaign-grid a::after {
		position: absolute;
		inset: 0;
		border-radius: var(--radius-lg);
		content: '';
	}
	.campaign-grid a:focus-visible {
		box-shadow: none;
	}
	.campaign-grid li:has(a:focus-visible) {
		box-shadow: var(--focus);
	}
	@media (hover: hover) {
		.campaign-grid li:hover {
			border-color: var(--line-strong);
			background: var(--control);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.campaign-grid li {
			transition:
				background-color var(--motion) ease-out,
				border-color var(--motion) ease-out;
		}
	}
	.empty {
		max-width: var(--panel-width);
		border-top: 1px solid var(--line);
		padding-top: var(--space-4);
	}
	.empty h2 {
		margin-bottom: var(--space-2);
		font-size: var(--text-lg);
	}
	.empty p {
		margin: 0 0 var(--space-4);
		color: var(--ink-muted);
	}
</style>
