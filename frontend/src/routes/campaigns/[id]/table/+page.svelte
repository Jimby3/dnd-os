<script lang="ts">
	import { onMount } from 'svelte';
	import MapCanvas from '#lib/table/MapCanvas.svelte';
	import Rail from '#lib/table/Rail.svelte';
	import ToolBar from '#lib/table/ToolBar.svelte';
	import ToolOptions from '#lib/table/ToolOptions.svelte';
	import DiceDock from '#lib/table/DiceDock.svelte';
	import DiceOverlay from '#lib/table/DiceOverlay.svelte';
	import DrawPanel from '#lib/table/DrawPanel.svelte';
	import Initiative from '#lib/table/Initiative.svelte';
	import ChatBare from '#lib/table/ChatBare.svelte';
	import Encounters from '#lib/table/Encounters.svelte';
	import TableLayout from '#lib/table/TableLayout.svelte';
	import TopRightTabs from '#lib/table/TopRightTabs.svelte';
	import TokenMenu from '#lib/table/TokenMenu.svelte';
	import { createRoom } from '#lib/table/room.svelte.ts';
	import { History } from '#lib/table/history.svelte.ts';
	import { defaultChoice, keyToMode, keyToTool, toolEnabled, tools, type ToolId } from '#lib/table/tools.ts';
	import type { Pen } from '#lib/table/state.ts';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
	// The page loads once per campaign, so the room keeps the first id.
	// svelte-ignore state_referenced_locally
	const table = createRoom(data.campaign?.id ?? '', data.wsURL);
	let room = $derived(table.state);
	const history = new History(table.send, () => table.state);
	const send = history.send;
	let activeTool = $state<ToolId>('move');
	let choice = $state(defaultChoice());
	let panel = $state<string | null>(null);
	let pen = $state<Pen>({ tool: 'off', color: '#e5484d', width: 4, text: '' });
	let isDM = $derived(data.role === 'dm');
	const allowed = (perm: string) => isDM || room.perms[perm] !== false;
	let tool = $derived<{ mode: 'move' | 'reveal' | 'hide' | 'wall'; shape: 'rect' | 'poly' }>(
		activeTool === 'fog'
			? { mode: choice.fogMode as 'reveal' | 'hide', shape: choice.fogShape as 'rect' | 'poly' }
			: { mode: activeTool === 'walls' ? 'wall' : 'move', shape: 'rect' }
	);
	let measureMode = $derived<'none' | 'line' | 'range'>(
		activeTool === 'measure' && allowed('map.measure') ? (choice.measure as 'line' | 'range') : 'none'
	);
	let activePen = $derived<Pen>({
		...pen,
		tool: activeTool === 'draw' ? 'stroke' : activeTool === 'text' ? 'text' : 'off'
	});
	const setActive = (id: ToolId) => {
		activeTool = id;
		if (id !== 'fog') table.selectFogMode = false;
	};
	let shownRoll = $state('');
	let showEncounters = $state(false);
	// A live roll appears in the dock only after its dice come to rest.
	let shownRolls = $derived(
		room.lastRoll && shownRoll !== room.lastRoll.id
			? room.rolls.filter((r) => r.id !== room.lastRoll!.id)
			: room.rolls
	);
	// Phones start with the side panel closed so the map stays visible.
	let panelOpen = $state(typeof window === 'undefined' || !window.matchMedia('(max-width: 600px)').matches);
	let panelTab = $state('initiative');
	let chatVisible = $derived(panelOpen && panelTab === 'chat');
	// Last chat message id the user saw. Undefined until the first snapshot.
	// The effect follows the live message stream, so derived state cannot hold it.
	let seenChat = $state<string>();
	$effect(() => {
		if (chatVisible || (table.connected && seenChat === undefined)) seenChat = room.messages.at(-1)?.id ?? '';
	});
	let unread = $derived.by(() => {
		if (chatVisible || seenChat === undefined) return 0;
		const seen = room.messages.findIndex((m) => m.id === seenChat);
		return seen < 0 ? (seenChat ? 0 : room.messages.length) : room.messages.length - 1 - seen;
	});
	// Selecting a token opens its menu tab.
	const selectToken = (id: string | null) => {
		table.selectedId = id;
		if (id && data.role === 'dm') {
			panelTab = 'token';
			panelOpen = true;
		}
	};
	onMount(() => {
		if (!data.campaign?.id) return;
		const key = (e: KeyboardEvent) => {
			if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select, [contenteditable]'))
				return;
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
				e.preventDefault();
				if (e.shiftKey) history.redo();
				else history.undo();
				return;
			}
			if (e.ctrlKey || e.metaKey || e.altKey) return;
			const next = keyToTool(e.key, data.role);
			if (next) {
				if (toolEnabled(next, data.role, room.perms)) setActive(next.id);
				return;
			}
			const mode = keyToMode(
				tools.find((t) => t.id === activeTool)!,
				e.key
			);
			if (mode) choice[mode.group] = mode.mode;
		};
		window.addEventListener('keydown', key);
		const close = table.connect();
		return () => {
			window.removeEventListener('keydown', key);
			close();
		};
	});
