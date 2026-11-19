<script lang="ts">
	import { Eye, EyeOff, Trash2 } from '@lucide/svelte';
	import { enhance, type SubmitFunction } from '$app/forms';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { dropIndex, moveToIndex } from './reorder';
	import { progressText } from './state';

	export type Objective = {
		id: string;
		text: string;
		done: boolean;
		hidden: boolean;
		sort_order: number;
	};
	type SubmitInput = Parameters<SubmitFunction>[0];
	type SubmitResult = Parameters<Exclude<Awaited<ReturnType<SubmitFunction>>, void>>[0];

	let {
		objectives,
		questId,
		isDM,
		canUpdateStatus,
		enhanceAction
	}: {
		objectives: Objective[];
		questId: string;
		isDM: boolean;
		canUpdateStatus: boolean;
		enhanceAction: SubmitFunction;
	} = $props();
	let doneCount = $derived(objectives.filter((objective) => objective.done).length);
	let editingId = $state<string | null>(null);
	let editText = $state('');
	let addInput = $state<HTMLInputElement>();
	let orderForm = $state<HTMLFormElement>();
	let orderInput = $state<HTMLInputElement>();
	let dragFrom = $state<number | null>(null);
	let dragTo = $state<number | null>(null);
	let dragTimer: ReturnType<typeof setTimeout>;

	const focus = (node: HTMLElement) => node.focus();
	function edit(objective: Objective) {
		editingId = objective.id;
		editText = objective.text;
	}
	function cancelEdit() {
		editingId = null;
	}
	function addObjective() {
		addInput?.form?.requestSubmit();
	}
	function moveObjective(index: number, direction: -1 | 1) {
		submitOrder(index, index + direction);
	}
	function submitOrder(from: number, to: number) {
		const next = moveToIndex(objectives, from, to);
		if (next === objectives) return;
		orderInput!.value = next.map((objective) => objective.id).join(',');
		orderForm?.requestSubmit();
	}
	function startDrag(event: PointerEvent, index: number) {
		if (event.button !== 0) return;
		event.preventDefault();
		const begin = () => {
			dragFrom = index;
			dragTo = index;
		};
		if (event.pointerType === 'touch') dragTimer = setTimeout(begin, 200);
		else begin();
	}
	function trackDrag(event: PointerEvent) {
		if (dragFrom === null) return;
		const target = document
			.elementFromPoint(event.clientX, event.clientY)
			?.closest<HTMLElement>('[data-objective-position]');
		if (!target) return;
		const rect = target.getBoundingClientRect();
		dragTo = dropIndex(
			dragFrom,
			Number(target.dataset.objectivePosition),
			event.clientY > rect.top + rect.height / 2,
			objectives.length
		);
	}
	function finishDrag() {
		clearTimeout(dragTimer);
		if (dragFrom !== null && dragTo !== null && dragFrom !== dragTo) submitOrder(dragFrom, dragTo);
		dragFrom = null;
		dragTo = null;
	}
	const objectiveItems = (index: number): MenuItem[] => [
		{ label: 'Move up', disabled: index === 0, onselect: () => moveObjective(index, -1) },
		{
			label: 'Move down',
			disabled: index === objectives.length - 1,
			onselect: () => moveObjective(index, 1)
		},
		{
			label: objectives[index].hidden ? 'Reveal objective' : 'Hide objective',
			separated: true,
			onselect: () =>
				(
					document.getElementById(`objective-visibility-${objectives[index].id}`) as HTMLFormElement
				).requestSubmit()
		},
		{
			label: 'Delete objective',
			danger: true,
			onselect: () =>
				(
					document.getElementById(`objective-delete-${objectives[index].id}`) as HTMLFormElement
				).requestSubmit()
		}
	];
	function enhanceEdit(input: SubmitInput) {
		return (async () => {
			const finish = await enhanceAction(input);
			if (!finish) return;
			return async (response: SubmitResult) => {
				await finish(response);
				if (response.result.type === 'success') editingId = null;
			};
		})();
	}
</script>

<svelte:window onpointermove={trackDrag} onpointerup={finishDrag} onpointercancel={finishDrag} />

