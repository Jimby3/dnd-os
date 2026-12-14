<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { invalidateAll } from '$app/navigation';
	import {
		Grid3x3,
		Magnet,
		MessageSquare,
		Minus,
		Plus,
		Scan,
		Swords,
		UserPen,
		UserRound
	} from '@lucide/svelte';
	import MapCanvas from '#lib/table/MapCanvas.svelte';
	import Rail from '#lib/table/Rail.svelte';
	import ToolBar from '#lib/table/ToolBar.svelte';
	import ToolOptions from '#lib/table/ToolOptions.svelte';
	import DiceDock from '#lib/table/DiceDock.svelte';
	import DiceOverlay from '#lib/table/DiceOverlay.svelte';
	import Initiative from '#lib/table/Initiative.svelte';
	import Chat from '#lib/table/Chat.svelte';
	import CharacterPanel from '#lib/table/CharacterPanel.svelte';
	import TableLayout from '#lib/table/TableLayout.svelte';
	import TablePanel from '#lib/table/TablePanel.svelte';
	import PanelButtons from '#lib/table/PanelButtons.svelte';
	import PhoneBar, { type Sheet } from '#lib/table/PhoneBar.svelte';
	import HeaderChip from '#lib/table/HeaderChip.svelte';
	import TurnStrip from '#lib/table/TurnStrip.svelte';
	import Toasts from '#lib/table/Toasts.svelte';
	import Tooltip from '#lib/table/Tooltip.svelte';
	import TokenMenu from '#lib/table/TokenMenu.svelte';
	import SelectionBar from '#lib/table/SelectionBar.svelte';
	import ItemMenu from '#lib/table/ItemMenu.svelte';
	import { tokenActions, type BarAction, type MenuView } from '#lib/table/selection.ts';
	import { toast } from '#lib/table/toast.svelte.ts';
	import { createRoom } from '#lib/table/room.svelte.ts';
	import { History } from '#lib/table/history.svelte.ts';
	import { defaultChoice, keyToMode, keyToTool, toolEnabled, tools, type ToolId } from '#lib/table/tools.ts';
	import { auraColors, newId, type Pen } from '#lib/table/state.ts';
	import { initiativeMod } from '#lib/table/combat.ts';
	import Button from '#lib/ui/Button.svelte';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
	let mapViewControls = $state<HTMLElement>();
	// The page loads once per campaign, so the room keeps the first id.
	// svelte-ignore state_referenced_locally
	const table = createRoom(data.campaign?.id ?? '', data.wsURL, data.wsPort);
	let room = $derived(table.state);
	// svelte-ignore state_referenced_locally
	const history = new History(table.send, () => table.state, data.role === 'dm', data.accountId ?? '');
	const send = history.send;
	// The server closed the socket for a role change. The socket has reconnected. Reload the role and tell the user.
	table.onRoleChange = async () => {
		await invalidateAll();
		history.tokens = data.role === 'dm';
		toast(`Your role is now ${data.role === 'dm' ? 'DM' : 'player'}`);
	};
	// Each server message replaces table.state. Marks undo entries whose echo has arrived.
	$effect(() => {
		void table.state;
		untrack(history.sync);
	});
	let activeTool = $state<ToolId>('move');
	let choice = $state(defaultChoice());
	let pen = $state<Pen>({ tool: 'off', color: '#e5484d', width: 4 });
	let isDM = $derived(data.role === 'dm');
	// The Character panel rolls from a sheet: a player's own assigned sheet, or any campaign sheet for a DM.
	let canRoll = $derived(isDM ? data.sheets.length > 0 : !!data.mySheetId);
	let rollSheets = $derived(
		isDM
			? data.sheets.map((s) => ({ id: s.id, name: s.data.name ?? 'Unnamed' }))
			: [{ id: data.mySheetId ?? '', name: '' }]
	);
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
		tool: !allowed('drawing')
			? 'off'
			: activeTool === 'draw'
				? (choice.drawMode as Pen['tool'])
				: activeTool === 'text'
					? 'text'
					: 'off'
	});
	const setActive = (id: ToolId) => {
		activeTool = id;
		if (id !== 'fog') table.selectFogMode = false;
		table.selectedDrawingId = null;
	};
	// The selected drawing, while it is still on the map.
	let selectedDrawing = $derived(room.drawings.find((d) => d.id === table.selectedDrawingId));
	function deleteDrawing() {
		if (!selectedDrawing) return;
		send('drawing.remove', { id: selectedDrawing.id });
		table.selectedDrawingId = null;
		toast('Deleted the drawing. Press Ctrl+Z to undo.');
	}
	function clearDrawings(mine: boolean) {
		const n = room.drawings.filter((d) => !mine || d.owner === data.accountId).length;
		if (!n) return toast(mine ? 'You have no drawings to clear.' : 'There are no drawings to clear.');
		send('drawing.clear', { mine });
		table.selectedDrawingId = null;
		toast(`Cleared ${n} drawing${n === 1 ? '' : 's'}. Press Ctrl+Z to undo.`);
	}
	let shownRoll = $state('');
	// A live roll appears in the dock only after its dice come to rest.
	let shownRolls = $derived(
		room.lastRoll && shownRoll !== room.lastRoll.id
			? room.rolls.filter((r) => r.id !== room.lastRoll!.id)
			: room.rolls
	);

	// One panel per side. The left side holds a DM panel or the dice tray.
	// The right side holds initiative, chat, or the token menu. A phone shows one panel at a time.
	const phone = new MediaQuery('max-width: 600px');
	let left = $state<string | null>(null);
	let right = $state<string | null>(null);
	let fighting = $derived(room.combat.round > 0);
	// Players see initiative only in combat.
	let shownRight = $derived(
		(right === 'token' && !table.selectedToken) ||
			(right === 'initiative' && !isDM && !fighting) ||
			(right === 'character' && !canRoll)
			? null
			: right
	);
	// The DM panels share one phone sheet, which remembers the last tab.
	const dmPanels = ['tokens', 'props', 'map', 'scenes', 'shapes'];
	let dmTab = $state('tokens');
	let railPanel = $derived(left && dmPanels.includes(left) ? left : null);
	function setLeft(id: string | null) {
		left = id;
		if (id && dmPanels.includes(id)) dmTab = id;
		if (id && phone.current) right = null;
	}
	function setRight(id: string | null) {
		right = id;
		if (id && phone.current) left = null;
	}
	// The phone bar opens one sheet. Each sheet is a left or right panel.
	let sheet = $derived<Sheet | null>(
		shownRight === 'chat' || shownRight === 'initiative' || shownRight === 'character'
			? shownRight
			: left === 'tools' || left === 'dice'
				? left
				: railPanel
					? 'dm'
					: null
	);
	function setSheet(id: Sheet | null) {
		if (!id) left = right = null;
		else if (id === 'chat' || id === 'initiative' || id === 'character') setRight(id);
		else setLeft(id === 'dm' ? dmTab : id);
	}
	// Closing a panel from the keyboard returns focus to the button that opened it.
	async function closeSide(side: 'left' | 'right') {
		const id = side === 'left' ? left : shownRight;
		if (side === 'left') left = null;
		else right = null;
		await tick();
		(
			document.getElementById(`open-${id}`) ??
			document.getElementById(`bar-${id && dmPanels.includes(id) ? 'dm' : id}`)
		)?.focus();
	}
	let chatVisible = $derived(shownRight === 'chat');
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
	// Clearing the selection closes the token menu.
	const select = (ids: string[]) => {
		table.selected = ids;
		if (ids.length) table.selectedDrawingId = null;
		if (!ids.length && right === 'token') right = null;
	};
	const selectToken = (id: string | null) => select(id ? [id] : []);
	// The selection bar sits over the selected tokens. The item menu opens at a point.
	let bounds = $state<{ left: number; top: number; right: number; bottom: number } | null>(null);
	// The token whose radius the DM drags on the canvas, and the colour of the next aura.
	let radiusEdit = $state<{ id: string; kind: 'light' | 'vision' } | null>(null);
	let auraColor = $state(auraColors[0].color);
	let menu = $state<{ x: number; y: number; view: MenuView; from: HTMLElement | null } | null>(null);
	let actions = $derived(
		tokenActions(
			table.selection.map((id) => room.tokens[id]),
			data.role,
			data.accountId ?? '',
			room.perms
		)
	);
	// A drawing selection offers Delete only.
	const drawingActions = { ...tokenActions([], 'player', '', {}), remove: true };
	let barShown = $derived(!!bounds && activeTool === 'move' && actions.targets.length > 0);
	function openMenu(x: number, y: number, view: MenuView = 'main') {
		if (!actions.targets.length) return;
		const from = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		menu = { x, y, view, from: from === document.body ? null : from };
	}
	// Opens the menu under the selection, for keyboard users.
	function openMenuAtSelection(view: MenuView = 'main') {
		const b = bounds;
		if (b) openMenu((b.left + b.right) / 2, b.bottom + 6, view);
		else openMenu(innerWidth / 2, innerHeight / 2, view);
	}
	function closeMenu(restore: boolean) {
		const from = menu?.from;
		menu = null;
		if (restore) (from ?? document.querySelector<HTMLElement>('[aria-label="Campaign map"]'))?.focus();
	}
	const plural = (n: number) => `${n} token${n === 1 ? '' : 's'}`;
	function run(action: BarAction) {
		const t = actions.targets,
			ids = t.map((x) => x.id),
			updates = (f: (x: (typeof t)[number]) => object) =>
				send('tokens.update', { updates: t.map((x) => ({ id: x.id, ...f(x) })) });
		if (action === 'hide') {
			const hidden = !t.every((x) => x.hidden);
			updates(() => ({ hidden }));
		} else if (action === 'lock') {
			const locked = !t.every((x) => x.locked);
			updates(() => ({ locked }));
		} else if (action === 'duplicate') send('tokens.duplicate', { ids });
		else if (action === 'details') setRight('token');
		else if (action === 'remove') {
			send('tokens.remove', { ids });
			select([]);
			toast(isDM ? `Deleted ${plural(ids.length)}. Press Ctrl+Z to undo.` : `Deleted ${plural(ids.length)}.`);
		}
		if (menu) closeMenu(action !== 'details');
	}
	// Start combat: the selected tokens join, or every token when none is selected. The server rolls.
	// In combat the same call adds tokens that are not in the order yet.
	const inCombat = (id: string) => room.combat.entries.some((e) => e.tokenId === id);
	function startCombat(ids: string[]) {
		const list = (ids.length ? ids.map((id) => room.tokens[id]) : Object.values(room.tokens)).filter(
			(t) => t && !inCombat(t.id)
		);
		if (!list.length) {
			if (!fighting && room.combat.entries.length) send('combat.turn', { action: 'start' });
			else if (!fighting) toast('Place tokens on the map to start combat.');
			return;
		}
		send('combat.start', {
			entries: list.map((t) => ({
				id: newId(),
				name: t.name,
				tokenId: t.id,
				mod: initiativeMod(
					t.ownerAccountId ? data.sheets.find((s) => s.owner_account_id === t.ownerAccountId) : undefined
				)
			}))
		});
		toast(
			`${fighting ? 'Added' : 'Rolled initiative for'} ${plural(list.length)}${fighting ? ' to combat' : ''}.`
		);
	}
	let combatAction = $derived(
		isDM && actions.targets.some((t) => !inCombat(t.id))
			? {
					label: fighting ? 'Add to combat' : 'Start combat',
					run: () => startCombat(actions.targets.map((t) => t.id))
				}
			: undefined
	);
	let panelButtons = $derived([
		{ id: 'chat', label: 'Chat', tip: 'Chat (C)', icon: MessageSquare, badge: unread },
		...(canRoll ? [{ id: 'character', label: 'Character', tip: 'Character (S)', icon: UserRound }] : []),
		...(isDM && table.selectedToken
			? [{ id: 'token', label: `Edit ${table.selectedToken.name}`, icon: UserPen }]
			: [])
	]);

	// The DM header names the active scene. Players cannot list scenes.
	let scene = $state('');
	$effect(() => {
		void room.map?.url;
		if (!isDM || !data.campaign?.id) return;
		fetch(`/api/campaigns/${data.campaign.id}/scenes`)
			.then((r) => (r.ok ? r.json() : {}))
			.then((r: { scenes?: { name: string; active: boolean }[] }) => {
				scene = r.scenes?.find((s) => s.active)?.name ?? '';
			})
			.catch(() => {});
	});
	// The Map panel shows a preview. The empty state hides while it shows.
	let previewing = $state(false);

	onMount(() => {
		if (!data.campaign?.id) return;
		const key = (e: KeyboardEvent) => {
			if (e.key === 'Escape') {
				if (e.defaultPrevented || document.querySelector('dialog[open]') || left === 'dice') return;
				if (shownRight) void closeSide('right');
				else if (left) void closeSide('left');
				else if (table.selection.length) select([]);
				else table.selectedDrawingId = null;
				return;
			}
			if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select, [contenteditable]'))
				return;
			if ((e.shiftKey && e.key === 'F10') || e.key === 'ContextMenu') {
				if (!table.selection.length) return;
				e.preventDefault();
				openMenuAtSelection();
				return;
			}
			if ((e.key === 'Delete' || e.key === 'Backspace') && selectedDrawing && activeTool === 'move') {
				e.preventDefault();
				deleteDrawing();
				return;
			}
			if ((e.key === 'Delete' || e.key === 'Backspace') && table.selection.length && !table.selectedFogId) {
				e.preventDefault();
				if (!actions.remove) return;
				if (isDM) run('remove');
				else openMenuAtSelection('delete');
				return;
			}
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'a' && activeTool === 'move') {
				e.preventDefault();
				select(Object.values(room.tokens).flatMap((t) => (t.locked || (!isDM && t.hidden) ? [] : [t.id])));
				return;
			}
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
				e.preventDefault();
				if (e.shiftKey) history.redo();
				else history.undo();
				return;
			}
			if (e.ctrlKey || e.metaKey || e.altKey) return;
			const panelKey = { i: 'initiative', c: 'chat', s: 'character' }[e.key.toLowerCase()];
			if (panelKey === 'initiative' && !isDM && !fighting) return;
			if (panelKey === 'character' && !canRoll) return;
			if (panelKey) {
				setRight(right === panelKey ? null : panelKey);
				return;
			}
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
		const preview = () => (previewing = true);
		const clear = () => (previewing = false);
		window.addEventListener('keydown', key);
		window.addEventListener('table-map-preview', preview);
		window.addEventListener('table-map-preview-clear', clear);
		const close = table.connect();
		return () => {
			window.removeEventListener('keydown', key);
			window.removeEventListener('table-map-preview', preview);
			window.removeEventListener('table-map-preview-clear', clear);
			close();
		};
	});
