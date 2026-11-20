<script lang="ts">
	import Badge from '#lib/ui/Badge.svelte';
	import { initials } from './initials.ts';
	import type { Sheet } from './sheet.svelte.ts';

	let { sheet, campaign, muted = false }: { sheet: Sheet; campaign?: string; muted?: boolean } = $props();
	let d = $derived(sheet.data);
	let line = $derived(`Level ${d.level}${d.classes ? ` · ${d.classes}` : ''}`);
</script>

<a class={['card', muted && 'muted']} href="/characters/{sheet.id}">
	<span class="crest" aria-hidden="true">{initials(d.name) || '?'}</span>
	<span class="text">
		<strong>{d.name}</strong>
		<span class="line">{line}</span>
		{#if d.species}<span class="line">{d.species}</span>{/if}
		<Badge>{campaign ?? 'Not in a campaign'}</Badge>
	</span>
</a>

<style>
	.card {
		display: flex;
		gap: var(--space-3);
		min-width: 0;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		background: var(--surface);
		color: var(--ink);
		text-decoration: none;
	}
	@media (hover: hover) {
		.card:hover {
			border-color: var(--line-strong);
		}
	}
	.card:focus-visible {
		outline: none;
		box-shadow: var(--focus);
	}
	.crest {
		display: grid;
		flex: none;
		place-items: center;
		width: 3rem;
		aspect-ratio: 1;
		border-radius: var(--radius-round);
		background: var(--control);
		font-weight: var(--weight-medium);
	}
	.text {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	strong {
		overflow-wrap: anywhere;
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
	}
	.line {
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.muted strong {
		color: var(--ink-muted);
	}
</style>
