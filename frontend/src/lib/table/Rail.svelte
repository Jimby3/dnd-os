<script lang="ts">
	import { Map, MousePointer2, Move, Eye, Users, Plus, Trash2, Undo2 } from '@lucide/svelte';
	import { newId, fogLabel, type Fog, type MapData, type Token } from './state';
	type Tool = 'select' | 'pan' | 'fog' | 'tokens' | 'map';
	type FogMode = 'reveal' | 'hide';
	type FogShape = 'rect' | 'poly';
	let { send, setTool, map, tokens, fog, centerToken, lastFogId, selectedFogId, selectFogMode, setSelectFogMode }: { send:(type:string,payload:unknown)=>void; setTool:(mode:'move'|'reveal'|'hide',shape:'rect'|'poly')=>void; map:MapData|null; tokens:Token[]; fog:Fog[]; centerToken:(id:string)=>void; lastFogId:string|null; selectedFogId:string|null; selectFogMode:boolean; setSelectFogMode:(active:boolean)=>void } = $props();
	let active= $state<Tool>('select'), mode=$state<FogMode>('reveal'), shape=$state<FogShape>('rect');
	let mapURL=$state('/maps/ashen-keep.svg'), grid=$state(70), tokenName=$state(''), image=$state('/tokens/knight.svg'), notice=$state(''), preview=$state(false);
	let showConfirm=$state(false);
	const maps=['/maps/ashen-keep.svg','/maps/frost-cavern.svg'];
	const images=['/tokens/knight.svg','/tokens/ranger.svg','/tokens/mage.svg','/tokens/goblin.svg','/tokens/orc.svg','/tokens/skeleton.svg'];
	function choose(tool:Tool){active=tool;if(tool==='fog')setTool(mode,shape);else setTool('move','rect');}
	async function applyMap(){try{const img=new Image();img.src=mapURL;await img.decode();if((fog.length||tokens.length)&&!showConfirm){showConfirm=true;return;}if(fog.length)send('fog.clear',{});send('map.set',{url:mapURL,width:img.naturalWidth,height:img.naturalHeight,grid:Number(grid)});showConfirm=false;preview=false;notice='Map set';}catch{notice='Map could not load';}}
	function addToken(){if(!tokenName.trim())return;const g=Number(grid)||70;const x=(Math.floor((map?.width??1000)/2/g)+.5)*g,y=(Math.floor((map?.height??700)/2/g)+.5)*g;send('token.add',{id:newId(),name:tokenName.trim(),x,y,hidden:false,image});tokenName='';}
	function draw(modeNext: FogMode, shapeNext: FogShape){mode=modeNext;shape=shapeNext;active='fog';setTool(modeNext,shapeNext);}
</script>
{#if showConfirm}<div class="confirm" role="alertdialog" aria-label="Confirm map change"><p>Changing the map clears fog. Tokens stay.</p><button onclick={() => {showConfirm=false;}}>Cancel</button><button onclick={applyMap}>Change map</button></div>{/if}
<aside class="rail" aria-label="Dungeon master tools">
	<nav aria-label="Tools">
		<button aria-label="Select" aria-pressed={active==='select'} onclick={() => choose('select')}><MousePointer2 /></button>
		<button aria-label="Pan" aria-pressed={active==='pan'} onclick={() => choose('pan')}><Move /></button>
		<button aria-label="Fog" aria-pressed={active==='fog'} onclick={() => choose('fog')}><Eye /></button>
		<button aria-label="Tokens" aria-pressed={active==='tokens'} onclick={() => choose('tokens')}><Users /></button>
		<button aria-label="Map" aria-pressed={active==='map'} onclick={() => choose('map')}><Map /></button>
	</nav>
	{#if active==='fog'}<section aria-label="Fog tools"><h2>Fog</h2><div class="row"><button aria-pressed={mode==='reveal'} onclick={() => draw('reveal',shape)}>Reveal</button><button aria-pressed={mode==='hide'} onclick={() => draw('hide',shape)}>Hide</button></div><div class="row"><button aria-pressed={shape==='rect'} onclick={() => draw(mode,'rect')}>Rect</button><button aria-pressed={shape==='poly'} onclick={() => draw(mode,'poly')}>Polygon</button></div><button onclick={() => {if(lastFogId)send('fog.remove',{id:lastFogId});}}>Undo</button><button aria-pressed={selectFogMode} onclick={() => setSelectFogMode(!selectFogMode)}>Select shape</button><button onclick={() => send('fog.clear',{})}>Clear fog</button><h3>Shapes</h3>{#each fog as item,i}<div class="row"><button class="list" aria-pressed={selectedFogId===item.id} onclick={() => setSelectFogMode(false)}>{fogLabel(item,i)}</button><button aria-label="Delete {fogLabel(item,i)}" onclick={() => send('fog.remove',{id:item.id})}><Trash2 size={16}/></button></div>{/each}</section>{/if}
	{#if active==='tokens'}<section aria-label="Tokens"><h2>Tokens</h2><div class="images">{#each images as src}<button aria-label="Choose {src.split('/').at(-1)}" aria-pressed={image===src} onclick={() => image=src}><img src={src} alt="" /></button>{/each}</div><label>Name<input bind:value={tokenName} /></label><button onclick={addToken}><Plus size={16}/> Add token</button>{#each tokens as token}<button class="list" onclick={() => centerToken(token.id)}>{token.name}{token.hidden?' (hidden)':''}</button>{/each}</section>{/if}
	{#if active==='map'}<section aria-label="Map"><h2>Map</h2><div class="images">{#each maps as src}<button aria-label="Choose {src.split('/').at(-1)}" aria-pressed={mapURL===src} onclick={() => mapURL=src}><img src={src} alt="" /></button>{/each}</div><label>Map URL<input bind:value={mapURL} oninput={() => preview=true}/></label><label>Grid size<input type="number" min="1" bind:value={grid} oninput={() => preview=true}/></label>{#if preview}<p>Grid preview: {grid}px</p>{/if}<button onclick={applyMap}>Apply map</button></section>{/if}
	{#if notice}<small role="status">{notice}</small>{/if}
</aside>
<style>
	.rail{position:absolute;z-index:5;left:14px;top:50%;transform:translateY(-50%);display:flex;gap:10px;align-items:flex-start;color:var(--ink);font:14px system-ui}.rail nav,section,.confirm{display:grid;gap:6px;padding:8px;border:1px solid var(--line);border-radius:12px;background:var(--paper-raised);box-shadow:var(--shadow)}nav{display:grid}.rail button{min-width:44px;min-height:44px;border:1px solid var(--line);border-radius:8px;background:var(--paper);color:var(--ink);display:flex;align-items:center;justify-content:center;gap:5px;cursor:pointer}.rail button[aria-pressed=true]{background:var(--accent);color:white}section{width:250px;max-height:75vh;overflow:auto}h2,h3,p{margin:4px}.row{display:flex;align-items:center;justify-content:space-between;gap:4px}.row button{flex:1}.images{display:grid;grid-template-columns:repeat(3,1fr);gap:4px}.images button{padding:3px}.images img{width:100%;height:45px;object-fit:contain}.rail label{display:grid;gap:4px}.rail input{min-height:38px;padding:5px}.list{justify-content:flex-start!important}.confirm{position:absolute;z-index:8;left:80px;top:45%;width:260px}@media(max-width:600px){.rail{left:8px;top:auto;bottom:10px;transform:none;display:flex;flex-direction:column-reverse;align-items:flex-start}.rail nav{display:flex}section{width:min(86vw,340px);max-height:50vh}.confirm{left:12px;top:20%}}
</style>
