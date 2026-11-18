<script lang="ts">
	import { enhance } from '$app/forms';
	import { ChevronRight } from '@lucide/svelte';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import {
		choiceOf,
		groups,
		isOn,
		permissions,
		resetPlayer,
		setChoice,
		setDefault,
		summary,
		type Choice,
		type Perms
	} from '#lib/permissions.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import SaveState from '#lib/ui/SaveState.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	// `perms` is what the controls show. `saved` is the last state the server accepted.
	// The page owns this state after load, so it reads `data` once on purpose.
	// svelte-ignore state_referenced_locally
	let perms = $state.raw<Perms | null>(data.permissions);
	// svelte-ignore state_referenced_locally
	let saved: Perms | null = data.permissions;
	let failed: Perms | null = null;
	let status = $state<'idle' | 'saving' | 'saved' | 'error'>('idle');
	let form: HTMLFormElement;
	let timer: ReturnType<typeof setTimeout>;
	let inFlight = false;
	let queued = false;

	const initials = (name: string) =>
		name
			.split(/\s+/)
			.filter(Boolean)
			.slice(0, 2)
			.map((word) => word[0].toUpperCase())
			.join('');

	// Wait 300 ms for more changes, then send. One request at a time. A change during a send waits.
	function change(next: Perms) {
		perms = next;
		status = 'saving';
		clearTimeout(timer);
		timer = setTimeout(flush, 300);
	}
	function flush() {
		if (inFlight) queued = true;
		else form.requestSubmit();
	}
	function retry() {
		if (failed) change(failed);
	}
	const effective = (account: string, key: string) => {
		const choice = choiceOf(perms!, account, key);
		return choice === 'default' ? isOn(perms!, key) : choice === 'allow';
	};
</script>

<svelte:head><title>Settings · {data.campaign.name} · dnd-os</title></svelte:head>

