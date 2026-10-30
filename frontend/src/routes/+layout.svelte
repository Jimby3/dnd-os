<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import PageShell from '#lib/ui/PageShell.svelte';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let user = $derived(page.data.user);
	let campaign = $derived(page.data.campaign);
	let path = $derived(page.url.pathname);
	let plain = $derived(path === '/login' || path.startsWith('/invite/') || path.endsWith('/table'));
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if user && !plain}
	<PageShell {user} breadcrumb={campaign?.name}>
		{@render children()}
	</PageShell>
{:else}
	{@render children()}
{/if}
