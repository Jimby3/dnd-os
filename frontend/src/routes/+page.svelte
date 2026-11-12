<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
</script>

<svelte:head><title>My campaigns · dnd-os</title></svelte:head>
<p><a href="/characters">My character sheets</a></p>
<div class="heading">
	<div>
		<p class="eyebrow">Your adventures</p>
		<h1>My campaigns</h1>
	</div>
	<span class="count">{data.campaigns.length} {data.campaigns.length === 1 ? 'campaign' : 'campaigns'}</span>
</div>
{#if data.error}
	<Alert>{data.error}</Alert>
{:else if data.campaigns.length}
	<div class="campaign-grid">
		{#each data.campaigns as item (item.campaign.id)}
			<Card
				><a class="campaign-link" href={`/campaigns/${item.campaign.id}`}
					><h2>{item.campaign.name}</h2>
					<span>View campaign <span aria-hidden="true">→</span></span></a
				><Badge>{item.role === 'dm' ? 'DM' : 'Player'}</Badge></Card
			>
		{/each}
	</div>
{:else}
	<Card
		><div class="empty">
			<span aria-hidden="true" class="mark">✦</span>
			<h2>No campaigns yet</h2>
			<p>Accept an invite from your Dungeon Master to join your first campaign.</p>
		</div></Card
	>
{/if}

<style>
	.heading {
		display: flex;
		align-items: end;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-4);
	}
	.eyebrow {
		margin-bottom: 0.2rem;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.count {
		margin-bottom: 0.45rem;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.campaign-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 17rem), 1fr));
		gap: var(--space-3);
	}
	.campaign-grid :global(.card) {
		display: grid;
		align-content: space-between;
		gap: var(--space-4);
		min-height: 11rem;
	}
	.campaign-link {
		color: var(--ink);
		text-decoration: none;
	}
	.campaign-link h2 {
		margin-bottom: 0.5rem;
	}
	.campaign-link > span {
		color: var(--accent);
	}
	.empty {
		padding: var(--space-4) 0;
		text-align: center;
	}
	.empty p {
		max-width: 28rem;
		margin: 0 auto;
		color: var(--ink-muted);
	}
	.mark {
		display: block;
		margin-bottom: 0.5rem;
		color: var(--accent);
		font-size: 1.5rem;
	}
	@media (max-width: 500px) {
		.heading {
			align-items: start;
			flex-direction: column;
			gap: 0;
		}
	}
</style>
