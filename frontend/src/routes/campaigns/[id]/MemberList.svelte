<script lang="ts">
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { localDateTime, relativeTime } from '#lib/time.ts';

	export type Member = {
		account_id: string;
		display_name: string;
		email?: string;
		role: 'dm' | 'player';
		last_seen_at: string | null;
		online: boolean;
	};
	let { members, ownerId, isOwner }: { members: Member[]; ownerId: string; isOwner: boolean } = $props();

	let dms = $derived(members.filter((member) => member.role === 'dm'));
	let players = $derived(members.filter((member) => member.role === 'player'));

	let roleForm: HTMLFormElement;
	let roleTarget = $state({ account: '', role: '' });
	let save = $state<{ kind: 'idle' | 'saving' | 'saved' | 'error'; text: string }>({
		kind: 'idle',
		text: ''
	});
	let removeDialog: HTMLDialogElement;
	let removing = $state<Member | null>(null);
	let removeError = $state('');
	let removedName = $state('');
	let removedTimer: ReturnType<typeof setTimeout>;
	let pending = $state(false);

	const items = (member: Member): MenuItem[] => {
		const makeDM = member.role === 'player';
		const lastDM = !makeDM && dms.length === 1;
		const list: MenuItem[] = [
			{
				label: makeDM ? 'Make DM' : 'Make player',
				disabled: lastDM,
				reason: 'A campaign needs at least one DM.',
				onselect: async () => {
					roleTarget = { account: member.account_id, role: makeDM ? 'dm' : 'player' };
					await tick(); // the hidden inputs must hold the new values before submit
					roleForm.requestSubmit();
				}
			}
		];
		if (member.account_id !== ownerId)
			list.push({
				label: 'Remove from campaign',
				danger: true,
				separated: true,
				disabled: member.role === 'dm' && dms.length === 1,
				reason: 'A campaign needs at least one DM.',
				onselect: () => {
					removing = member;
					removeError = '';
					removeDialog.showModal();
				}
			});
		return list;
	};
	// The title holds the exact time in the viewer's zone. The server renders in its own zone, so set it in the browser.
	const exactTime = (iso: string) => (el: HTMLElement) => void (el.title = localDateTime(iso));
</script>

