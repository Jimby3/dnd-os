<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { ChevronDown } from '@lucide/svelte';
	let {
		user,
		breadcrumb,
		controls,
		children
	}: {
		user: { display_name: string };
		breadcrumb?: string;
		controls: import('svelte').Snippet;
		children: import('svelte').Snippet;
	} = $props();
</script>

<header class="topbar">
	<a class="brand" href="/">dnd-os</a>
	<details>
		<summary><span>{user.display_name}</span><ChevronDown size={16} aria-hidden="true" /></summary>
		<div class="menu">
			<span>{user.display_name}</span>
			{@render controls()}
			<form method="POST" action="/logout"><Button variant="secondary" type="submit">Log out</Button></form>
		</div>
	</details>
</header>
<nav aria-label="Breadcrumb" class="breadcrumbs">
	<a href="/">My campaigns</a>
	{#if breadcrumb}<span aria-hidden="true">/</span><span aria-current="page">{breadcrumb}</span>{/if}
</nav>
<main class="page-content">{@render children()}</main>

<style>
	.topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		min-height: 3.5rem;
		border-bottom: 1px solid var(--line);
		padding: var(--space-1) max(1rem, calc((100vw - 68rem) / 2));
		background: var(--surface);
	}
	.brand {
		color: var(--ink);
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
		letter-spacing: -0.01em;
		text-decoration: none;
	}
	details {
		position: relative;
	}
	summary {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 12rem;
		border-radius: var(--radius-md);
		padding: var(--space-1) var(--space-2);
		color: var(--ink);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary > span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	summary > :global(svg) {
		flex: none;
		color: var(--ink-muted);
	}
	@media (prefers-reduced-motion: no-preference) {
		summary > :global(svg) {
			transition: transform var(--motion) ease-out;
		}
	}
	details[open] > summary > :global(svg) {
		transform: rotate(180deg);
	}
	details[open] > summary {
		background: var(--control);
	}
	@media (hover: hover) {
		summary:hover {
			background: var(--control);
		}
	}
	.menu {
		position: absolute;
		z-index: var(--z-popover);
		top: calc(100% + 0.65rem);
		right: 0;
		display: grid;
		gap: 0.6rem;
		min-width: 12rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-2);
		background: var(--surface);
		box-shadow: var(--shadow-modal);
	}
	.menu > span {
		padding: 0 var(--space-1);
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.menu :global(.button) {
		justify-content: start;
		width: 100%;
	}
	.menu form {
		display: block;
	}
	.breadcrumbs {
		display: flex;
		gap: 0.65rem;
		width: min(100% - 2rem, 68rem);
		margin: 1rem auto;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.page-content {
		width: min(100% - 2rem, 68rem);
		margin: 2rem auto 5rem;
	}
	@media (max-width: 500px) {
		.page-content {
			margin-top: 1.25rem;
		}
		summary {
			max-width: 9rem;
		}
	}
</style>
