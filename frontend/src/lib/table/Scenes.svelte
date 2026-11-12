<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { onMount } from 'svelte';

	type Scene = { id: string; name: string; map_url?: string; active: boolean };
	let { campaignId }: { campaignId: string } = $props();
	let scenes = $state<Scene[]>([]);
	let loading = $state(true);
	let busy = $state(false);
	let error = $state('');
	let newName = $state('');
	let renamingId = $state<string | null>(null);
	let renameValue = $state('');
	let deletingId = $state<string | null>(null);
	const base = $derived(`/api/campaigns/${campaignId}/scenes`);

	async function refresh() {
		const response = await fetch(base);
		const result = await response.json().catch(() => ({}));
		if (!response.ok) throw new Error(result.error ?? 'Scenes could not load.');
		scenes = result.scenes;
	}
	async function act(method: string, path: string, body?: object) {
		error = '';
		busy = true;
		try {
			const response = await fetch(base + path, {
				method,
				...(body ? { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {})
			});
			const result = await response.json().catch(() => ({}));
			if (!response.ok) throw new Error(result.error ?? 'The scene action failed.');
			await refresh();
			return true;
		} catch (err) {
			error = err instanceof Error ? err.message : 'The scene action failed.';
			return false;
		} finally {
			busy = false;
		}
	}
	async function create(event: SubmitEvent) {
		event.preventDefault();
		if (await act('POST', '', { name: newName })) newName = '';
	}
	async function rename(event: SubmitEvent, id: string) {
		event.preventDefault();
		if (await act('PATCH', `/${id}`, { name: renameValue })) renamingId = null;
	}
	async function remove(id: string) {
		if (await act('DELETE', `/${id}`)) deletingId = null;
	}
	onMount(() => {
		refresh()
			.catch((err) => (error = err.message))
			.finally(() => (loading = false));
	});
</script>

<section aria-label="Scenes">
	<h2>Scenes</h2>
	<form class="new" onsubmit={create}>
		<input
			aria-label="New scene name"
			bind:value={newName}
			maxlength="100"
			placeholder="New scene name"
			required
		/>
		<Button type="submit" disabled={busy}>New scene</Button>
	</form>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loading}<p role="status">Loading scenes…</p>
	{:else if scenes.length === 0}<p>No scenes yet. Name one above to start.</p>
	{:else}
		<ul>
			{#each scenes as scene (scene.id)}
				<li class={{ active: scene.active }}>
					{#if renamingId === scene.id}
						<form class="rename" onsubmit={(event) => rename(event, scene.id)}>
							<input aria-label="Scene name" bind:value={renameValue} maxlength="100" required />
							<Button type="submit" disabled={busy}>Save</Button>
							<Button variant="secondary" onclick={() => (renamingId = null)}>Cancel</Button>
						</form>
					{:else}
						<button
							class="card"
							type="button"
							disabled={busy || scene.active}
							aria-current={scene.active ? 'true' : undefined}
							onclick={() => act('POST', `/${scene.id}/switch`)}
						>
							{#if scene.map_url}<img src={scene.map_url} alt="" loading="lazy" />{:else}<span class="blank"
									>No map</span
								>{/if}
							<span class="name">{scene.name}</span>
							{#if scene.active}<span class="marker">Active</span>{/if}
						</button>
						<div class="actions">
							<Button
								size="sm"
								variant="secondary"
								onclick={() => {
									renamingId = scene.id;
									renameValue = scene.name;
									deletingId = null;
								}}>Rename</Button
							>
							{#if deletingId === scene.id}
								<Button variant="danger" disabled={busy} onclick={() => remove(scene.id)}>Delete scene</Button
								>
								<Button variant="secondary" onclick={() => (deletingId = null)}>Keep</Button>
							{:else}
								<Button
									size="sm"
									variant="secondary"
									disabled={scene.active}
									title={scene.active ? 'Switch to another scene to delete this one.' : undefined}
									onclick={() => (deletingId = scene.id)}>Delete</Button
								>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	section {
		display: grid;
		align-content: start;
		gap: var(--space-2);
		width: min(20rem, 100%);
		padding: var(--space-2);
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--paper-raised);
		box-shadow: var(--shadow);
		max-height: 100%;
		min-height: 0;
		overflow: auto;
		pointer-events: auto;
	}
	h2 {
		margin: 0;
		font-size: var(--text-lg);
	}
	p {
		margin: 0;
	}
	.error {
		color: var(--danger);
	}
	ul {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-1);
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
	}
	li.active {
		border-color: var(--accent);
		box-shadow: var(--focus);
	}
	.card {
		display: grid;
		grid-template-columns: 4.5rem 1fr auto;
		gap: var(--space-2);
		align-items: center;
		min-height: 2.75rem;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--ink);
		text-align: start;
		cursor: pointer;
	}
	.card:disabled {
		cursor: default;
		opacity: 1;
	}
	.card:hover:not(:disabled) {
		background: var(--paper-deep);
	}
	img,
	.blank {
		width: 4.5rem;
		height: 3.25rem;
		border-radius: var(--radius-sm);
		object-fit: cover;
		background: var(--paper-deep);
	}
	.blank {
		display: grid;
		place-items: center;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.name {
		overflow-wrap: anywhere;
	}
	.marker {
		padding: 0 var(--space-1);
		border-radius: var(--radius-sm);
		background: var(--accent);
		color: var(--on-accent);
		font-size: var(--text-sm);
	}
	.actions,
	.rename,
	.new {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		align-items: center;
	}
	input {
		flex: 1 1 8rem;
		min-width: 0;
		min-height: 2.75rem;
		padding: var(--space-1);
		border: 1px solid var(--line-strong);
		border-radius: var(--radius-sm);
		background: var(--paper);
		color: var(--ink);
	}
</style>
