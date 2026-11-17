<script lang="ts">
	import { page } from '$app/state';
	import Button from '#lib/ui/Button.svelte';
</script>

<svelte:head><title>Settings · dnd-os</title></svelte:head>

<div class="error-page">
	<h1>
		{page.status === 403
			? 'You cannot open settings'
			: page.status === 404
				? 'Settings not found'
				: 'Could not open settings'}
	</h1>
	<p class="muted">{page.error?.message}</p>
	<Button href="/campaigns/{page.params.id}">Back to overview</Button>
</div>

<style>
	.error-page {
		max-width: 36rem;
		margin: 10vh 0;
	}
</style>
