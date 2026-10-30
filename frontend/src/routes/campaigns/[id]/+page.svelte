<script lang="ts">import { enhance } from '$app/forms'; import type { PageProps } from './$types'; let { data, form }: PageProps = $props();</script>
<svelte:head><title>{data.campaign?.name ?? 'Campaign'} · dnd-os</title></svelte:head>
{#if data.error}<p role="alert">{data.error}</p>{:else}
<h1>{data.campaign.name}</h1>
<p><a href={`/campaigns/${data.campaign.id}/table`}>Open table</a></p>
<h2>Members</h2><ul>{#each data.members as member}<li>{member.display_name} ({member.email}) · {member.role}</li>{/each}</ul>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if data.isOwner}
<form method="POST" action="?/invite" use:enhance>
	<label>Invite role <select name="role"><option value="player">Player</option><option value="dm">DM</option></select></label>
	<button>Create invite</button>
</form>
{#if form?.inviteURL}<p>Invite link: <a href={form.inviteURL}>{form.inviteURL}</a></p><button type="button" onclick={() => navigator.clipboard.writeText(form.inviteURL)}>Copy link</button>{/if}
{/if}
{/if}
<a href="/">My campaigns</a>
