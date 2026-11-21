<script lang="ts">
	import SessionCard from './SessionCard.svelte';
	import { sessionDateTime, sessionTime } from '../time';
	import type { SessionDialogMode } from './SessionDialog.svelte';
	import Menu from '#lib/ui/Menu.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import { rsvpSummary, sessionLength, type GameSession } from './rsvp';

	let {
		session,
		memberCount,
		local,
		past = false,
		isDM,
		campaignId,
		viewerId,
		onaction,
		onrestore
	}: {
		session: GameSession;
		memberCount: number;
		local: boolean;
		past?: boolean;
		isDM: boolean;
		campaignId: string;
		viewerId?: string;
		onaction: (mode: SessionDialogMode) => void;
		onrestore: () => void;
	} = $props();

	const day = new Intl.DateTimeFormat('en', { day: 'numeric' });
	const weekday = new Intl.DateTimeFormat('en', { weekday: 'short' });
	const monthYear = new Intl.DateTimeFormat('en', { month: 'short', year: 'numeric' });
	const date = $derived(new Date(session.starts_at));
	const length = $derived(sessionLength(session));
</script>

<li class="session-row">
	<div class="date" aria-hidden="true">
		{#if local}<strong>{day.format(date)}</strong><span>{weekday.format(date)}</span>{/if}
	</div>
	<div class="details">
		<div class="title">
			<strong class={{ cancelled: session.status === 'cancelled' }}>{session.title}</strong>
			{#if session.status === 'cancelled'}<Badge>Cancelled</Badge>{/if}
		</div>
		{#if local}
			<p>
				<time datetime={session.starts_at}>
					<span class="sr-only">{sessionDateTime(date)}</span><span aria-hidden="true"
						>{past ? `${monthYear.format(date)} · ` : ''}{sessionTime(date)}</span
					>
				</time>{length ? ` · ${length}` : ''}
			</p>
		{/if}
		{#if session.notes}<p class="note">{session.notes}</p>{/if}
		<p>{rsvpSummary(session.rsvps, memberCount)}</p>
	</div>
	{#if !past}
		<div class="rsvp">
			<SessionCard compact {session} {campaignId} {viewerId} />
		</div>
	{/if}
	{#if isDM}
		<div class="actions">
			<Menu
				label={`Actions for ${session.title}`}
				items={[
					{ label: 'Edit', onselect: () => onaction('edit') },
					session.status === 'cancelled'
						? { label: 'Restore', onselect: onrestore }
						: { label: 'Cancel session', danger: true, onselect: () => onaction('cancel') },
					{ label: 'Delete session', danger: true, separated: true, onselect: () => onaction('delete') }
				]}
			/>
		</div>
	{/if}
</li>

<style>
	.session-row {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto auto;
		align-items: start;
		gap: var(--space-3);
		border-bottom: 1px solid var(--line);
		padding: var(--space-3) 0;
	}
	.rsvp:empty {
		display: none;
	}
	.actions {
		grid-column: 4;
	}
	@media (max-width: 720px) {
		.session-row {
			grid-template-columns: auto minmax(0, 1fr) auto;
		}
		.actions {
			grid-column: 3;
			grid-row: 1;
		}
		.rsvp {
			grid-column: 1 / -1;
			grid-row: 2;
		}
	}
	.date {
		display: grid;
		justify-items: center;
		min-inline-size: var(--tap);
		gap: var(--space-1);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.date strong {
		color: var(--ink);
		font-size: var(--text-xl);
		font-variant-numeric: tabular-nums;
		line-height: 1;
	}
	.details {
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.cancelled {
		text-decoration: line-through;
	}
	p {
		margin: var(--space-1) 0 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.note {
		white-space: pre-line;
	}
</style>