{#snippet row(member: Member)}
	<li>
		<span class="avatar" aria-hidden="true">{member.display_name.trim().charAt(0).toUpperCase()}</span>
		<div class="who">
			<strong>{member.display_name}</strong>
			{#if member.email}<span class="email">{member.email}</span>{/if}
			{#if member.online}
				<span class="activity"><span class="dot" aria-hidden="true"></span>At the table now</span>
			{:else if member.last_seen_at}
				<span class="activity" {@attach exactTime(member.last_seen_at)}
					>Last at the table {relativeTime(member.last_seen_at)}</span
				>
			{:else}
				<span class="activity">Never joined the table</span>
			{/if}
		</div>
		<span class="badges">
			{#if member.account_id === ownerId}<Badge>Owner</Badge>{/if}
			<Badge>{member.role === 'dm' ? 'DM' : 'Player'}</Badge>
		</span>
		{#if isOwner}<Menu label={`Actions for ${member.display_name}`} items={items(member)} />{/if}
	</li>
{/snippet}

<section aria-labelledby="members-heading">
	<div class="section-heading">
		<h2 id="members-heading">Party <span class="count">{members.length}</span></h2>
		<span class="save" class:error={save.kind === 'error'} role="status">{save.text}</span>
	</div>
	{#if removedName}<div class="notice"><Alert tone="success">{removedName} was removed.</Alert></div>{/if}
	{#each [{ label: 'Dungeon Masters', people: dms }, { label: 'Players', people: players }] as group (group.label)}
		{#if group.people.length}
			<h3 class="group-title">{group.label}</h3>
			<ul class="rows">
				{#each group.people as member (member.account_id)}{@render row(member)}{/each}
			</ul>
		{/if}
	{/each}
	{#if !players.length}
		<p class="muted empty">
			No players yet. {#if isOwner}
				Create an invite link to add one.{/if}
		</p>
	{/if}
</section>

<form
	bind:this={roleForm}
	method="POST"
	action="?/role"
	hidden
	use:enhance={() => {
		save = { kind: 'saving', text: 'Saving…' };
		return async ({ result, update }) => {
			const failed = result.type === 'failure' || result.type === 'error';
			save = failed
				? {
						kind: 'error',
						text: String((result.type === 'failure' && result.data?.memberError) || 'Could not save.')
					}
				: { kind: 'saved', text: 'Saved' };
			await update();
		};
	}}
>
	<input type="hidden" name="account" value={roleTarget.account} />
	<input type="hidden" name="role" value={roleTarget.role} />
</form>

<dialog bind:this={removeDialog} aria-labelledby="remove-title">
	{#if removing}
		<form
			method="POST"
			action="?/remove"
			use:enhance={() => {
				pending = true;
				removeError = '';
				return async ({ result, update }) => {
					pending = false;
					if (result.type !== 'success') {
						removeError = String(
							(result.type === 'failure' && result.data?.memberError) || 'Could not remove the member.'
						);
						return;
					}
					removedName = removing?.display_name ?? '';
					removeDialog.close();
					clearTimeout(removedTimer);
					removedTimer = setTimeout(() => (removedName = ''), 6000);
					await update();
				};
			}}
		>
			<h2 id="remove-title">Remove {removing.display_name}?</h2>
			<p>
				They lose access to this campaign at once. Their character sheet is unassigned and stays in their
				account. Chat history stays.
			</p>
			{#if removeError}<Alert>{removeError}</Alert>{/if}
			<input type="hidden" name="account" value={removing.account_id} />
			<div class="buttons">
				<Button variant="secondary" onclick={() => removeDialog.close()}>Cancel</Button>
				<Button variant="danger" type="submit" disabled={pending}>{pending ? 'Removing…' : 'Remove'}</Button>
			</div>
		</form>
	{/if}
</dialog>

<style>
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
	.count {
		margin-inline-start: var(--space-1);
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.save {
		color: var(--success);
		font-size: var(--text-sm);
	}
	.save.error {
		color: var(--danger);
	}
	.notice {
		margin-bottom: var(--space-2);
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
		grid-template-columns: auto minmax(0, 1fr) auto auto;
		align-items: center;
		gap: var(--space-3);
		border-bottom: 1px solid var(--line);
		padding: var(--space-3) 0;
	}
	.avatar {
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		border-radius: var(--radius-round);
		background: var(--control);
		color: var(--ink);
		font-weight: var(--weight-medium);
	}
	.who {
		display: grid;
		min-width: 0;
	}
	.email,
	.activity {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		overflow-wrap: anywhere;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.dot {
		width: var(--space-2);
		height: var(--space-2);
		border-radius: var(--radius-round);
		background: var(--success);
	}
	.badges {
		display: flex;
		gap: var(--space-1);
	}
	.empty {
		border-top: 1px solid var(--line);
		padding-top: var(--space-3);
		font-size: var(--text-sm);
	}
	dialog {
		width: min(var(--panel-width), 100vw - 2 * var(--space-3));
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		background: var(--surface);
		color: var(--ink);
		box-shadow: var(--shadow-modal);
	}
	dialog::backdrop {
		background: var(--scrim);
	}
	/* The global form rule is a grid with a gap. Margins set the rhythm here. */
	dialog form {
		display: block;
	}
	dialog h2 {
		margin: 0 0 var(--space-2);
		font-size: var(--text-lg);
	}
	.buttons {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	/* Phones: name and badges on the first line, activity on the second. */
	@media (max-width: 720px) {
		.rows li {
			grid-template-columns: auto minmax(0, 1fr) auto auto;
			gap: var(--space-2);
		}
		.who {
			display: contents;
		}
		.who strong {
			grid-column: 2;
			grid-row: 1;
		}
		.email,
		.activity {
			grid-column: 2 / -1;
		}
		.email {
			grid-row: 2;
		}
		.activity {
			grid-row: 2;
		}
		.email ~ .activity {
			grid-row: 3;
		}
		.badges {
			grid-column: 3;
			grid-row: 1;
		}
		.avatar {
			grid-row: 1 / span 2;
		}
	}
</style>
