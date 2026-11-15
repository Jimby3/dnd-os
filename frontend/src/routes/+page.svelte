<script lang="ts">
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
</script>

<svelte:head><title>My campaigns · dnd-os</title></svelte:head>
<div class="heading">
	<h1>My campaigns</h1>
	<Button href="/characters" variant="secondary">Character sheets</Button>
</div>
{#if data.error}
	<Alert>{data.error}</Alert>
{:else if data.campaigns.length}
	<ul class="campaign-grid">
		{#each data.campaigns as item (item.campaign.id)}
			<li>
				<h2><a href={`/campaigns/${item.campaign.id}`}>{item.campaign.name}</a></h2>
				<Badge>{item.role === 'dm' ? 'DM' : 'Player'}</Badge>
			</li>
		{/each}
	</ul>
{:else}
	<div class="empty">
		<h2>No campaigns yet</h2>
		<p>Ask your Dungeon Master for an invite link. The campaign shows here after you join.</p>
	</div>
{/if}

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
	.campaign-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 17rem), 1fr));
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* The whole tile is the campaign link. */
	.campaign-grid li {
		position: relative;
		display: grid;
		align-content: space-between;
		gap: var(--space-4);
		min-height: 8rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		background: var(--surface);
	}
	.campaign-grid h2 {
		margin: 0;
	}
	.campaign-grid a {
		text-decoration: none;
	}
	.campaign-grid a::after {
		position: absolute;
		inset: 0;
		border-radius: var(--radius-lg);
		content: '';
	}
	.campaign-grid a:focus-visible {
		box-shadow: none;
	}
	.campaign-grid li:has(a:focus-visible) {
		box-shadow: var(--focus);
	}
	@media (hover: hover) {
		.campaign-grid li:hover {
			border-color: var(--line-strong);
			background: var(--control);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.campaign-grid li {
			transition:
				background-color var(--motion) ease-out,
				border-color var(--motion) ease-out;
		}
	}
	.empty {
		max-width: 32rem;
		border-top: 1px solid var(--line);
		padding-top: var(--space-4);
	}
	.empty h2 {
		margin-bottom: var(--space-2);
		font-size: var(--text-lg);
	}
	.empty p {
		margin: 0;
		color: var(--ink-muted);
	}
</style>
