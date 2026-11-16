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
		breadcrumb?: { href?: string; label: string }[];
		controls: import('svelte').Snippet;
		children: import('svelte').Snippet;
	} = $props();
	let menu: HTMLDetailsElement;
</script>

<header class="topbar">
	<a class="brand" href="/">dnd-os</a>
	<!-- Close the menu when focus leaves it, for example when a menu item opens a dialog. -->
	<details
		bind:this={menu}
		onfocusout={(event) => {
			if (!menu.contains(event.relatedTarget as Node | null)) menu.open = false;
		}}
	>
		<summary><span>{user.display_name}</span><ChevronDown size={16} aria-hidden="true" /></summary>
		<div class="menu">
			{@render controls()}
			<form method="POST" action="/logout"><Button variant="ghost" type="submit">Log out</Button></form>
		</div>
	</details>
</header>
{#if breadcrumb?.length}<nav aria-label="Breadcrumb" class="breadcrumbs">
		<a href="/">My campaigns</a>
		{#each breadcrumb as crumb (crumb.href ?? 'current')}<span aria-hidden="true">/</span>{#if crumb.href}<a
					href={crumb.href}>{crumb.label}</a
				>{:else}<span aria-current="page">{crumb.label}</span>{/if}{/each}
	</nav>{/if}
<main class="page-content">{@render children()}</main>

<style>
	.topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		min-height: 3.5rem;
		border-bottom: 1px solid var(--line);
		padding: var(--space-1) max(var(--space-3), calc((100vw - var(--page-width)) / 2));
		background: var(--surface);
	}
	.brand {
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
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
		min-height: var(--control-height);
		border-radius: var(--radius-md);
		padding: 0 var(--space-2) 0 var(--space-3);
		color: var(--ink);
		font-size: var(--text-sm);
		font-weight: var(--weight-medium);
		list-style: none;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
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
	/* Padding plus the button radius equals the menu radius. */
	.menu {
		position: absolute;
		z-index: var(--z-popover);
		top: calc(100% + var(--space-2));
		right: 0;
		display: grid;
		gap: var(--space-1);
		min-width: 12rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-1);
		background: var(--surface);
		box-shadow: var(--shadow-modal);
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
		flex-wrap: wrap;
		gap: var(--space-2);
		width: min(100% - 2 * var(--space-3), var(--page-width));
		margin: var(--space-4) auto 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.breadcrumbs a {
		color: var(--ink-muted);
	}
	.breadcrumbs [aria-current] {
		color: var(--ink);
	}
	.page-content {
		width: min(100% - 2 * var(--space-3), var(--page-width));
		margin: var(--space-5) auto var(--space-6);
	}
	@media (max-width: 500px) {
		.page-content {
			margin-top: var(--space-4);
		}
		summary {
			max-width: 9rem;
		}
	}
</style>
