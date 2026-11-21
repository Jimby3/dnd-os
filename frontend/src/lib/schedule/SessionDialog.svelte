<script lang="ts" module>
	export type SessionDialogMode = 'create' | 'edit' | 'cancel' | 'delete';
</script>

<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { tick, untrack } from 'svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import { sessionZone } from '../time';
	import type { GameSession } from './rsvp';

	let {
		campaignId,
		mode,
		session,
		defaultTitle,
		onclose
	}: {
		campaignId: string;
		mode: SessionDialogMode;
		session?: GameSession;
		defaultTitle: string;
		onclose: () => void;
	} = $props();

	const options = [
		{ value: '120', label: '2 h' },
		{ value: '180', label: '3 h' },
		{ value: '240', label: '4 h' },
		{ value: 'other', label: 'Other' }
	];
	const headings = { create: 'Schedule session', edit: 'Edit session', cancel: 'Cancel', delete: 'Delete' };
	const id = $props.id();
	const minute = 60_000;
	const pad = (n: number) => String(n).padStart(2, '0');
	const dateValue = (date: Date) =>
		`${String(date.getFullYear()).padStart(4, '0')}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
	const timeValue = (date: Date) => `${pad(date.getHours())}:${pad(date.getMinutes())}`;
	const original = untrack(() => session);
	const originalStart = original ? new Date(original.starts_at) : undefined;
	const originalLength =
		originalStart && original?.ends_at ? Date.parse(original.ends_at) - originalStart.getTime() : null;
	const originalMinutes = originalLength === null ? 180 : Math.max(1, Math.round(originalLength / minute));

	let open = $state(true);
	let date = $state(originalStart ? dateValue(originalStart) : '');
	let clock = $state(originalStart ? timeValue(originalStart) : '');
	let title = $state(original?.title ?? '');
	let notes = $state(original?.notes ?? '');
	let length = $state(
		options.some(({ value }) => Number(value) === originalMinutes) ? String(originalMinutes) : 'other'
	);
	let custom = $state<number | undefined>(originalMinutes);
	let noEnd = $state(!!original && originalLength === null);
	let saved = $state(false);
	let pending = $state(false);
	let error = $state('');
	let dateError = $state('');
	let dateInput = $state<HTMLInputElement>();
	let copyButton: HTMLElement | undefined;
	const minutes = $derived(length === 'other' ? custom : Number(length));
	const editing = $derived(mode === 'create' || mode === 'edit');
	const action = $derived(mode === 'edit' || mode === 'cancel' ? 'update' : mode);
	const heading = $derived(editing ? headings[mode] : `${headings[mode]} ${session?.title}?`);
	const zone = $derived.by(() => {
		const start = new Date(`${date}T${clock || '12:00'}`);
		return sessionZone(Number.isNaN(start.getTime()) ? new Date() : start);
	});

	const submit: SubmitFunction = ({ formData, cancel }) => {
		error = '';
		dateError = '';
		if (editing) {
			const sameTime =
				originalStart && date === dateValue(originalStart) && clock === timeValue(originalStart);
			const starts = sameTime ? originalStart : new Date(`${date}T${clock}`);
			if (
				!sameTime &&
				(Number.isNaN(starts.getTime()) ||
					dateValue(starts) !== date ||
					timeValue(starts) !== clock ||
					starts.getTime() <= Date.now())
			) {
				cancel();
				dateError =
					starts.getTime() <= Date.now() ? 'Pick a date in the future.' : 'Pick a valid date and time.';
				void tick().then(() => dateInput?.focus());
				return;
			}
			if (!sameTime) formData.set('starts_at', starts.toISOString());
			if (noEnd) formData.set('clear_ends_at', 'on');
			else if (minutes !== undefined) {
				const duration =
					minutes === originalMinutes ? (originalLength ?? minutes * minute) : minutes * minute;
				const ends = new Date(starts.getTime() + duration);
				if (Number.isNaN(ends.getTime()) || ends.getUTCFullYear() > 9999) {
					cancel();
					error = 'Pick a shorter session length.';
					return;
				}
				formData.set('ends_at', ends.toISOString());
			}
		}
		pending = true;
		return async ({ result }) => {
			if (result.type === 'success') {
				await invalidateAll();
				if (mode === 'create') {
					saved = true;
					await tick();
					copyButton?.focus();
				} else {
					open = false;
				}
			} else if (result.type === 'failure' && result.data?.dateError) {
				dateError = String(result.data.dateError);
				await tick();
				dateInput?.focus();
			} else {
				error =
					result.type === 'failure'
						? String(result.data?.error ?? 'Could not save the session.')
						: 'Could not save the session.';
			}
			pending = false;
		};
	};

	async function nextWeek() {
		const start = new Date(`${date}T12:00`);
		date = dateValue(new Date(start.getFullYear(), start.getMonth(), start.getDate() + 7, 12));
		title = '';
		saved = false;
		await tick();
		dateInput?.focus();
	}
</script>

<Dialog bind:open title={heading} {onclose}>
	{#if saved}
		<p role="status">Session scheduled.</p>
		<div class="dialog-buttons buttons">
			<Button variant="ghost" {@attach (element) => void (copyButton = element)} onclick={nextWeek}>
				Schedule the next one a week later
			</Button>
			<Button onclick={() => (open = false)}>Done</Button>
		</div>
	{:else}
		<form method="POST" action="/campaigns/{campaignId}/schedule?/{action}" use:enhance={submit}>
			{#if session}<input type="hidden" name="id" value={session.id} />{/if}
			{#if error}<Alert>{error}</Alert>{/if}
			{#if editing}
				<div class="when">
					<Field label="Date" forId="{id}-date" error={dateError}>
						<input
							id="{id}-date"
							type="date"
							bind:value={date}
							bind:this={dateInput}
							oninput={() => (dateError = '')}
							aria-invalid={dateError ? true : undefined}
							aria-describedby={dateError ? `${id}-date-error` : undefined}
							required
						/>
					</Field>
					<Field label="Start time" forId="{id}-time">
						<input
							id="{id}-time"
							type="time"
							bind:value={clock}
							oninput={() => (dateError = '')}
							aria-describedby="{id}-zone"
							required
						/>
					</Field>
				</div>
				<small id="{id}-zone">Times are in your zone, {zone}. Players see their own.</small>
				<fieldset class="length">
					<legend>Length</legend>
					{#if !noEnd}
						<Segmented
							name="{id}-length"
							legend="Length"
							{options}
							value={length}
							onchange={(value) => (length = value)}
						/>
						{#if length === 'other'}
							<Field label="Length in minutes" forId="{id}-minutes">
								<input id="{id}-minutes" type="number" bind:value={custom} min="1" required />
							</Field>
						{/if}
					{/if}
					<label class="no-end"><input type="checkbox" bind:checked={noEnd} /> No end time</label>
				</fieldset>
				<Field label="Title" forId="{id}-title">
					<input id="{id}-title" name="title" bind:value={title} placeholder={defaultTitle} />
				</Field>
				<Field label="Note (optional)" forId="{id}-note">
					<textarea id="{id}-note" name="notes" bind:value={notes} rows="2"></textarea>
				</Field>
			{:else if mode === 'cancel'}
				<input type="hidden" name="status" value="cancelled" />
				<p>Players see it as cancelled.</p>
			{:else}
				<p>This removes the session and its RSVPs.</p>
			{/if}
			<div class="dialog-buttons buttons">
				<Button variant="secondary" disabled={pending} onclick={() => (open = false)}
					>{editing ? 'Close' : 'Keep it'}</Button
				>
				<Button type="submit" variant={editing ? 'primary' : 'danger'} disabled={pending}>
					{pending ? 'Saving…' : editing ? 'Save' : mode === 'cancel' ? 'Cancel session' : 'Delete session'}
				</Button>
			</div>
		</form>
	{/if}
</Dialog>

<style>
	.when {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		align-items: start;
		gap: var(--space-3);
	}
	.when input {
		min-inline-size: 0;
		inline-size: 100%;
	}
	small {
		margin-top: calc(-1 * var(--space-2));
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.length {
		display: grid;
		gap: var(--space-2);
		border: 0;
		margin: 0;
		padding: 0;
		min-inline-size: 0;
	}
	legend {
		margin-bottom: var(--space-1);
		padding: 0;
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.no-end {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		gap: var(--space-2);
	}
	p {
		margin: 0 0 var(--space-2);
	}
	.buttons {
		flex-wrap: wrap;
	}
</style>
