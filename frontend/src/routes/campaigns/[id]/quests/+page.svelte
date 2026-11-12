<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Quests · dnd-os</title></svelte:head>
<main>
	<p><a href="/campaigns/{data.campaignId}">Back to campaign</a></p>
	<h1>Quest board</h1>
	{#if data.error}<p role="alert">{data.error}</p>{/if}
	{#if form?.error}<p role="alert">{form.error}</p>{/if}
	{#if data.isDM}
		<form method="POST" action="?/create">
			<label>Title <input name="title" required /></label><label
				>Description <textarea name="description"></textarea></label
			><Button type="submit">Create quest</Button>
		</form>
		<form method="POST" action="?/order">
			<label
				>Quest IDs in order, comma separated <input
					name="ids"
					value={data.quests.map((q: { id: string }) => q.id).join(',')}
				/></label
			><Button type="submit">Reorder quests</Button>
		</form>
	{/if}
	{#each data.quests as quest (quest.id)}
		<section>
			<h2>{quest.title} {quest.hidden ? '(hidden)' : ''}</h2>
			<p>{quest.description}</p>
			<form method="POST" action="?/update">
				<input type="hidden" name="id" value={quest.id} /><input
					type="hidden"
					name="field"
					value="status"
				/><label
					>Status <select name="value" value={quest.status}
						><option>active</option><option>completed</option><option>failed</option></select
					></label
				><Button type="submit">Update status</Button>
			</form>
			{#if data.isDM}
				<form method="POST" action="?/update">
					<input type="hidden" name="id" value={quest.id} /><input
						type="hidden"
						name="field"
						value="title"
					/><label>Title <input name="value" value={quest.title} required /></label><Button type="submit"
						>Rename</Button
					>
				</form>
				<form method="POST" action="?/update">
					<input type="hidden" name="id" value={quest.id} /><input
						type="hidden"
						name="field"
						value="description"
					/><label>Description <textarea name="value">{quest.description}</textarea></label><Button
						type="submit">Save description</Button
					>
				</form>
				<form method="POST" action="?/update">
					<input type="hidden" name="id" value={quest.id} /><input
						type="hidden"
						name="field"
						value="hidden"
					/><input type="hidden" name="value" value={quest.hidden ? 'false' : 'true'} /><Button type="submit"
						>{quest.hidden ? 'Reveal quest' : 'Hide quest'}</Button
					>
				</form>
				<form
					method="POST"
					action="?/delete"
					onsubmit={(event) => !confirm('Delete this quest and its objectives?') && event.preventDefault()}
				>
					<input type="hidden" name="id" value={quest.id} /><Button type="submit">Delete quest</Button>
				</form>
			{/if}
			<h3>Objectives</h3>
			<ul>
				{#each quest.objectives as objective (objective.id)}<li>
						<form method="POST" action="?/objective">
							<input type="hidden" name="mode" value="done" /><input
								type="hidden"
								name="quest"
								value={quest.id}
							/><input type="hidden" name="objective" value={objective.id} /><label
								><input
									type="checkbox"
									name="done"
									checked={objective.done}
									onchange={(event) => event.currentTarget.form?.requestSubmit()}
								/>
								{objective.text}</label
							>
						</form>
						{#if data.isDM}<form method="POST" action="?/objective">
								<input type="hidden" name="mode" value="text" /><input
									type="hidden"
									name="quest"
									value={quest.id}
								/><input type="hidden" name="objective" value={objective.id} /><label
									>Edit objective <input name="text" value={objective.text} required /></label
								><Button type="submit">Save objective</Button>
							</form>
							<form method="POST" action="?/objective">
								<input type="hidden" name="quest" value={quest.id} /><input
									type="hidden"
									name="objective"
									value={objective.id}
								/><input type="hidden" name="mode" value="hidden" /><input
									type="hidden"
									name="hidden"
									value={objective.hidden ? 'false' : 'true'}
								/><Button type="submit">{objective.hidden ? 'Reveal objective' : 'Hide objective'}</Button>
							</form>
							<form method="POST" action="?/objective">
								<input type="hidden" name="mode" value="delete" /><input
									type="hidden"
									name="quest"
									value={quest.id}
								/><input type="hidden" name="objective" value={objective.id} /><Button type="submit"
									>Delete objective</Button
								>
							</form>{/if}
					</li>{/each}
			</ul>
			{#if data.isDM}<form method="POST" action="?/objective">
					<input type="hidden" name="mode" value="create" /><input
						type="hidden"
						name="quest"
						value={quest.id}
					/><label>New objective <input name="text" required /></label><Button type="submit"
						>Add objective</Button
					>
				</form>{/if}
			{#if data.isDM}<form method="POST" action="?/objectiveOrder">
					<input type="hidden" name="quest" value={quest.id} /><label
						>Objective IDs in order, comma separated <input
							name="ids"
							value={quest.objectives.map((o: { id: string }) => o.id).join(',')}
						/></label
					><Button type="submit">Reorder objectives</Button>
				</form>{/if}
		</section>
	{/each}
</main>
