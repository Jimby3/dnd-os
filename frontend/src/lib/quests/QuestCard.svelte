<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import { Check, Eye, EyeOff, GripVertical, X } from '@lucide/svelte';
	import Card from '#lib/ui/Card.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import ObjectiveList, { type Objective } from './ObjectiveList.svelte';
	import { dropIndex } from './reorder';

	export type Quest = {
		id: string;
		campaign_id: string;
		title: string;
		description: string;
		status: 'active' | 'completed' | 'failed';
		hidden: boolean;
		sort_order: number;
		objectives: Objective[];
	};
	type SubmitInput = Parameters<SubmitFunction>[0];
	type SubmitResult = Parameters<Exclude<Awaited<ReturnType<SubmitFunction>>, void>>[0];

	let {
		quest,
		isDM,
		canUpdateStatus,
		enhanceAction,
		position,
		total,
		first,
		last,
		onmove,
		ondrop
	}: {
		quest: Quest;
		isDM: boolean;
		canUpdateStatus: boolean;
		enhanceAction: SubmitFunction;
		position: number;
		total: number;
		first: boolean;
		last: boolean;
		onmove: (direction: -1 | 1) => void;
		ondrop: (index: number) => void;
	} = $props();
	let statusForm: HTMLFormElement;
	let statusValue: HTMLInputElement;
	let deleteDialog = $state<HTMLDialogElement>();
	let editingTitle = $state(false);
	let editingDescription = $state(false);
	let titleValue = $state('');
	let descriptionValue = $state('');
	let dragging = $state(false);
	let targetPosition = $state(0);
	let dragTimer: ReturnType<typeof setTimeout>;
	const statusLabel = (status: Quest['status']) =>
		status === 'active' ? 'Active' : status === 'completed' ? 'Completed' : 'Failed';
	const statusItems: MenuItem[] = (['active', 'completed', 'failed'] as const).map((status) => ({
		label: statusLabel(status),
		separated: status === 'completed',
		onselect: () => {
			statusValue.value = status;
			statusForm.requestSubmit();
		}
	}));
	const questItems = $derived<MenuItem[]>([
		{ label: 'Move up', disabled: first, onselect: () => onmove(-1) },
		{ label: 'Move down', disabled: last, onselect: () => onmove(1) },
		{
			label: 'Delete quest',
			separated: true,
			danger: true,
			onselect: () => deleteDialog?.showModal()
		}
	]);
	const focus = (node: HTMLElement) => node.focus();
	function startDrag(event: PointerEvent) {
		if (event.button !== 0) return;
		event.preventDefault();
		targetPosition = position;
		const begin = () => (dragging = true);
		if (event.pointerType === 'touch') dragTimer = setTimeout(begin, 200);
		else begin();
	}
	function trackDrag(event: PointerEvent) {
		if (!dragging) return;
		const target = document
			.elementFromPoint(event.clientX, event.clientY)
			?.closest<HTMLElement>('[data-quest-position]');
		if (!target) return;
		const rect = target.getBoundingClientRect();
		targetPosition = dropIndex(
			position,
			Number(target.dataset.questPosition),
			event.clientY > rect.top + rect.height / 2,
			total
		);
	}
	function finishDrag() {
		clearTimeout(dragTimer);
		if (dragging && targetPosition !== position) ondrop(targetPosition);
		dragging = false;
		targetPosition = position;
	}
	function editTitle() {
		titleValue = quest.title;
		editingTitle = true;
	}
	function editDescription() {
		descriptionValue = quest.description;
		editingDescription = true;
	}
	function cancelEdit(event: KeyboardEvent) {
		if (event.key !== 'Escape') return;
		titleValue = quest.title;
		descriptionValue = quest.description;
		editingTitle = false;
		editingDescription = false;
	}
	function enhanceEdit(input: SubmitInput) {
		return (async () => {
			const finish = await enhanceAction(input);
			if (!finish) return;
			return async (response: SubmitResult) => {
				await finish(response);
				if (response.result.type === 'success') {
					editingTitle = false;
					editingDescription = false;
				}
			};
		})();
	}
</script>

<svelte:window onpointermove={trackDrag} onpointerup={finishDrag} onpointercancel={finishDrag} />

