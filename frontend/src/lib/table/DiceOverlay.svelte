<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import type { DiceRoll } from './state';
	// Replays each live roll in a full-screen canvas. `onDone` fires when the dice rest, or at once when nothing is drawn.
	let { roll, onDone }: { roll: DiceRoll | null; onDone: (id: string) => void } = $props();
	let canvas: HTMLCanvasElement;
	let scene: Awaited<ReturnType<typeof import('../dice/scene').createScene>> | undefined;
	let failed = false;
	let announce = $state('');
	let banner = $state<DiceRoll | null>(null);
	let hide: ReturnType<typeof setTimeout> | undefined;
	// A single d20 roll (or its kept die) can land a natural 20 or 1.
	const natural = (r: DiceRoll) =>
		/^(1d20|2d20k[hl]1)([+-]\d+)?$/.test(r.expression) ? r.dice[r.mode ? (r.kept_index ?? 0) : 0] : 0;
	const sign = (n: number) => (n > 0 ? `+${n}` : `${n}`);
	let player: { stop(): void } | undefined;
	let token = 0;

	const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;
	function say(r: DiceRoll) {
		const kept = r.mode && r.kept_index !== undefined ? ` Kept ${r.dice[r.kept_index]}.` : '';
		announce = `${r.roller_name} rolled ${r.expression}. Results: ${r.dice.join(', ')}.${kept} Total ${r.total}.`;
		banner = r;
		clearTimeout(hide);
		hide = setTimeout(() => (banner = null), 7000);
	}
	onMount(() => {
		const resize = () => scene?.fit();
		const clear = () => player?.stop();
		window.addEventListener('resize', resize);
		window.addEventListener('dice-clear', clear);
		return () => {
			token++;
			window.removeEventListener('resize', resize);
			window.removeEventListener('dice-clear', clear);
			clearTimeout(hide);
			player?.stop();
			scene?.dispose();
			scene = undefined;
		};
	});
	// The page rebuilds `room` on every socket message, so `roll` gets a new proxy each time. Replay only on a new id.
	let rollId = $derived(roll?.id);
	$effect(() => {
		if (!rollId) return;
		const r = untrack(() => roll)!;
		const mine = ++token;
		const finish = () => {
			if (mine === token) {
				say(r);
				onDone(r.id);
			}
		};
		if (reduced() || failed || !r.throws) {
			finish();
			return;
		}
		const timeout = setTimeout(finish, 15000);
		(async () => {
			try {
				scene ??= await (await import('../dice/scene')).createScene(canvas);
				if (mine !== token) return;
				player?.stop();
				const p = scene.play(r);
				player = p;
				await p.done;
			} catch {
				failed = true;
				scene?.dispose();
				scene = undefined;
			}
			clearTimeout(timeout);
			finish();
		})();
		return () => clearTimeout(timeout);
	});
</script>

<canvas bind:this={canvas} class="dice-canvas" aria-hidden="true"></canvas>
<span class="sr-only" role="status" aria-live="polite">{announce}</span>
{#if banner}
	{@const nat = natural(banner)}
	{#key banner.id}
		<button
			class="banner"
			class:crit={nat === 20}
			class:fumble={nat === 1}
			aria-hidden="true"
			tabindex="-1"
			onclick={() => (banner = null)}
		>
			<span class="who"
				>{banner.roller_name}{banner.hidden ? ' (private)' : ''} rolled {banner.expression}</span
			>
			<span class="faces"
				>{#each banner.dice as face, i (i)}<span
						class={['face', { dropped: !!banner.mode && banner.kept_index !== i }]}>{face}</span
					>{/each}{#if banner.modifier}<span class="mod">{sign(banner.modifier)}</span>{/if}</span
			>
			<span class="total">{banner.total}</span>
			{#if nat === 20}<span class="tag">Natural 20!</span>{:else if nat === 1}<span class="tag"
					>Natural 1</span
				>{/if}
		</button>
	{/key}
{/if}

<style>
	.dice-canvas {
		position: absolute;
		z-index: var(--z-dice);
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		opacity: 0;
	}
	.banner {
		z-index: var(--z-banner);
		align-self: start;
		justify-self: center;
		margin: var(--gutter);
		pointer-events: auto;
		display: flex;
		align-items: center;
		gap: 14px;
		max-width: min(520px, 100%);
		min-height: 0;
		padding: 10px 18px;
		border: 1px solid var(--table-accent);
		border-radius: 999px;
		background: var(--surface-table-scrim);
		color: var(--table-ink);
		box-shadow: var(--table-shadow);
		font:
			600 15px system-ui,
			sans-serif;
		cursor: pointer;
	}
	.banner:hover {
		background: var(--surface-table-scrim);
		color: var(--table-ink);
	}
	.who {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.faces {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		align-items: center;
	}
	.face {
		min-width: 1.8em;
		padding: 1px 5px;
		border: 1px solid var(--surface-table-line);
		border-radius: 5px;
		text-align: center;
	}
	.face.dropped {
		opacity: 0.45;
		text-decoration: line-through;
	}
	.mod {
		opacity: 0.8;
	}
	.total {
		min-width: 1.6em;
		font-size: 26px;
		font-weight: 800;
		color: var(--table-accent);
		text-align: center;
	}
	.tag {
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		font-size: 12px;
	}
	.crit {
		border-color: var(--table-accent-bright);
		box-shadow: var(--table-glow);
	}
	.crit .tag,
	.crit .total {
		color: var(--table-accent-bright);
	}
	.fumble {
		border-color: var(--table-danger);
	}
	.fumble .tag,
	.fumble .total {
		color: var(--table-danger);
	}
	@media (max-width: 600px) {
		.banner {
			align-self: center;
			gap: 8px;
			padding: 6px 14px;
		}
		.who {
			max-width: 55vw;
		}
		.faces {
			display: none;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.banner {
			animation: drop 0.25s ease-out;
		}
		@keyframes drop {
			from {
				transform: translateY(-16px);
				opacity: 0;
			}
		}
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
