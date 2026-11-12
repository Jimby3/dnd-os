<script lang="ts">
	import { onMount } from 'svelte';
	import MapCanvas from '#lib/table/MapCanvas.svelte';
	import Rail from '#lib/table/Rail.svelte';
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
	import type { Pen } from '#lib/table/state.ts';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
	// The page loads once per campaign, so the room keeps the first id.
	// svelte-ignore state_referenced_locally
	const table = createRoom(data.campaign?.id ?? '', data.wsURL);
	let room = $derived(table.state);
	let tool = $state<{ mode: 'move' | 'reveal' | 'hide' | 'wall'; shape: 'rect' | 'poly' }>({
		mode: 'move',
		shape: 'rect'
	});
	let activeTool = $state<'select' | 'pan' | 'fog' | 'tokens' | 'walls' | 'assets' | 'map' | 'measure'>(
		'select'
	);
	let measureMode = $state<'none' | 'line' | 'range'>('none');
	let pen = $state<Pen>({ tool: 'off', color: '#e5484d', width: 4, text: '' });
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
	const setTool = (mode: 'move' | 'reveal' | 'hide' | 'wall', shape: 'rect' | 'poly') => {
		tool = { mode, shape };
		if (mode === 'reveal' || mode === 'hide') activeTool = 'fog';
	};
	const send = table.send;
	onMount(() => {
		if (!data.campaign?.id) return;
		const key = (e: KeyboardEvent) => {
			if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
			if (e.key.toLowerCase() === 'r') setTool('reveal', 'rect');
			if (e.key.toLowerCase() === 'h') setTool('hide', 'rect');
			if (e.ctrlKey && e.key.toLowerCase() === 'z' && table.lastFogId)
				send('fog.remove', { id: table.lastFogId });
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
				{pen}
				{room}
				role={data.role}
				{send}
				{tool}
				{measureMode}
				canMeasure={data.role === 'dm' || room.perms['map.measure'] !== false}
				canMove={data.role === 'dm' || room.perms['token.move'] !== false}
				canPointer={data.role === 'dm' || room.perms['map.pointer'] !== false}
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
				>{#if data.role === 'player'}<!-- bare UI for task 325; #362 replaces it --><span
						>Permissions: {JSON.stringify(room.perms)}</span
					>{/if}{#if data.role === 'dm'}<button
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
			{#if data.role === 'dm' && showEncounters}<Encounters
					campaignId={data.campaign.id}
				/>{/if}{#if data.role === 'player'}<nav class="measure" aria-label="Measure map">
					<button
						class="tool"
						disabled={room.perms['map.measure'] === false}
						aria-pressed={measureMode === 'line'}
						onclick={() => (measureMode = measureMode === 'line' ? 'none' : 'line')}>Line</button
					><button
						class="tool"
						disabled={room.perms['map.measure'] === false}
						aria-pressed={measureMode === 'range'}
						onclick={() => (measureMode = measureMode === 'range' ? 'none' : 'range')}>Range</button
					>
				</nav>{/if}
		{/snippet}
		{#snippet rail()}
			{#if data.role === 'dm'}<Rail
					bind:measureMode
					campaign={data.campaign.id}
					{send}
					{setTool}
					active={activeTool}
					setActiveTool={(active) => (activeTool = active)}
					map={room.map}
					tokens={Object.values(room.tokens)}
					fog={room.fog}
					drawings={room.drawings.length}
					walls={room.walls}
					placements={Object.values(room.assets)}
					selectedId={table.selectedId}
					exploration={room.exploration.length}
					centerToken={(id) => {
						table.selectedId = id;
						const t = room.tokens[id];
						if (t) window.dispatchEvent(new CustomEvent('table-center', { detail: { x: t.x, y: t.y } }));
					}}
					lastFogId={table.lastFogId}
					selectedFogId={table.selectedFogId}
					selectFogMode={table.selectFogMode}
					setSelectFogMode={(active) => (table.selectFogMode = active)}
					selectFog={(id) => (table.selectedFogId = id)}
					hoverFog={(id) => (table.hoveredFogId = id)}
				/>{/if}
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
			<DrawPanel bind:pen drawings={room.drawings} {send} />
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
	.view,
	.measure {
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
	.tool[aria-pressed='true'] {
		background: var(--accent);
		color: var(--on-accent);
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
