<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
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
		<summary>{user.display_name}</summary>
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
		min-height: 4rem;
		border-bottom: 1px solid var(--line);
		padding: 0.55rem max(1rem, calc((100vw - 68rem) / 2));
		background: color-mix(in srgb, var(--paper-raised) 88%, transparent);
	}
	.brand {
		color: var(--ink);
		font-family: 'Cormorant Garamond', Georgia, serif;
		font-size: 1.55rem;
		font-weight: 600;
		text-decoration: none;
	}
	details {
		position: relative;
	}
	summary {
		max-width: 12rem;
		cursor: pointer;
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
		border-radius: var(--radius-md);
		padding: 0.8rem;
		background: var(--paper-raised);
		box-shadow: var(--shadow);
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
		.topbar {
			min-height: 3.5rem;
		}
		.page-content {
			margin-top: 1.25rem;
		}
		summary {
			max-width: 9rem;
		}
	}
</style>