</script>

<svelte:head><title>{data.campaign?.name ?? 'Table'} · dnd-os</title></svelte:head>
{#if data.error}<p role="alert">{data.error}</p>{:else if table.removed}
	<div class="removed">
		<h1>You are no longer a member of {data.campaign?.name}.</h1>
		<Button href="/">Back to my campaigns</Button>
	</div>
{:else}
	<Tooltip />
	{#snippet toolBar(layout: 'bar' | 'grid')}
		<ToolBar
			{layout}
			role={data.role}
			perms={room.perms}
			bind:active={
				() => activeTool,
				(id) => {
					setActive(id);
					if (layout === 'grid') left = null;
				}
			}
			bind:panel={() => railPanel, setLeft}
			canUndo={history.canUndo}
			canRedo={history.canRedo}
			undo={history.undo}
			redo={history.redo}
		/>
	{/snippet}
	{#snippet turnStrip()}
		<TurnStrip
			combat={room.combat}
			tokens={room.tokens}
			role={data.role}
			accountId={data.accountId}
			canCombat={isDM || room.perms.combat !== false}
			showStrip={shownRight !== 'initiative'}
			open={() => setRight('initiative')}
			{send}
		/>
	{/snippet}
	<TableLayout
		onmapdown={() => {
			left = null;
			if (right !== 'token') right = null;
		}}
	>
		{#snippet map()}
			<MapCanvas
				pen={activePen}
				{room}
				role={data.role}
				{send}
				{tool}
				{measureMode}
				measureKeep={choice.measureKeep === 'on'}
				me={data.user?.display_name ?? ''}
				canMeasure={allowed('map.measure')}
				canMove={allowed('token.move')}
				canPointer={activeTool === 'pointer' && allowed('map.pointer')}
				canPing={allowed('map.pointer')}
				showPointers={choice.pointerShow !== 'off'}
				focusPlayers={isDM && choice.pointerFocus === 'on'}
				panTool={activeTool === 'pan'}
				{mapViewControls}
				selection={table.selection}
				{select}
				openMenu={(x, y) => openMenu(x, y)}
				onbounds={(b) => (bounds = b)}
				selectFogMode={table.selectFogMode}
				selectedFogId={table.selectedFogId}
				hoveredFogId={table.hoveredFogId}
				hoveredCombatTokenId={table.hoveredCombatTokenId}
				selectFog={(id) => (table.selectedFogId = id)}
				selectedWallId={table.selectedWallId}
				selectWall={(id) => (table.selectedWallId = id)}
				account={data.accountId ?? ''}
				selectedDrawingId={table.selectedDrawingId}
				selectDrawing={(id) => (table.selectedDrawingId = id)}
				{radiusEdit}
				radiusDone={() => (radiusEdit = null)}
			/>
			{#if room.map}<span class="sr-only">Map loaded</span>{:else if !previewing && table.connected}
				<div class="empty">
					{#if isDM}
						<p>No map yet. Drop an image on the table or pick a map.</p>
						<button type="button" onclick={() => setLeft('map')}>Choose a map</button>
					{:else}<p>Waiting for the DM to set a map.</p>{/if}
				</div>
			{/if}
		{/snippet}
		{#snippet overlay()}
			<DiceOverlay roll={room.lastRoll} onDone={(id) => (shownRoll = id)} />
		{/snippet}
		{#snippet topLeft()}
			<div class="header-actions">
				<HeaderChip
					campaign={data.campaign}
					{scene}
					connected={table.connected}
					started={seenChat !== undefined}
				/>
				{#if data.mySheetId}
					<a class="start" href="/characters/{data.mySheetId}" target="_blank"
						>My sheet<span class="sr-only"> (opens in a new tab)</span></a
					>
				{/if}
			</div>
		{/snippet}
		{#snippet topCenter()}
			<ToolOptions
				active={activeTool}
				bind:choice
				bind:pen
				bind:selectFogMode={table.selectFogMode}
				{clearDrawings}
				canClearAll={isDM}
				canFocus={isDM}
				clearFog={() => send('fog.clear', {})}
				deleteWall={table.selectedWallId
					? () => send('wall.remove', { id: table.selectedWallId })
					: undefined}
			/>
			<Toasts />
		{/snippet}
		{#snippet rail()}
			<div class="rail-row">
				{#if !phone.current}{@render toolBar('bar')}{:else if left === 'tools'}<TablePanel
						label="Tools"
						id="panel-tools"
						close={() => closeSide('left')}
						><div>
							<h2>Tools</h2>
							{@render toolBar('grid')}
						</div></TablePanel
					>{/if}
				{#if isDM}<Rail
						bind:active={() => railPanel, (id) => (id ? setLeft(id) : void closeSide('left'))}
						campaign={data.campaign.id}
						{send}
						sendConfirmed={table.sendConfirmed}
						map={room.map}
						tokens={Object.values(room.tokens)}
						fog={room.fog}
						drawings={room.drawings.length}
						walls={room.walls}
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
			{#if phone.current}{@render turnStrip()}{:else}<div class="header-actions">
					{#if isDM && !fighting}<button
							type="button"
							class="start"
							aria-label="Start combat"
							data-tip={table.selection.length
								? 'Start combat with the selection'
								: 'Start combat with every token'}
							data-tip-side="bottom-end"
							onclick={() => startCombat(table.selection)}
							><Swords size={20} aria-hidden="true" /><span class="label">Start combat</span></button
						>{/if}
					<PanelButtons items={panelButtons} bind:active={() => shownRight, setRight} />
				</div>{/if}
		{/snippet}
		{#snippet side()}
			{#if !phone.current}{@render turnStrip()}{/if}
			<TablePanel
				label="Initiative"
				id="panel-initiative"
				hidden={shownRight !== 'initiative'}
				close={() => closeSide('right')}
			>
				<Initiative
					combat={room.combat}
					tokens={Object.values(room.tokens)}
					role={data.role}
					accountId={data.accountId}
					canCombat={isDM || room.perms.combat !== false}
					start={() => startCombat([])}
					hoverToken={(id) => (table.hoveredCombatTokenId = id)}
					locate={(token) =>
						window.dispatchEvent(new CustomEvent('table-center', { detail: { x: token.x, y: token.y } }))}
					{send}
				/>
			</TablePanel>
			<TablePanel
				label="Chat"
				id="panel-chat"
				hidden={shownRight !== 'chat'}
				close={() => closeSide('right')}
			>
				<Chat
					messages={room.messages}
					more={room.moreMessages}
					error={room.chatError}
					members={data.members ?? []}
					accountId={data.accountId}
					canGroup={isDM || room.perms.chat !== false}
					canPrivate={isDM || room.perms['chat.private'] !== false}
					{send}
				/>
			</TablePanel>
			{#if shownRight === 'character'}
				<TablePanel label="Character" id="panel-character" close={() => closeSide('right')}>
					<CharacterPanel sheets={rollSheets} {isDM} />
				</TablePanel>
			{/if}
			{#if shownRight === 'token' && table.selectedToken}
				<TablePanel label="Token" id="panel-token" close={() => closeSide('right')}>
					<TokenMenu
						campaign={data.campaign.id}
						token={table.selectedToken}
						members={data.members ?? []}
						{send}
						close={() => selectToken(null)}
					/>
				</TablePanel>
			{/if}
		{/snippet}
		{#snippet bottomLeft()}
			<DiceDock
				bind:open={() => left === 'dice', (on) => (on ? setLeft('dice') : left === 'dice' && (left = null))}
				rolls={shownRolls}
				moreRolls={room.moreRolls}
				error={room.rollError}
				secret={room.secret}
				role={data.role}
				accountId={data.accountId}
				{send}
				sheet={phone.current}
			/>
		{/snippet}
		{#snippet bottomBar()}
			{#if phone.current}<PhoneBar
					role={data.role}
					tool={activeTool}
					bind:sheet={() => sheet, setSheet}
					{unread}
					{fighting}
					{canRoll}
					{dmTab}
					startCombat={() => startCombat(table.selection)}
				/>{/if}
		{/snippet}
		{#snippet bottomRight()}
			<nav class="view" aria-label="Map view" bind:this={mapViewControls}>
				{#if isDM && room.map}<button
						type="button"
						aria-label="Snap to grid"
						aria-pressed={room.map.snap !== false}
						data-tip="Snap to grid"
						data-tip-side="top"
						onclick={() => send('map.settings', { snap: room.map?.snap === false })}
						><Magnet size={18} aria-hidden="true" /></button
					><button
						type="button"
						aria-label="Show grid"
						aria-pressed={room.map.gridVisible !== false}
						data-tip="Show grid"
						data-tip-side="top"
						onclick={() => send('map.settings', { gridVisible: room.map?.gridVisible === false })}
						><Grid3x3 size={18} aria-hidden="true" /></button
					><span class="sep" aria-hidden="true"></span>{/if}
				<button
					type="button"
					class="zoom"
					aria-label="Zoom out"
					data-tip="Zoom out"
					data-tip-side="top"
					onclick={() => window.dispatchEvent(new CustomEvent('table-zoom', { detail: -1 }))}
					><Minus size={18} aria-hidden="true" /></button
				><button
					type="button"
					aria-label="Fit map"
					data-tip="Fit map"
					data-tip-side="top"
					onclick={() => window.dispatchEvent(new CustomEvent('table-fit'))}
					><Scan size={18} aria-hidden="true" /></button
				><button
					type="button"
					class="zoom"
					aria-label="Zoom in"
					data-tip="Zoom in"
					data-tip-side="top"
					onclick={() => window.dispatchEvent(new CustomEvent('table-zoom', { detail: 1 }))}
					><Plus size={18} aria-hidden="true" /></button
				>
			</nav>
		{/snippet}
		{#snippet popovers()}
			{#if bounds && activeTool === 'move' && selectedDrawing}
				<SelectionBar
					actions={drawingActions}
					count={1}
					undoable
					label="Selected drawing"
					name={selectedDrawing.kind === 'text' ? 'Note' : 'Drawing'}
					{bounds}
					run={deleteDrawing}
					menu={() => {}}
				/>
			{:else if barShown && bounds}
				<SelectionBar
					{actions}
					count={table.selection.length}
					undoable={isDM}
					name={table.selectedToken?.name ?? ''}
					{bounds}
					{run}
					menu={openMenu}
					combat={combatAction}
				/>
			{/if}
			{#if menu && actions.targets.length}
				<ItemMenu
					{actions}
					count={table.selection.length}
					undoable={isDM}
					x={menu.x}
					y={menu.y}
					bind:view={menu.view}
					{send}
					{run}
					close={closeMenu}
					combat={combatAction}
					map={room.map}
					bind:auraColor
					custom={(kind) => {
						const target = actions.targets[0];
						if (target) radiusEdit = { id: target.id, kind };
					}}
				/>
			{/if}
		{/snippet}
	</TableLayout>
{/if}

<style>
	.removed {
		display: grid;
		justify-items: start;
		gap: var(--space-4);
		max-width: 36rem;
		margin: 10vh auto 0;
		padding: 0 var(--space-4);
	}
	.header-actions {
		display: flex;
		gap: var(--space-2);
		pointer-events: none;
	}
	.header-actions > :global(*) {
		pointer-events: auto;
	}
	.start,
	.view {
		display: flex;
		gap: var(--space-1);
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
	}
	.start {
		align-items: center;
		gap: var(--space-2);
		padding-inline: var(--space-3);
		color: var(--table-ink);
		font-weight: var(--weight-medium);
	}
	@media (hover: hover) {
		.start:hover {
			background: var(--table-control);
		}
	}
	@media (max-width: 600px) {
		.start {
			padding-inline: var(--space-2);
		}
		.start .label {
			display: none;
		}
	}
	.view button {
		display: grid;
		place-items: center;
		width: var(--table-control-size);
		height: var(--table-control-size);
		border-radius: var(--radius-md);
		color: var(--table-ink);
	}
	.view button[aria-pressed='true'] {
		background: var(--table-control-active);
		color: var(--table-accent-bright);
	}
	@media (hover: hover) {
		.view button:hover {
			background: var(--table-control);
		}
	}
	.sep {
		margin-block: var(--space-1);
		border-inline-start: 1px solid var(--surface-table-line);
	}
	/* Phones pinch to zoom. Only Fit stays. */
	@media (max-width: 600px) {
		.view .zoom,
		.sep {
			display: none;
		}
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
	/* Positioned so it paints above the map canvas. */
	.empty {
		position: relative;
		display: grid;
		justify-items: center;
		gap: var(--space-3);
		align-self: center;
		justify-self: center;
		max-width: min(22rem, calc(100% - 2 * var(--gutter)));
		padding: var(--space-4);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		color: var(--table-ink);
		text-align: center;
	}
	.empty p {
		margin: 0;
		text-wrap: balance;
	}
	.empty button {
		min-height: var(--table-control-size);
		padding: 0 var(--space-3);
		border-radius: var(--radius-md);
		background: var(--table-accent);
		color: var(--table-on-accent);
		font-weight: var(--weight-medium);
	}
	@media (hover: hover) {
		.empty button:hover {
			background: var(--table-accent-bright);
		}
	}
</style>