</script>

<svelte:head><title>{data.campaign?.name ?? 'Table'} · dnd-os</title></svelte:head>
{#if data.error}<p role="alert">{data.error}</p>{:else}
	<TableLayout>
		{#snippet map()}
			<MapCanvas
				pen={activePen}
				{room}
				role={data.role}
				{send}
				{tool}
				{measureMode}
				canMeasure={allowed('map.measure')}
				canMove={allowed('token.move')}
				canPointer={activeTool === 'pointer' && allowed('map.pointer')}
				panTool={activeTool === 'pan'}
				selectedId={table.selectedId}
				{selectToken}
				selectFogMode={table.selectFogMode}
				selectedFogId={table.selectedFogId}
				hoveredFogId={table.hoveredFogId}
				hoveredCombatTokenId={table.hoveredCombatTokenId}
				selectFog={(id) => (table.selectedFogId = id)}
			/>
			{#if room.map}<span class="sr-only">Map loaded</span>{:else}<p class="empty">
					{data.role === 'dm' ? 'Set a map from the tools to begin.' : 'Waiting for the DM to set a map.'}
				</p>{/if}
		{/snippet}
		{#snippet overlay()}
			<DiceOverlay roll={room.lastRoll} onDone={(id) => (shownRoll = id)} />
		{/snippet}
		{#snippet topLeft()}
			<header>
				<a href="/campaigns/{data.campaign.id}/">← {data.campaign.name}</a><span
					>{table.connected ? 'Connected' : 'Connecting…'}</span
				>{#if data.role === 'dm'}<button
						class="tool"
						type="button"
						onclick={() => (showEncounters = !showEncounters)}
						aria-expanded={showEncounters}>Encounters</button
					>{/if}<button
					class="tool"
					type="button"
					onclick={() => window.dispatchEvent(new Event('table-feedback'))}>Feedback</button
				>
			</header>
			{#if data.role === 'dm' && showEncounters}<Encounters campaignId={data.campaign.id} />{/if}
		{/snippet}
		{#snippet topCenter()}
			<ToolOptions
				active={activeTool}
				bind:choice
				bind:pen
				bind:selectFogMode={table.selectFogMode}
				clearFog={() => send('fog.clear', {})}
			/>
		{/snippet}
		{#snippet rail()}
			<div class="rail-row">
				<ToolBar
					role={data.role}
					perms={room.perms}
					bind:active={() => activeTool, setActive}
					bind:panel
					canUndo={history.canUndo}
					canRedo={history.canRedo}
					undo={history.undo}
					redo={history.redo}
				/>
				{#if isDM}<Rail
						bind:active={panel}
						campaign={data.campaign.id}
						{send}
						map={room.map}
						tokens={Object.values(room.tokens)}
						fog={room.fog}
						drawings={room.drawings.length}
						walls={room.walls}
						placements={Object.values(room.assets)}
						selectedId={table.selectedId}
						exploration={room.exploration.length}
						selectedFogId={table.selectedFogId}
						selectFog={(id) => (table.selectedFogId = id)}
						hoverFog={(id) => (table.hoveredFogId = id)}
						setSelectFogMode={(on) => (table.selectFogMode = on)}
						centerToken={(id) => {
							selectToken(id);
							const t = room.tokens[id];
							if (t) window.dispatchEvent(new CustomEvent('table-center', { detail: { x: t.x, y: t.y } }));
						}}
					/>{/if}
			</div>
		{/snippet}
		{#snippet topRight()}
			<TopRightTabs
				bind:active={panelTab}
				bind:open={panelOpen}
				tabs={[
					{ id: 'initiative', label: 'Initiative', panel: initiativePanel },
					{ id: 'chat', label: 'Chat', badge: unread, panel: chatPanel },
					...(data.role === 'dm' && table.selectedToken
						? [{ id: 'token', label: 'Token', panel: tokenPanel }]
						: [])
				]}
			/>
		{/snippet}
		{#snippet bottomLeft()}
			<DiceDock
				rolls={shownRolls}
				moreRolls={room.moreRolls}
				error={room.rollError}
				secret={room.secret}
				role={data.role}
				{send}
			/>
		{/snippet}
		{#snippet bottomCenter()}
			<DrawPanel drawings={room.drawings} {send} />
		{/snippet}
		{#snippet bottomRight()}
			<nav class="view" aria-label="Map view">
				<button
					class="tool"
					aria-label="Zoom out"
					onclick={() => window.dispatchEvent(new CustomEvent('table-zoom', { detail: -1 }))}>−</button
				><button
					class="tool"
					aria-label="Fit map"
					onclick={() => window.dispatchEvent(new CustomEvent('table-fit'))}>Fit</button
				><button
					class="tool"
					aria-label="Zoom in"
					onclick={() => window.dispatchEvent(new CustomEvent('table-zoom', { detail: 1 }))}>+</button
				>
			</nav>
		{/snippet}
	</TableLayout>
{/if}

{#snippet initiativePanel()}
	<Initiative
		combat={room.combat}
		tokens={Object.values(room.tokens)}
		role={data.role}
		accountId={data.accountId}
		canCombat={data.role === 'dm' || room.perms.combat !== false}
		error={room.combatError}
		hoverToken={(id) => (table.hoveredCombatTokenId = id)}
		locate={(token) =>
			window.dispatchEvent(new CustomEvent('table-center', { detail: { x: token.x, y: token.y } }))}
		{send}
	/>
{/snippet}
{#snippet chatPanel()}
	<ChatBare
		messages={room.messages}
		more={room.moreMessages}
		error={room.chatError}
		members={data.members ?? []}
		accountId={data.accountId}
		canGroup={data.role === 'dm' || room.perms.chat !== false}
		canPrivate={data.role === 'dm' || room.perms['chat.private'] !== false}
		{send}
	/>
{/snippet}
{#snippet tokenPanel()}
	{#if table.selectedToken}<TokenMenu
			token={table.selectedToken}
			members={data.members ?? []}
			{send}
			close={() => (table.selectedId = null)}
		/>{/if}
{/snippet}

<style>
	header,
	.view {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	header,
	.view {
		padding: var(--space-2) var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--surface-table-raised);
	}
	header a {
		color: var(--paper);
		text-decoration: none;
	}
	.rail-row {
		display: flex;
		align-items: flex-start;
		gap: var(--space-2);
		/* A definite height lets a tall DM panel scroll inside the rail. */
		height: 100%;
		pointer-events: none;
	}
	.rail-row > :global(*) {
		pointer-events: auto;
	}
	@media (max-width: 600px) {
		.rail-row {
			flex-direction: column-reverse;
			align-items: stretch;
			width: 100%;
		}
	}
	/* Shared table tool button. */
	.tool {
		min-width: 2.75rem;
		min-height: 2.75rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		padding: 0 var(--space-2);
		background: var(--paper);
		color: var(--ink);
	}
	.tool:hover:not(:disabled) {
		background: var(--paper-deep);
	}
	/* Positioned so it paints above the map canvas. */
	.empty {
		position: relative;
		align-self: center;
		justify-self: center;
		color: var(--paper);
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}
</style>
