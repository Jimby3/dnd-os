<script lang="ts">
	import CampaignNav from '#lib/campaign/CampaignNav.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Quests · dnd-os</title></svelte:head>

{#if data.campaignId}<CampaignNav campaignId={data.campaignId} current="quests" isDM={data.isDM} />{/if}
<div class="heading">
	<h1>Quest board</h1>
	{#if data.campaignId}<Button href="/campaigns/{data.campaignId}" variant="secondary"
			>Back to campaign</Button
		>{/if}
</div>
{#if data.error}<div class="alert"><Alert>{data.error}</Alert></div>{/if}
{#if form?.error}<div class="alert"><Alert>{form.error}</Alert></div>{/if}
{#if data.isDM}
	<div class="dm-tools">
		<Card>
			<h2>Add a quest</h2>
			<form method="POST" action="?/create">
				<Field label="Title" forId="new-quest-title"
					><input id="new-quest-title" name="title" required /></Field
				>
				<Field label="Description" forId="new-quest-description"
					><textarea id="new-quest-description" name="description"></textarea></Field
				>
				<Button type="submit">Create quest</Button>
			</form>
		</Card>
		{#if data.quests.length > 1}
			<details class="reorder">
				<summary>Reorder quests</summary>
				<form method="POST" action="?/order">
					<Field label="Quest IDs in order, comma separated" forId="quest-order"
						><input
							id="quest-order"
							name="ids"
							value={data.quests.map((q: { id: string }) => q.id).join(',')}
						/></Field
					>
					<Button type="submit" variant="secondary">Reorder quests</Button>
				</form>
			</details>
		{/if}
	</div>
{/if}
{#if !data.quests.length && !data.error}
	<p class="muted empty">
		{data.isDM
			? 'Quests you add appear here. Use the form above to add the first one.'
			: 'The DM has not shared any quests yet.'}
	</p>
{/if}
<div class="quests">
	{#each data.quests as quest (quest.id)}
		<Card>
			<div class="quest-title">
				<h2>{quest.title}</h2>
				<Badge>{quest.status}</Badge>
				{#if quest.hidden}<Badge>Hidden from players</Badge>{/if}
			</div>
			{#if quest.description}<p>{quest.description}</p>{/if}
			<form class="inline" method="POST" action="?/update">
				<input type="hidden" name="id" value={quest.id} />
				<input type="hidden" name="field" value="status" />
				<Field label="Status" forId="status-{quest.id}"
					><select id="status-{quest.id}" name="value" value={quest.status}
						><option value="active">active</option><option value="completed">completed</option><option
							value="failed">failed</option
						></select
					></Field
				>
				<Button type="submit" variant="secondary">Update status</Button>
			</form>
			<h3>Objectives</h3>
			{#if quest.objectives.length}
				<ul class="rows">
					{#each quest.objectives as objective (objective.id)}<li>
							<form method="POST" action="?/objective">
								<input type="hidden" name="mode" value="done" />
								<input type="hidden" name="quest" value={quest.id} />
								<input type="hidden" name="objective" value={objective.id} />
								<label class="check"
									><input
										type="checkbox"
										name="done"
										checked={objective.done}
										onchange={(event) => event.currentTarget.form?.requestSubmit()}
									/>
									<span>{objective.text}</span>
									{#if objective.hidden}<Badge>Hidden</Badge>{/if}</label
								>
							</form>
							{#if data.isDM}
								<details class="edit">
									<summary>Edit objective</summary>
									<form class="inline" method="POST" action="?/objective">
										<input type="hidden" name="mode" value="text" />
										<input type="hidden" name="quest" value={quest.id} />
										<input type="hidden" name="objective" value={objective.id} />
										<Field label="Edit objective" forId="objective-{objective.id}"
											><input
												id="objective-{objective.id}"
												name="text"
												value={objective.text}
												required
											/></Field
										>
										<Button type="submit" variant="secondary">Save objective</Button>
									</form>
									<div class="button-row">
										<form method="POST" action="?/objective">
											<input type="hidden" name="quest" value={quest.id} />
											<input type="hidden" name="objective" value={objective.id} />
											<input type="hidden" name="mode" value="hidden" />
											<input type="hidden" name="hidden" value={objective.hidden ? 'false' : 'true'} />
											<Button type="submit" variant="secondary"
												>{objective.hidden ? 'Reveal objective' : 'Hide objective'}</Button
											>
										</form>
										<form method="POST" action="?/objective">
											<input type="hidden" name="mode" value="delete" />
											<input type="hidden" name="quest" value={quest.id} />
											<input type="hidden" name="objective" value={objective.id} />
											<Button type="submit" variant="danger">Delete objective</Button>
										</form>
									</div>
								</details>
							{/if}
						</li>{/each}
				</ul>
			{:else}
				<p class="muted small">No objectives yet.</p>
			{/if}
			{#if data.isDM}
				<form class="inline" method="POST" action="?/objective">
					<input type="hidden" name="mode" value="create" />
					<input type="hidden" name="quest" value={quest.id} />
					<Field label="New objective" forId="new-objective-{quest.id}"
						><input id="new-objective-{quest.id}" name="text" required /></Field
					>
					<Button type="submit" variant="secondary">Add objective</Button>
				</form>
				<details class="edit">
					<summary>Reorder objectives</summary>
					<form class="inline" method="POST" action="?/objectiveOrder">
						<input type="hidden" name="quest" value={quest.id} />
						<Field label="Objective IDs in order, comma separated" forId="objective-order-{quest.id}"
							><input
								id="objective-order-{quest.id}"
								name="ids"
								value={quest.objectives.map((o: { id: string }) => o.id).join(',')}
							/></Field
						>
						<Button type="submit" variant="secondary">Reorder objectives</Button>
					</form>
				</details>
				<details class="edit">
					<summary>Edit quest</summary>
					<form class="inline" method="POST" action="?/update">
						<input type="hidden" name="id" value={quest.id} />
						<input type="hidden" name="field" value="title" />
						<Field label="Title" forId="title-{quest.id}"
							><input id="title-{quest.id}" name="value" value={quest.title} required /></Field
						>
						<Button type="submit" variant="secondary">Rename</Button>
					</form>
					<form method="POST" action="?/update">
						<input type="hidden" name="id" value={quest.id} />
						<input type="hidden" name="field" value="description" />
						<Field label="Description" forId="description-{quest.id}"
							><textarea id="description-{quest.id}" name="value">{quest.description}</textarea></Field
						>
						<Button type="submit" variant="secondary">Save description</Button>
					</form>
					<div class="button-row">
						<form method="POST" action="?/update">
							<input type="hidden" name="id" value={quest.id} />
							<input type="hidden" name="field" value="hidden" />
							<input type="hidden" name="value" value={quest.hidden ? 'false' : 'true'} />
							<Button type="submit" variant="secondary">{quest.hidden ? 'Reveal quest' : 'Hide quest'}</Button
							>
						</form>
						<form
							method="POST"
							action="?/delete"
							onsubmit={(event) =>
								!confirm('Delete this quest and its objectives?') && event.preventDefault()}
						>
							<input type="hidden" name="id" value={quest.id} />
							<Button type="submit" variant="danger">Delete quest</Button>
						</form>
					</div>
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
	.quests {
		display: grid;
		gap: var(--space-4);
		margin-bottom: var(--space-4);
	}
	.quests {
		max-inline-size: 44rem;
	}
	.dm-tools {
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
	.quest-title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-2);
	}
	.quest-title h2 {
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
	.small + form,
	details + details {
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
	.rows details {
		margin-top: 0;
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
	.edit > :global(form),
	.edit > .button-row,
	.reorder > :global(form) {
		margin-top: var(--space-2);
	}
	.button-row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-top: var(--space-3);
	}
	@media (max-width: 600px) {
		.inline {
			grid-template-columns: 1fr;
			align-items: stretch;
		}
	}
</style>
