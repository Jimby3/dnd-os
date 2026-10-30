<script lang="ts">
	import type { DiceRoll } from './state';
	let { rolls, error, send }: { rolls: DiceRoll[]; error: string; send: (type: string, payload: unknown) => void } = $props();
	let sides = $state(20);
	let count = $state(1);
	let modifier = $state(0);
	let notation = $state('');
	let validation = $state('');
	let historyOpen = $state(false);
	const dice = [4, 6, 8, 10, 12, 20, 100];
	let expression = $derived(notation.trim() || `${count}d${sides}${modifier > 0 ? `+${modifier}` : modifier < 0 ? modifier : ''}`);
	let latest = $derived(rolls.at(-1));
	function roll() {
		const match = /^(?:(\d{1,2})?)d(\d{1,3})([+-]\d{1,3})?$/.exec(expression);
		const amount = match?.[1] ? Number(match[1]) : 1;
		const faces = match ? Number(match[2]) : 0;
		const bonus = match?.[3] ? Number(match[3]) : 0;
		if (!match || amount < 1 || amount > 20 || faces < 2 || faces > 100 || bonus < -100 || bonus > 100) {
			validation = 'Use dS or NdS with one modifier. Use 1 to 20 dice, 2 to 100 sides, and a modifier from -100 to 100.';
			return;
		}
		validation = '';
		send('dice.roll', { expression });
	}
</script>

<aside class="dice-panel" aria-label="Dice roller">
	<div class="buttons" aria-label="Select die">
		{#each dice as face}<button aria-pressed={sides === face} onclick={() => { sides = face; notation = ''; }}>d{face}</button>{/each}
	</div>
	<div class="controls">
		<label>Count <input aria-label="Dice count" type="number" min="1" max="20" bind:value={count} oninput={() => notation = ''} /></label>
		<label>Modifier <input aria-label="Dice modifier" type="number" min="-100" max="100" bind:value={modifier} oninput={() => notation = ''} /></label>
		<label class="notation">Notation <input aria-label="Dice notation" bind:value={notation} placeholder={expression} /></label>
		<button class="roll" onclick={roll}>Roll {expression}</button>
	</div>
	{#if validation}<p role="alert">{validation}</p>{:else if error}<p role="alert">{error}</p>{/if}
	<section class="latest" aria-label="Latest roll" aria-live="polite">
		<strong>Latest roll</strong>
		{#if latest}<p><b>{latest.roller_name}</b> rolled {latest.expression}: [{latest.dice.join(', ')}]{latest.modifier ? ` ${latest.modifier > 0 ? '+' : ''}${latest.modifier}` : ''} = <b>{latest.total}</b></p>{:else}<p>No rolls yet.</p>{/if}
	</section>
	<button class="history-button" aria-expanded={historyOpen} onclick={() => historyOpen = !historyOpen}>Recent rolls ({rolls.length})</button>
	{#if historyOpen}<section class="history" aria-label="Recent campaign rolls"><h2>Recent campaign rolls</h2>{#if rolls.length}{#each [...rolls].reverse() as roll (roll.id)}<p><b>{roll.roller_name}</b> · {roll.expression} [{roll.dice.join(', ')}]{roll.modifier ? ` ${roll.modifier > 0 ? '+' : ''}${roll.modifier}` : ''} = <b>{roll.total}</b></p>{/each}{:else}<p>No rolls yet.</p>{/if}</section>{/if}
</aside>

<style>
	.dice-panel{position:absolute;z-index:4;left:18px;bottom:18px;width:min(360px,calc(100vw - 36px));padding:12px;border:1px solid #ffffff24;border-radius:14px;background:#0d0f1ddd;color:#e8eaf6;backdrop-filter:blur(14px);font:13px system-ui;box-shadow:0 12px 40px #0008}.buttons,.controls{display:flex;gap:5px;flex-wrap:wrap}.dice-panel button,.dice-panel input{padding:7px;border:1px solid #ffffff28;border-radius:8px;background:#171a2a;color:inherit}.dice-panel button{cursor:pointer}.dice-panel button[aria-pressed="true"],.dice-panel .roll{background:#394276}.controls{margin-top:8px}.controls label{display:grid;gap:2px}.controls input{width:55px}.controls .notation input{width:100px}.latest,.history{margin-top:9px;padding-top:8px;border-top:1px solid #ffffff20}.latest p,.history p{margin:5px 0}.history-button{margin-top:6px}.history{position:absolute;bottom:calc(100% + 8px);left:0;box-sizing:border-box;width:100%;max-height:40vh;overflow:auto;padding:12px;border:1px solid #ffffff24;border-radius:14px;background:#0d0f1df5;box-shadow:0 12px 40px #0008}.history h2{font-size:13px}.dice-panel [role="alert"]{color:#fecaca}
</style>