<div class="objectives">
	<div class="list-heading">
		<h3>Objectives</h3>
		<span class="progress">{progressText(doneCount, objectives.length)}</span>
	</div>
	{#if !isDM && !canUpdateStatus}
		<p id="quest-permission-{questId}" class="permission-note">Your DM turned off quest updates.</p>
	{/if}
	{#if objectives.length}
		<ul>
			{#each objectives as objective, index (objective.id)}
				<li class:hidden={isDM && objective.hidden} data-objective-position={index}>
					<form class="done-form" method="POST" action="?/objective" use:enhance={enhanceAction}>
						<input type="hidden" name="mode" value="done" />
						<input type="hidden" name="quest" value={questId} />
						<input type="hidden" name="objective" value={objective.id} />
						<label class="done-row">
							<input
								type="checkbox"
								name="done"
								checked={objective.done}
								disabled={!canUpdateStatus}
								aria-describedby={!canUpdateStatus ? `quest-permission-${questId}` : undefined}
								onchange={(event) => event.currentTarget.form?.requestSubmit()}
							/>
							{#if isDM}
								<button type="button" class="edit-trigger" onclick={() => edit(objective)}
									>{objective.text}</button
								>
							{:else}
								<span class:completed={objective.done}>{objective.text}</span>
							{/if}
							{#if isDM && objective.hidden}<Badge>Hidden</Badge>{/if}
						</label>
					</form>
					{#if isDM}
						<div class="row-actions">
							<button
								type="button"
								class="drag-handle"
								aria-label="Reorder {objective.text}"
								aria-describedby="objective-reorder-help-{questId}"
								onpointerdown={(event) => startDrag(event, index)}
								onkeydown={(event) => {
									if (event.altKey && event.key === 'ArrowUp') {
										event.preventDefault();
										moveObjective(index, -1);
									} else if (event.altKey && event.key === 'ArrowDown') {
										event.preventDefault();
										moveObjective(index, 1);
									}
								}}
							>
								<span aria-hidden="true">⋮⋮</span>
							</button>
							<div class="mobile-menu">
								<Menu label="Objective actions" items={objectiveItems(index)} />
							</div>
							<form
								id="objective-visibility-{objective.id}"
								method="POST"
								action="?/objective"
								use:enhance={enhanceAction}
							>
								<input type="hidden" name="mode" value="hidden" />
								<input type="hidden" name="quest" value={questId} />
								<input type="hidden" name="objective" value={objective.id} />
								<input type="hidden" name="hidden" value={String(!objective.hidden)} />
								<Button
									type="submit"
									variant="icon"
									aria-label={objective.hidden ? 'Reveal objective' : 'Hide objective'}
									aria-pressed={!objective.hidden}
									title={objective.hidden ? 'Reveal objective' : 'Hide objective'}
								>
									{#if objective.hidden}<EyeOff size={18} aria-hidden="true" />{:else}<Eye
											size={18}
											aria-hidden="true"
										/>{/if}
								</Button>
							</form>
							<form
								id="objective-delete-{objective.id}"
								method="POST"
								action="?/objective"
								use:enhance={enhanceAction}
							>
								<input type="hidden" name="mode" value="delete" />
								<input type="hidden" name="quest" value={questId} />
								<input type="hidden" name="objective" value={objective.id} />
								<Button type="submit" variant="icon" aria-label="Delete objective" title="Delete objective">
									<Trash2 size={18} aria-hidden="true" />
								</Button>
							</form>
							{#if editingId === objective.id}
								<form class="edit-form" method="POST" action="?/objective" use:enhance={enhanceEdit}>
									<input type="hidden" name="mode" value="text" />
									<input type="hidden" name="quest" value={questId} />
									<input type="hidden" name="objective" value={objective.id} />
									<input
										class="edit-text"
										name="text"
										value={editText}
										aria-label="Objective text"
										{@attach focus}
										oninput={(event) => (editText = event.currentTarget.value)}
										onchange={(event) => {
											event.currentTarget.form?.requestSubmit();
										}}
										onkeydown={(event) => {
											if (event.key === 'Enter') {
												event.preventDefault();
												event.currentTarget.form?.requestSubmit();
											}
											if (event.key === 'Escape') cancelEdit();
											if (event.key === 'Tab' && !event.shiftKey) {
												event.currentTarget.form?.requestSubmit();
											}
										}}
									/>
								</form>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="muted empty-objectives">No objectives yet.</p>
	{/if}
	{#if isDM}
		<span id="objective-reorder-help-{questId}" class="sr-only">
			Use Alt plus an arrow key to move this objective.
		</span>
		<form
			class="sr-only"
			method="POST"
			action="?/objectiveOrder"
			use:enhance={enhanceAction}
			bind:this={orderForm}
		>
			<input type="hidden" name="quest" value={questId} />
			<input bind:this={orderInput} type="hidden" name="ids" value="" />
		</form>
	{/if}
	{#if isDM}
		<form class="add-objective" method="POST" action="?/objective" use:enhance={enhanceAction}>
			<input type="hidden" name="mode" value="create" />
			<input type="hidden" name="quest" value={questId} />
			<input
				type="hidden"
				name="sort_order"
				value={Math.max(-1, ...objectives.map((objective) => objective.sort_order)) + 1}
			/>
			<input
				bind:this={addInput}
				id="new-objective-{questId}"
				name="text"
				placeholder="Add objective"
				aria-label="Add objective"
				required
				onkeydown={(event) => {
					if (event.key === 'Enter') {
						event.preventDefault();
						addObjective();
					}
				}}
			/>
		</form>
	{/if}
</div>

<style>
	.list-heading {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-2);
	}
	h3 {
		margin: 0;
		font-size: var(--text-base);
	}
	.progress {
		color: var(--ink-muted);
		font-size: var(--text-sm);
		font-variant-numeric: tabular-nums;
	}
	ul {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		border-radius: var(--radius-sm);
		padding: var(--space-2);
	}
	li.hidden {
		border: 1px dashed var(--line-strong);
	}
	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--tap);
	}
	.done-row {
		min-width: 0;
	}
	.done-form {
		flex: 1;
		min-width: 0;
	}
	.edit-form {
		flex: 1;
		margin-inline-start: var(--space-5);
	}
	.edit-trigger {
		min-width: 0;
		background: transparent;
		text-align: start;
		overflow-wrap: anywhere;
	}
	.edit-text {
		flex: 1;
		min-width: 0;
	}
	.row-actions {
		display: flex;
		gap: var(--space-1);
	}
	.mobile-menu {
		display: none;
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
	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}
	li > form:first-child {
		flex: 1;
		min-width: 0;
	}
	.add-objective {
		margin-top: var(--space-2);
	}
	input[type='checkbox'] {
		width: 1.125rem;
		min-width: 1.125rem;
		min-height: 1.125rem;
		margin: 0;
	}
	input:disabled {
		cursor: not-allowed;
	}
	.completed {
		color: var(--ink-muted);
		text-decoration: line-through;
	}
	.empty-objectives {
		margin: 0;
		font-size: var(--text-sm);
	}
	.permission-note {
		margin: 0 0 var(--space-2);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	@media (max-width: 600px) {
		.row-actions > form:not(.edit-form) {
			display: none;
		}
		.mobile-menu {
			display: block;
		}
		.row-actions .drag-handle {
			min-width: var(--tap);
		}
	}
</style>
