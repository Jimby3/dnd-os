<script lang="ts">import { enhance } from '$app/forms'; import type { PageProps } from './$types'; let { form }: PageProps = $props();</script>
<svelte:head><title>Log in · dnd-os</title></svelte:head>
<h1>Log in</h1>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
<form method="POST" use:enhance>
	<label>Email <input type="email" name="email" autocomplete="username" required value={form?.email ?? ''} /></label>
	<label>Password <input type="password" name="password" autocomplete="current-password" required /></label>
	<button>Log in</button>
</form>
