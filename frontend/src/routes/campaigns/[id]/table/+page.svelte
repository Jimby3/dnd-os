<script lang="ts">
	import { onMount } from 'svelte';
	import MapCanvas from '../../../../lib/table/MapCanvas.svelte';
	import Rail from '../../../../lib/table/Rail.svelte';
	import DicePanel from '../../../../lib/table/DicePanel.svelte';
	import DiceOverlay from '../../../../lib/table/DiceOverlay.svelte';
	import DrawPanel from '../../../../lib/table/DrawPanel.svelte';
	import Initiative from '../../../../lib/table/Initiative.svelte';
	import { connectTable } from '../../../../lib/table/socket';
	import { moveToken, type Pen, type State, emptyState } from '../../../../lib/table/state';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
	let room: State = $state(emptyState()); let connected = $state(false); let api: ReturnType<typeof connectTable>;
	let tool = $state<{ mode: 'move' | 'reveal' | 'hide'; shape: 'rect' | 'poly' }>({ mode: 'move', shape: 'rect' });
	let activeTool = $state<'select'|'pan'|'fog'|'tokens'|'map'>('select');
	let pen = $state<Pen>({ tool: 'off', color: '#e5484d', width: 4, text: '' });
	let selectedId = $state<string | null>(null);
	let lastFogId = $state<string | null>(null);
	let selectedFogId = $state<string | null>(null);
	let selectFogMode = $state(false);
	let hoveredFogId = $state<string | null>(null);
	let hoveredCombatTokenId = $state<string | null>(null);
	const setTool = (mode: 'move' | 'reveal' | 'hide', shape: 'rect' | 'poly') => { tool = { mode, shape };if(mode!=='move')activeTool='fog'; };
	const send = (type: string, payload: any) => { if(type==='fog.add')lastFogId=payload.id;if(type==='fog.remove'&&payload.id===selectedFogId)selectedFogId=null;if(type==='fog.clear')selectedFogId=null;if(type==='token.move' && api) moveToken(api.state, payload.id, payload.x, payload.y); api?.send(type, payload); };
	onMount(() => { const id = data.campaign?.id; if (!id) return; const key=(e:KeyboardEvent)=>{if(e.target instanceof HTMLInputElement||e.target instanceof HTMLTextAreaElement)return;if(e.key.toLowerCase()==='r')setTool('reveal','rect');if(e.key.toLowerCase()==='h')setTool('hide','rect');if(e.ctrlKey&&e.key.toLowerCase()==='z'&&lastFogId)send('fog.remove',{id:lastFogId});};window.addEventListener('keydown',key);api = connectTable(id, (next) => { room = { ...next, tokens: { ...next.tokens }, fog: [...next.fog], drawings: [...next.drawings], pending: { ...next.pending } }; connected = true; }, data.wsURL); return () => {window.removeEventListener('keydown',key);api?.close();}; });
</script>
<svelte:head><title>{data.campaign?.name ?? 'Table'} · dnd-os</title></svelte:head>
{#if data.error}<p role="alert">{data.error}</p>{:else}
	<main class="table"><MapCanvas {pen} room={room} role={data.role} {send} {tool} panTool={activeTool==='pan'} {selectedId} selectToken={(id) => (selectedId = id)} {selectFogMode} {selectedFogId} {hoveredFogId} {hoveredCombatTokenId} selectFog={(id) => (selectedFogId=id)} /><DiceOverlay roll={room.lastRoll ?? room.rolls.at(-1) ?? null} animate={!!room.lastRoll} /><DrawPanel bind:pen drawings={room.drawings} {send} /><DicePanel rolls={room.rolls} error={room.rollError} {send} />{#if data.role === 'dm'}<Rail {send} {setTool} active={activeTool} setActiveTool={(active) => (activeTool=active)} map={room.map} tokens={Object.values(room.tokens)} fog={room.fog} drawings={room.drawings.length} centerToken={(id) => {selectedId=id;const t=room.tokens[id];if(t)window.dispatchEvent(new CustomEvent('table-center',{detail:{x:t.x,y:t.y}}));}} {lastFogId} {selectedFogId} {selectFogMode} setSelectFogMode={(active) => (selectFogMode=active)} selectFog={(id) => (selectedFogId=id)} hoverFog={(id) => (hoveredFogId=id)} />{/if}<header><a href="/campaigns/{data.campaign.id}/">← {data.campaign.name}</a><span>{connected ? 'Connected' : 'Connecting…'}</span>{#if data.role === 'player'}<!-- bare UI for task 325; #362 replaces it --><span>Permissions: {JSON.stringify(room.perms)}</span>{/if}<button class="table-feedback" type="button" onclick={() => window.dispatchEvent(new Event('table-feedback'))}>Feedback</button></header><Initiative combat={room.combat} tokens={Object.values(room.tokens)} role={data.role} accountId={data.accountId} canCombat={data.role === 'dm' || room.perms.combat !== false} error={room.combatError} hoverToken={(id) => (hoveredCombatTokenId=id)} locate={(token) => window.dispatchEvent(new CustomEvent('table-center',{detail:{x:token.x,y:token.y}}))} {send} /><nav class="view" aria-label="Map view"><button aria-label="Zoom out" onclick={() => window.dispatchEvent(new CustomEvent('table-zoom',{detail:-1}))}>−</button><button aria-label="Fit map" onclick={() => window.dispatchEvent(new CustomEvent('table-fit'))}>Fit</button><button aria-label="Zoom in" onclick={() => window.dispatchEvent(new CustomEvent('table-zoom',{detail:1}))}>+</button></nav>{#if room.map}<span class="sr-only">Map loaded</span>{:else}<p class="empty">{data.role === 'dm' ? 'Set a map from the tools to begin.' : 'Waiting for the DM to set a map.'}</p>{/if}</main>
{/if}
<style>.table{position:fixed;inset:0;background:var(--surface-table);color:var(--paper);font:14px system-ui;overflow:hidden}.table header,.view{position:absolute;z-index:2;right:18px;top:18px;display:flex;gap:12px;align-items:center;padding:10px 14px;border:1px solid var(--line);border-radius:13px;background:var(--surface-table-raised)}.table a{color:var(--paper);text-decoration:none}.table-feedback{min-height:38px;border:1px solid var(--line);border-radius:9px;padding:0 10px;background:var(--paper);color:var(--ink);cursor:pointer}.view{top:auto;bottom:18px}.view button{min-width:44px;min-height:44px;border:1px solid var(--line);border-radius:8px;background:var(--paper);color:var(--ink)}.empty{position:absolute;top:50%;left:50%;transform:translate(-50%,-50%);pointer-events:none;color:var(--paper)}.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}@media(max-width:600px){.view{top:80px;right:8px;bottom:auto}}</style>