<Card>
	<article
		class:hidden={isDM && quest.hidden}
		class:dragging
		data-quest-position={position}
		aria-labelledby="quest-{quest.id}-title"
	>
		<div class="topline">
			<h2 id="quest-{quest.id}-title">
				{#if isDM && editingTitle}
					<form class="title-form" method="POST" action="?/update" use:enhance={enhanceEdit}>
						<input type="hidden" name="id" value={quest.id} />
						<input type="hidden" name="field" value="title" />
						<input
							id="edit-quest-title-{quest.id}"
							name="value"
							aria-label="Quest title"
							required
							bind:value={titleValue}
							{@attach focus}
							onchange={(event) => event.currentTarget.form?.requestSubmit()}
							onkeydown={cancelEdit}
						/>
					</form>
				{:else if isDM}
					<button class="title-trigger" onclick={editTitle}>{quest.title}</button>
				{:else}
					{quest.title}
				{/if}
			</h2>
			<div class="status-actions">
				{#if isDM}
					<button
						type="button"
						class="drag-handle"
						aria-label="Reorder {quest.title}"
						aria-describedby="reorder-help-{quest.id}"
						onpointerdown={startDrag}
						onkeydown={(event) => {
							if (event.altKey && event.key === 'ArrowUp') {
								event.preventDefault();
								onmove(-1);
							} else if (event.altKey && event.key === 'ArrowDown') {
								event.preventDefault();
								onmove(1);
							}
						}}
					>
						<GripVertical size={18} aria-hidden="true" />
					</button>
				{/if}
				{#snippet chip()}
					<span class="status" data-status={quest.status}>
						{#if quest.status === 'completed'}
							<Check size={16} aria-hidden="true" />
						{:else if quest.status === 'failed'}
							<X size={16} aria-hidden="true" />
						{/if}
						{statusLabel(quest.status)}
					</span>
				{/snippet}
				{#if canUpdateStatus}
					<Menu label="{statusLabel(quest.status)}, change quest status" items={statusItems} face={chip} />
				{:else}
					{@render chip()}
				{/if}
				{#if isDM}
					<form method="POST" action="?/update" use:enhance={enhanceAction}>
						<input type="hidden" name="id" value={quest.id} />
						<input type="hidden" name="field" value="hidden" />
						<input type="hidden" name="value" value={String(!quest.hidden)} />
						<Button
							type="submit"
							variant="icon"
							aria-label={quest.hidden ? 'Reveal quest' : 'Hide quest'}
							aria-pressed={!quest.hidden}
							title={quest.hidden ? 'Reveal quest' : 'Hide quest'}
						>
							{#if quest.hidden}<EyeOff size={18} aria-hidden="true" />{:else}<Eye
									size={18}
									aria-hidden="true"
								/>{/if}
						</Button>
					</form>
					<Menu label="Quest actions" items={questItems} />
				{/if}
			</div>
		</div>
		<form class="sr-only" method="POST" action="?/update" use:enhance={enhanceAction} bind:this={statusForm}>
			<input type="hidden" name="id" value={quest.id} />
			<input type="hidden" name="field" value="status" />
			<input bind:this={statusValue} type="hidden" name="value" value={quest.status} />
		</form>
		{#if isDM && editingDescription}
			<form class="description-form" method="POST" action="?/update" use:enhance={enhanceEdit}>
				<input type="hidden" name="id" value={quest.id} />
				<input type="hidden" name="field" value="description" />
				<textarea
					name="value"
					aria-label="Quest description"
					rows="2"
					bind:value={descriptionValue}
					{@attach focus}
					onchange={(event) => event.currentTarget.form?.requestSubmit()}
					onkeydown={cancelEdit}></textarea>
			</form>
		{:else if quest.description || isDM}
			{#if isDM}
				<button class="description editable" onclick={editDescription}>
					{quest.description || 'Add a description'}
				</button>
			{:else}
				<p class="description">{quest.description}</p>
			{/if}
		{/if}
		{#if isDM && quest.hidden}<p class="hidden-label">Hidden from players</p>{/if}
		<ObjectiveList
			objectives={quest.objectives}
			questId={quest.id}
			{isDM}
			{canUpdateStatus}
			{enhanceAction}
		/>
		{#if isDM}
			<span id="reorder-help-{quest.id}" class="sr-only">
				Use Alt plus an arrow key to move this quest.
			</span>
			<dialog bind:this={deleteDialog} aria-labelledby="delete-title-{quest.id}">
				<h2 id="delete-title-{quest.id}">Delete quest?</h2>
				<p>This deletes the quest and its objectives.</p>
				<div class="dialog-actions">
					<Button variant="secondary" onclick={() => deleteDialog?.close()}>Cancel</Button>
					<form method="POST" action="?/delete" use:enhance={enhanceAction}>
						<input type="hidden" name="id" value={quest.id} />
						<Button type="submit" variant="danger">Delete quest</Button>
					</form>
				</div>
			</dialog>
		{/if}
	</article>
</Card>

<style>
	article {
		min-width: 0;
	}
	article.hidden {
		border-radius: var(--radius-md);
		outline: 1px dashed var(--line-strong);
		outline-offset: var(--space-2);
	}
	.topline {
		display: flex;
		flex-wrap: wrap;
		align-items: start;
		justify-content: space-between;
		gap: var(--space-3);
	}
	.title-form {
		flex: 1;
		min-width: 0;
	}
	.title-trigger {
		width: 100%;
		min-width: 0;
		background: transparent;
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
		text-align: start;
		overflow-wrap: anywhere;
	}
	.status-actions {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		flex: 0 0 auto;
	}
	.drag-handle {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: var(--tap);
		min-height: var(--tap);
		border-radius: var(--radius-sm);
		color: var(--ink-muted);
		cursor: grab;
		touch-action: none;
	}
	article.dragging {
		opacity: 0.55;
	}
	.dialog-actions {
		display: flex;
		justify-content: end;
		gap: var(--space-2);
	}
	dialog {
		max-width: min(var(--panel-width), calc(100vw - 2 * var(--space-3)));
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
	h2 {
		flex: 1 1 14rem;
		min-width: 0;
		margin: 0;
		font-size: var(--text-lg);
		overflow-wrap: anywhere;
	}
	.status {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		flex: 0 0 auto;
		border: 1px solid var(--line);
		border-radius: var(--radius-pill);
		padding: var(--space-1) var(--space-2);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.status[data-status='completed'] {
		color: var(--success);
	}
	.status[data-status='failed'] {
		color: var(--danger);
	}
	.description {
		margin: var(--space-2) 0 var(--space-4);
		color: var(--ink-muted);
		text-align: start;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.editable {
		width: 100%;
		padding: 0;
		background: transparent;
	}
	.description-form {
		margin: var(--space-2) 0 var(--space-4);
	}
	.description-form textarea {
		field-sizing: content;
	}
	.hidden-label {
		margin: var(--space-2) 0 var(--space-3);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
</style>