<div class="settings">
	<h1>{data.campaign.name}</h1>
	<CampaignNav campaignId={data.campaign.id} current="settings" isDM />

	<form
		method="POST"
		action="?/save"
		bind:this={form}
		use:enhance={({ formData }) => {
			const sent = perms!;
			inFlight = true;
			formData.set('perms', JSON.stringify(sent));
			return async ({ result }) => {
				inFlight = false;
				if (result.type === 'success') {
					saved = sent;
					if (queued) {
						queued = false;
						flush();
					} else if (perms === sent) status = 'saved';
				} else {
					clearTimeout(timer);
					queued = false;
					failed = perms;
					perms = saved;
					status = 'error';
				}
			};
		}}
	>
		<div class="head">
			<div>
				<h2>Player permissions</h2>
				<p class="muted">Choose what players can do at the table. DMs can always use every tool.</p>
			</div>
			<div class={['savebar', { idle: status === 'idle' }]}>
				<SaveState state={status} onretry={retry} />
			</div>
		</div>

		{#if !perms}
			<Alert>Could not load permissions. Reload the page.</Alert>
		{:else}
			<Card>
				<h3>Everyone</h3>
				{#each groups as group (group)}
					<section aria-labelledby="everyone-{group}">
						<h4 id="everyone-{group}">{group}</h4>
						<ul class="tools">
							{#each permissions.filter((permission) => permission.group === group) as permission (permission.key)}
								<li class="tool">
									<permission.icon size={20} aria-hidden="true" />
									<div class="text">
										<span class="name">{permission.label}</span>
										<span class="description">{permission.description}</span>
									</div>
									<Switch
										label={permission.label}
										checked={isOn(perms, permission.key)}
										onchange={(on) => change(setDefault(perms!, permission.key, on))}
									/>
								</li>
							{/each}
						</ul>
					</section>
				{/each}
			</Card>

			<Card>
				<h3>Exceptions</h3>
				<p class="muted">Allow or deny a tool for one player. Everyone else follows the defaults.</p>
				{#if data.players.length}
					<ul class="players">
						{#each data.players as player (player.account_id)}
							<li>
								<details>
									<summary>
										<span class="avatar" aria-hidden="true">{initials(player.display_name)}</span>
										<span class="player-name">{player.display_name}</span>
										<span class="chip">{summary(perms, player.account_id)}</span>
										<ChevronRight class="chevron" size={20} aria-hidden="true" />
									</summary>
									<div class="expanded">
										{#each groups as group (group)}
											<section aria-labelledby="{player.account_id}-{group}">
												<h4 id="{player.account_id}-{group}">{group}</h4>
												<ul class="tools">
													{#each permissions.filter((permission) => permission.group === group) as permission (permission.key)}
														<li class="tool exception">
															<permission.icon size={20} aria-hidden="true" />
															<div class="text">
																<span class="name">{permission.label}</span>
																<span class="now"
																	>Now: {effective(player.account_id, permission.key) ? 'on' : 'off'}</span
																>
															</div>
															<Segmented
																name="{player.account_id}-{permission.key}"
																legend="{permission.label} for {player.display_name}"
																value={choiceOf(perms, player.account_id, permission.key)}
																options={[
																	{
																		value: 'default',
																		label: `Default (${isOn(perms, permission.key) ? 'on' : 'off'})`,
																		short: 'Default'
																	},
																	{ value: 'allow', label: 'Allow' },
																	{ value: 'deny', label: 'Deny' }
																]}
																onchange={(choice) =>
																	change(
																		setChoice(perms!, player.account_id, permission.key, choice as Choice)
																	)}
															/>
														</li>
													{/each}
												</ul>
											</section>
										{/each}
										<div class="reset">
											<Button
												variant="ghost"
												size="sm"
												disabled={summary(perms, player.account_id) === 'Follows defaults'}
												onclick={() => change(resetPlayer(perms!, player.account_id))}
												>Reset to defaults</Button
											>
										</div>
									</div>
								</details>
							</li>
						{/each}
					</ul>
				{:else}
					<EmptyState>
						<p>
							No players yet. Invite players from the <a href="/campaigns/{data.campaign.id}">Overview</a>
							tab to set exceptions.
						</p>
					</EmptyState>
				{/if}
			</Card>
		{/if}
	</form>
</div>

<style>
	.settings {
		max-width: 48rem;
		margin-inline: auto;
	}
	form {
		gap: var(--space-4);
	}
	.head {
		display: flex;
		align-items: start;
		justify-content: space-between;
		gap: var(--space-3);
	}
	.head h2 {
		margin-bottom: var(--space-1);
	}
	.head p {
		margin: 0;
	}
	/* The status stays in view while the page scrolls. */
	.savebar {
		position: sticky;
		top: var(--space-2);
		z-index: var(--z-panel);
		flex: none;
		border: 1px solid var(--line);
		border-radius: var(--radius-pill);
		padding: 0 var(--space-3);
		background: var(--surface);
	}
	.savebar.idle {
		visibility: hidden;
	}
	h3 {
		margin-bottom: var(--space-1);
		font-size: var(--text-lg);
	}
	h4 {
		margin: var(--space-3) 0 var(--space-1);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.tool {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		gap: var(--space-3);
		align-items: center;
		min-height: var(--tap);
		border-top: 1px solid var(--line);
		padding: var(--space-1) 0;
	}
	.text {
		display: grid;
		min-width: 0;
	}
	.name {
		font-weight: var(--weight-medium);
	}
	.description,
	.now {
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.now {
		display: none;
	}
	.exception {
		grid-template-columns: auto minmax(0, 1fr) 20rem;
	}
	.players > li {
		border-top: 1px solid var(--line);
	}
	.players > li:first-child {
		margin-top: var(--space-3);
	}
	summary {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--tap);
		padding: var(--space-2) 0;
		cursor: pointer;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.avatar {
		display: grid;
		flex: none;
		place-items: center;
		width: 2.25rem;
		height: 2.25rem;
		border-radius: var(--radius-round);
		background: var(--control);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.player-name {
		flex: none;
		font-weight: var(--weight-medium);
	}
	.chip {
		min-width: 0;
		margin-inline-start: auto;
		color: var(--ink-muted);
		font-size: var(--text-sm);
		text-align: end;
	}
	summary :global(.chevron) {
		flex: none;
		color: var(--ink-muted);
	}
	details[open] summary :global(.chevron) {
		rotate: 90deg;
	}
	.expanded {
		padding-bottom: var(--space-3);
	}
	.reset {
		margin-top: var(--space-3);
	}
	@media (prefers-reduced-motion: no-preference) {
		summary :global(.chevron) {
			transition: rotate var(--motion) ease-out;
		}
	}
	@media (max-width: 600px) {
		.settings {
			padding-bottom: var(--space-6);
		}
		.head {
			display: block;
		}
		/* A bar at the bottom of the screen, so the thumb sees it. */
		.savebar {
			position: fixed;
			inset-block: auto var(--safe-bottom);
			inset-inline: var(--space-3);
			margin-block-end: var(--space-2);
			justify-content: center;
			border-radius: var(--radius-md);
			box-shadow: var(--shadow);
		}
		.exception {
			grid-template-columns: auto minmax(0, 1fr);
		}
		.exception :global(.segmented) {
			grid-column: 1 / -1;
		}
		.now {
			display: block;
		}
		.chip {
			text-align: start;
		}
		summary {
			flex-wrap: wrap;
		}
		/* Name and chevron share the first line. The summary drops to its own line. */
		.player-name {
			flex: 1;
		}
		summary :global(.chevron) {
			order: 2;
		}
		.chip {
			order: 3;
			flex: 1 1 100%;
			margin: 0;
		}
	}
</style>
