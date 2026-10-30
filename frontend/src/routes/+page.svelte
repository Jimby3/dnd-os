<script lang="ts">import type { PageProps } from './$types'; let { data }: PageProps = $props();</script>
<svelte:head><title>My campaigns · dnd-os</title></svelte:head>
<h1>My campaigns</h1>
<p>Signed in as {data.user?.display_name} ({data.user?.email})</p>
<form method="POST" action="/logout"><button>Log out</button></form>
{#if data.error}<p role="alert">{data.error}</p>{/if}
{#if data.campaigns.length}<ul>{#each data.campaigns as item}<li><a href={`/campaigns/${item.campaign.id}`}>{item.campaign.name}</a> · {item.role}</li>{/each}</ul>{:else}<p>You have no campaigns.</p>{/if}
