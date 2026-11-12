<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import type { DiceRoll } from './state';
	// Replays each live roll in a full-screen canvas. `onDone` fires when the dice rest, or at once when nothing is drawn.
	let { roll, onDone }: { roll: DiceRoll | null; onDone: (id: string) => void } = $props();
	let canvas: HTMLCanvasElement;
	let scene: Awaited<ReturnType<typeof import('../dice/scene').createScene>> | undefined;
	let failed = false;
	let announce = $state('');
	let player: { stop(): void } | undefined;
	let token = 0;

	const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;
	function say(r: DiceRoll) {
		const kept = r.mode && r.kept_index !== undefined ? ` Kept ${r.dice[r.kept_index]}.` : '';
		announce = `${r.roller_name} rolled ${r.expression}. Results: ${r.dice.join(', ')}.${kept} Total ${r.total}.`;
	}
	onMount(() => {
		const resize = () => scene?.fit();
		const clear = () => player?.stop();
		window.addEventListener('resize', resize);
		window.addEventListener('dice-clear', clear);
		return () => { token++; window.removeEventListener('resize', resize); window.removeEventListener('dice-clear', clear); player?.stop(); scene?.dispose(); scene = undefined; };
	});
	// The page rebuilds `room` on every socket message, so `roll` gets a new proxy each time. Replay only on a new id.
	let rollId = $derived(roll?.id);
	$effect(() => {
		if (!rollId) return;
		const r = untrack(() => roll)!;
		const mine = ++token;
		const finish = () => { if (mine === token) { say(r); onDone(r.id); } };
		if (reduced() || failed || !r.throws) { finish(); return; }
		const timeout = setTimeout(finish, 15000);
		(async () => {
			try {
				scene ??= await (await import('../dice/scene')).createScene(canvas);
				if (mine !== token) return;
				player?.stop();
				const p = scene.play(r);
				player = p;
				await p.done;
			} catch { failed = true; scene?.dispose(); scene = undefined; }
			clearTimeout(timeout);
			finish();
		})();
		return () => clearTimeout(timeout);
	});
</script>

<canvas bind:this={canvas} class="dice-canvas" aria-hidden="true"></canvas>
<span class="sr-only" role="status" aria-live="polite">{announce}</span>

<style>
	.dice-canvas { position: absolute; z-index: 3; inset: 0; width: 100%; height: 100%; pointer-events: none; opacity: 0; }
	.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0; }
</style>
