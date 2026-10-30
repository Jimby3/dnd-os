<script lang="ts">
	import { onMount } from 'svelte';
	import MapCanvas from '../../../../lib/table/MapCanvas.svelte';
	import Toolbar from '../../../../lib/table/Toolbar.svelte';
	import DicePanel from '../../../../lib/table/DicePanel.svelte';
	import DiceOverlay from '../../../../lib/table/DiceOverlay.svelte';
	import Initiative from '../../../../lib/table/Initiative.svelte';
	import { connectTable } from '../../../../lib/table/socket';
	import { moveToken, type State, emptyState } from '../../../../lib/table/state';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
	let room: State = $state(emptyState()); let connected = $state(false); let api: ReturnType<typeof connectTable>;
	let tool = $state<{ mode: 'move' | 'reveal' | 'hide'; shape: 'rect' | 'poly' }>({ mode: 'move', shape: 'rect' });
	let selectedId = $state<string | null>(null);
	const setTool = (mode: 'move' | 'reveal' | 'hide', shape: 'rect' | 'poly') => { tool = { mode, shape }; };
	const send = (type: string, payload: any) => { if (type === 'token.move' && api) moveToken(api.state, payload.id, payload.x, payload.y); api?.send(type, payload); };
	onMount(() => { const id = data.campaign?.id; if (!id) return; api = connectTable(id, (next) => { room = { ...next, tokens: { ...next.tokens }, fog: [...next.fog], pending: { ...next.pending } }; connected = true; }, data.wsURL); return () => api?.close(); });
</script>
<svelte:head><title>{data.campaign?.name ?? 'Table'} · dnd-os</title></svelte:head>
{#if data.error}<p role="alert">{data.error}</p>{:else}
	<main class="table"><MapCanvas room={room} role={data.role} {send} {tool} {selectedId} selectToken={(id) => (selectedId = id)} /><DiceOverlay roll={room.lastRoll ?? room.rolls.at(-1) ?? null} animate={!!room.lastRoll} /><DicePanel rolls={room.rolls} error={room.rollError} {send} /><Toolbar isDM={data.role === 'dm'} {send} {setTool} map={room.map} tokens={Object.values(room.tokens)} selectToken={(id) => (selectedId = id)} /><header><a href="/campaigns/{data.campaign.id}">← {data.campaign.name}</a><span>{connected ? 'Connected' : 'Connecting…'}</span></header><Initiative combat={room.combat} tokens={Object.values(room.tokens)} role={data.role} accountId={data.accountId} {send} />{#if room.map}<span class="sr-only">Map loaded</span>{:else}<p class="empty">{data.role === 'dm' ? 'Set a map from the toolbar to begin.' : 'Waiting for the DM to set a map.'}</p>{/if}</main>
{/if}
<style>.table{position:fixed;inset:0;background:#07080f;color:#e8eaf6;font:14px system-ui;overflow:hidden}.table header{position:absolute;z-index:2;right:18px;top:18px;display:flex;gap:18px;padding:10px 14px;border:1px solid #ffffff24;border-radius:13px;background:#0d0f1ddd;backdrop-filter:blur(14px)}.table a{color:#d8ddff;text-decoration:none}.empty{position:absolute;top:50%;left:50%;transform:translate(-50%,-50%);pointer-events:none;color:#c7cbe0}.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}</style>
