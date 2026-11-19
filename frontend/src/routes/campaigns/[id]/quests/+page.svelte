<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { enhance, type SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import SaveState from '#lib/ui/SaveState.svelte';
	import QuestCard, { type Quest } from '#lib/quests/QuestCard.svelte';
	import { moveToIndex } from '#lib/quests/reorder.ts';
	import { snapshot } from '#lib/quests/state.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	// The board owns quest state after the server render.
	// svelte-ignore state_referenced_locally
	let quests = $state.raw(data.quests as Quest[]);
	const activeQuests = $derived(quests.filter((quest) => quest.status === 'active'));
	const finishedQuests = $derived(quests.filter((quest) => quest.status !== 'active'));
	let saveStatus = $state<'idle' | 'saving' | 'saved' | 'error'>('idle');
	let retryForm: HTMLFormElement | null = null;
	// The failed submit's data. Retry resends it, because the reverted form holds the old value.
	let retryData: FormData | null = null;
	let pendingRetry: FormData | null = null;
	let creatingQuest = $state(false);
	let newTitle = $state('');
	let titleInput = $state<HTMLInputElement>();
	let questOrderForm = $state<HTMLFormElement>();
	let questOrderInput = $state<HTMLInputElement>();
	function retry() {
		pendingRetry = retryData;
		retryForm?.requestSubmit();
	}

	async function beginNewQuest() {
		creatingQuest = true;
		await tick();
		titleInput?.focus();
	}
	async function refreshQuests() {
		if (document.visibilityState !== 'visible') return;
		await invalidateAll();
		quests = data.quests as Quest[];
	}
	// Moves past the next quest in the same visible group, not a neighbour in the other group.
	function moveQuest(id: string, direction: -1 | 1) {
		const quest = quests.find((item) => item.id === id)!;
		const group = quest.status === 'active' ? activeQuests : finishedQuests;
		const neighbour = group[group.indexOf(quest) + direction];
		if (neighbour) moveQuestTo(id, quests.indexOf(neighbour));
	}
	function moveQuestTo(id: string, to: number) {
		const from = quests.findIndex((quest) => quest.id === id);
		const next = moveToIndex(quests, from, to);
		if (next === quests) return;
		quests = next;
		questOrderInput!.value = next.map((quest) => quest.id).join(',');
		questOrderForm?.requestSubmit();
	}

	const enhanceAction: SubmitFunction = ({ formData, formElement }) => {
		if (pendingRetry) {
			for (const key of [...formData.keys()]) formData.delete(key);
			for (const [key, value] of pendingRetry) formData.append(key, value);
			pendingRetry = null;
		}
		const revert = snapshot(quests);
		const questId = String(formData.get('id') ?? formData.get('quest') ?? '');
		const field = String(formData.get('field') ?? '');
		const mode = String(formData.get('mode') ?? '');
		saveStatus = 'saving';
		if (field === 'status') {
			const status = String(formData.get('value')) as Quest['status'];
			quests = quests.map((quest) => (quest.id === questId ? { ...quest, status } : quest));
		} else if (field === 'title' || field === 'description') {
			const value = String(formData.get('value'));
			quests = quests.map((quest) => (quest.id === questId ? { ...quest, [field]: value } : quest));
		} else if (field === 'hidden') {
			const hidden = formData.get('value') === 'true';
			quests = quests.map((quest) => (quest.id === questId ? { ...quest, hidden } : quest));
		} else if (mode === 'done') {
			const objectiveId = String(formData.get('objective'));
			const done = formData.get('done') === 'on';
			quests = quests.map((quest) =>
				quest.id === questId
					? {
							...quest,
							objectives: quest.objectives.map((objective) =>
								objective.id === objectiveId ? { ...objective, done } : objective
							)
						}
					: quest
			);
		} else if (mode === 'text' || mode === 'hidden') {
			const objectiveId = String(formData.get('objective'));
			const objectiveField = mode === 'text' ? 'text' : 'hidden';
			const value = mode === 'text' ? String(formData.get('text')) : formData.get('hidden') === 'true';
			quests = quests.map((quest) =>
				quest.id === questId
					? {
							...quest,
							objectives: quest.objectives.map((objective) =>
								objective.id === objectiveId ? { ...objective, [objectiveField]: value } : objective
							)
						}
					: quest
			);
		} else if (mode === 'delete') {
			const objectiveId = String(formData.get('objective'));
			quests = quests.map((quest) =>
				quest.id === questId
					? { ...quest, objectives: quest.objectives.filter((item) => item.id !== objectiveId) }
					: quest
			);
		} else if (formData.has('ids') && formData.has('quest')) {
			const order = String(formData.get('ids')).split(',');
			quests = quests.map((quest) =>
				quest.id === questId
					? { ...quest, objectives: order.map((id) => quest.objectives.find((item) => item.id === id)!) }
					: quest
			);
		} else if (formData.has('ids')) {
			const order = String(formData.get('ids')).split(',');
			quests = order.map((id) => quests.find((quest) => quest.id === id)!);
		}
		return async ({ result }) => {
			if (result.type === 'success') {
				const response = (result.data ?? {}) as {
					quest?: Quest;
					questId?: string;
					objective?: Quest['objectives'][number];
					deletedQuestId?: string;
					deletedObjectiveId?: string;
					questOrder?: string[];
					objectiveOrder?: string[];
				};
				if (response.quest) {
					const old = quests.find((quest) => quest.id === response.quest!.id);
					const next = { ...response.quest, objectives: old?.objectives ?? [] };
					quests = old ? quests.map((quest) => (quest.id === next.id ? next : quest)) : [next, ...quests];
					if (!old) {
						creatingQuest = false;
						newTitle = '';
						await tick();
						document.getElementById(`new-objective-${next.id}`)?.focus();
					}
				}
				if (response.objective && response.questId) {
					quests = quests.map((quest) => {
						if (quest.id !== response.questId) return quest;
						const exists = quest.objectives.some((item) => item.id === response.objective!.id);
						return {
							...quest,
							objectives: exists
								? quest.objectives.map((item) =>
										item.id === response.objective!.id ? response.objective! : item
									)
								: [...quest.objectives, response.objective!]
						};
					});
					if (mode === 'create') {
						const input = document.getElementById(`new-objective-${response.questId}`) as HTMLInputElement;
						input.value = '';
						input.focus();
					}
				}
				if (response.deletedQuestId) quests = quests.filter((quest) => quest.id !== response.deletedQuestId);
				if (response.deletedObjectiveId && response.questId)
					quests = quests.map((quest) =>
						quest.id === response.questId
							? {
									...quest,
									objectives: quest.objectives.filter((item) => item.id !== response.deletedObjectiveId)
								}
							: quest
					);
				if (response.questOrder)
					quests = response.questOrder.map((id) => quests.find((quest) => quest.id === id)!);
				if (response.objectiveOrder && questId)
					quests = quests.map((quest) =>
						quest.id === questId
							? {
									...quest,
									objectives: response.objectiveOrder!.map((id) =>
										quest.objectives.find((objective) => objective.id === id)!
									)
								}
							: quest
					);
				saveStatus = 'saved';
				retryForm = null;
				retryData = null;
			} else {
				quests = revert();
				saveStatus = 'error';
				retryForm = formElement;
				retryData = formData;
			}
		};
	};
</script>

<svelte:head><title>Quests · dnd-os</title></svelte:head>
<svelte:window onfocus={refreshQuests} />
<svelte:document onvisibilitychange={refreshQuests} />

<div class="board">
	<CampaignNav campaignId={data.campaignId} current="quests" isDM={data.isDM} />
	<header class="heading">
		<h1>Quests</h1>
		<div class="heading-actions">
			<SaveState state={saveStatus} onretry={retry} />
			{#if data.isDM}<Button onclick={beginNewQuest}>New quest</Button>{/if}
		</div>
	</header>
	{#if data.error}
		<Alert>Could not load quests. <a href="/campaigns/{data.campaignId}/quests">Retry</a></Alert>
	{/if}
	{#if data.isDM}
		<form
			class="sr-only"
			method="POST"
			action="?/order"
			use:enhance={enhanceAction}
			bind:this={questOrderForm}
		>
			<input bind:this={questOrderInput} type="hidden" name="ids" value="" />
		</form>
	{/if}
	{#if data.isDM && creatingQuest}
		<form class="new-quest" method="POST" action="?/create" use:enhance={enhanceAction}>
			<input type="hidden" name="hidden" value="true" />
			<input
				type="hidden"
				name="sort_order"
				value={Math.min(1, ...quests.map((quest) => quest.sort_order)) - 1}
			/>
			<label for="new-quest-title">Quest title</label>
			<input
				bind:this={titleInput}
				bind:value={newTitle}
				id="new-quest-title"
				name="title"
				required
				onkeydown={(event) => {
					if (event.key === 'Escape' && !newTitle.trim()) creatingQuest = false;
				}}
			/>
			<Button type="submit" class="sr-only">Create quest</Button>
		</form>
	{/if}
	{#if !quests.length && !data.error}
		<EmptyState>
			{#if data.isDM}
				<p>No quests yet. Add the party's first goal.</p>
			{:else}
				<p>No quests yet. Your DM will add them here.</p>
			{/if}
		</EmptyState>
	{:else}
		<div class="quests">
			{#each activeQuests as quest, index (quest.id)}
				<QuestCard
					first={index === 0}
					last={index === activeQuests.length - 1}
					{quest}
					isDM={data.isDM}
					canUpdateStatus={data.canUpdateStatus}
					position={quests.findIndex((item) => item.id === quest.id)}
					total={quests.length}
					onmove={(direction) => moveQuest(quest.id, direction)}
					ondrop={(index) => moveQuestTo(quest.id, index)}
					{enhanceAction}
				/>
			{/each}
		</div>
		{#if finishedQuests.length}
			<details class="finished">
				<summary>Finished ({finishedQuests.length})</summary>
				<div class="quests">
					{#each finishedQuests as quest, index (quest.id)}
						<QuestCard
							first={index === 0}
							last={index === finishedQuests.length - 1}
							{quest}
							isDM={data.isDM}
							canUpdateStatus={data.canUpdateStatus}
							position={quests.findIndex((item) => item.id === quest.id)}
							total={quests.length}
							onmove={(direction) => moveQuest(quest.id, direction)}
							ondrop={(index) => moveQuestTo(quest.id, index)}
							{enhanceAction}
						/>
					{/each}
				</div>
			</details>
		{/if}
	{/if}
</div>

<style>
	.board {
		max-width: 48rem;
		margin-inline: auto;
	}
	.heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	h1 {
		margin: 0;
	}
	.heading-actions {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.new-quest {
		margin-bottom: var(--space-4);
	}
	.new-quest label {
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
	}
	.quests {
		display: grid;
		gap: var(--space-3);
	}
	.finished {
		margin-top: var(--space-5);
	}
	.finished summary {
		width: fit-content;
		min-height: var(--tap);
		padding: var(--space-2) 0;
		color: var(--ink-muted);
		font-weight: var(--weight-medium);
	}
	.finished .quests {
		margin-top: var(--space-3);
	}
	@media (max-width: 600px) {
		.heading {
			align-items: stretch;
			flex-direction: column;
		}
		.heading-actions {
			align-items: stretch;
			flex-direction: column-reverse;
		}
		.heading-actions :global(.button) {
			width: 100%;
		}
	}
</style>
