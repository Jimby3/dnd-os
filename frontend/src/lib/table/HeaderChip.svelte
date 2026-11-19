<script lang="ts">
	import { ArrowLeft, Ellipsis, MessageSquareText, ScrollText } from '@lucide/svelte';

	// The table header: back, campaign and scene, connection, and a small menu.
	let {
		campaign,
		scene = '',
		connected,
		started = true,
		sheetId = null
	}: {
		campaign: { id: string; name: string };
		scene?: string;
		connected: boolean;
		/** False until the first connection, so the label says Connecting, not Reconnecting. */
		started?: boolean;
		/** The viewer's own sheet in this campaign. It opens in a new tab so the table stays open. */
		sheetId?: string | null;
	} = $props();
	let menuOpen = $state(false);
	let menu = $state<HTMLElement>();
	let more = $state<HTMLButtonElement>();

	function closeMenu(restore: boolean) {
		menuOpen = false;
		if (restore) more?.focus();
	}
</script>

<svelte:document
	onpointerdown={(e) => {
		if (menuOpen && !menu?.contains(e.target as Node) && !more?.contains(e.target as Node)) closeMenu(false);
	}}
	onkeydown={(e) => {
		if (menuOpen && e.key === 'Escape') {
			e.stopPropagation();
			closeMenu(true);
		}
	}}
/>

<header class="chip">
	<a
		class="icon"
		href="/campaigns/{campaign.id}/"
		aria-label="Back to {campaign.name}"
		data-tip="Back to campaign"
		data-tip-side="bottom"><ArrowLeft size={18} aria-hidden="true" /></a
	>
	<div class="names">
		<span class="campaign">{campaign.name}</span>
		{#if scene}<span class="scene">{scene}</span>{/if}
	</div>
	{#if sheetId}<a
			class="icon"
			href="/characters/{sheetId}"
			target="_blank"
			aria-label="My sheet (opens in a new tab)"
			data-tip="My sheet"
			data-tip-side="bottom"><ScrollText size={18} aria-hidden="true" /></a
		>{/if}
	<span class={['status', { live: connected }]} role="status">
		<i class="dot" aria-hidden="true"></i>
		{#if connected}<span class="sr-only">Connected</span>{:else}{started
				? 'Reconnecting…'
				: 'Connecting…'}{/if}
	</span>
	<div class="more">
		<button
			bind:this={more}
			type="button"
			class="icon"
			aria-label="More"
			aria-haspopup="menu"
			aria-expanded={menuOpen}
			aria-controls="table-menu"
			data-tip="More"
			onclick={() => (menuOpen = !menuOpen)}><Ellipsis size={18} aria-hidden="true" /></button
		>
		{#if menuOpen}
			<div id="table-menu" class="menu" role="menu" aria-label="More" bind:this={menu}>
				<button
					type="button"
					role="menuitem"
					{@attach (el) => el.focus()}
					onclick={() => {
						closeMenu(true);
						window.dispatchEvent(new Event('table-feedback'));
					}}><MessageSquareText size={16} aria-hidden="true" />Send feedback</button
				>
			</div>
		{/if}
	</div>
</header>

<style>
	.chip {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		max-width: min(24rem, 100%);
		min-height: calc(var(--table-control-size) + 2 * var(--space-1));
		padding: var(--space-1);
		padding-inline-end: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
	}
	.icon {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--table-control-size);
		height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	.icon[aria-expanded='true'] {
		background: var(--table-control);
		color: var(--table-ink);
	}
	@media (hover: hover) {
		.icon:hover {
			background: var(--table-control);
			color: var(--table-ink);
		}
	}
	.names {
		display: grid;
		min-width: 0;
		padding-inline: var(--space-1);
		line-height: 1.2;
	}
	.campaign,
	.scene {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.campaign {
		font: var(--weight-medium) var(--text-sm) / 1.2 var(--font);
	}
	.scene {
		color: var(--table-ink-muted);
		font-size: var(--text-xs);
	}
	.status {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		flex: none;
		padding-inline: var(--space-1);
		color: var(--table-warning);
		font-size: var(--text-xs);
		white-space: nowrap;
	}
	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: var(--radius-round);
		background: var(--table-warning);
	}
	.live .dot {
		background: var(--table-success);
	}
	.more {
		position: relative;
		flex: none;
	}
	.menu {
		position: absolute;
		inset-inline-start: 0;
		top: calc(100% + var(--space-2));
		z-index: var(--z-chrome);
		display: grid;
		min-width: 12rem;
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-md);
		background: var(--surface-table-raised);
		box-shadow: var(--table-shadow);
	}
	[role='menuitem'] {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border-radius: var(--radius-sm);
		color: var(--table-ink);
		text-align: start;
	}
	@media (hover: hover) {
		[role='menuitem']:hover {
			background: var(--table-control);
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.status:not(.live) .dot {
			animation: pulse 1.2s ease-in-out infinite;
		}
		@keyframes pulse {
			50% {
				opacity: 0.3;
			}
		}
	}
</style>
