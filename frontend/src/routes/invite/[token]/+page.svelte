<script lang="ts">import { enhance } from '$app/forms'; import type { PageProps } from './$types'; let { data, form }: PageProps = $props();</script>
<svelte:head><title>Campaign invite · dnd-os</title></svelte:head>
{#if data.error}<h1>{data.error}</h1>{:else}
<h1>Join {data.invite.campaign_name}</h1><p>Role: {data.invite.role}</p>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
<h2>Create an account</h2>
<form method="POST" action="?/register" use:enhance>
	<label>Email <input type="email" name="email" autocomplete="username" required /></label>
	<label>Display name <input name="name" autocomplete="name" required /></label>
	<label>Password <input type="password" name="password" autocomplete="new-password" minlength="8" maxlength="72" required /></label>
	<button>Create account and join</button>
</form>
<h2>Log in and join</h2>
<form method="POST" action="?/join" use:enhance>
	<label>Email <input type="email" name="email" autocomplete="username" required /></label>
	<label>Password <input type="password" name="password" autocomplete="current-password" required /></label>
	<button>Log in and join</button>
</form>
{/if}
