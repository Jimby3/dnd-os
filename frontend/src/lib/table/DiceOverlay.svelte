<script lang="ts">
	import type { DiceRoll } from './state';
	let { roll, animate }: { roll: DiceRoll | null; animate: boolean } = $props();
	let faces = $state<number[]>([]);
	$effect(() => {
		if (!roll) return;
		faces = roll.dice;
		if (!animate || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		const sides = Number(/d(\d+)/.exec(roll.expression)?.[1] ?? 20);
		faces = roll.dice.map(() => 1);
		const timer = setInterval(() => { faces = roll.dice.map(() => 1 + Math.floor(Math.random() * sides)); }, 75);
		const finish = setTimeout(() => { clearInterval(timer); faces = roll.dice; }, 1200 + (roll.dice.length - 1) * 30);
		return () => { clearInterval(timer); clearTimeout(finish); };
	});
</script>

{#if roll}
	<div class="overlay" aria-hidden="true">
		<div class="tray">
			<strong>Dice tray</strong>
			{#key roll.id}<div class="dice">{#each faces as face, i}<div class="piece" style={`--i:${i}`}><span class:rolling={animate} class="shadow"></span><span class:rolling={animate} class="die">{face}</span></div>{/each}</div>{/key}
		</div>
	</div>
	<span class="sr-only" aria-live="polite">{roll.roller_name} rolled {roll.expression}. Results: {roll.dice.join(', ')}. Total {roll.total}.</span>
{/if}

<style>
	.overlay{position:absolute;z-index:3;inset:0;pointer-events:none}.tray{position:absolute;right:18px;bottom:18px;box-sizing:border-box;width:min(320px,calc(100vw - 36px));min-height:100px;padding:12px;border:2px solid #a37943;border-radius:22px;background:radial-gradient(ellipse at center,#49352b,#211a1d);box-shadow:inset 0 8px 20px #0009,0 12px 32px #000a;color:#f8e7c7}.tray strong{display:block;margin-bottom:8px;font:700 12px system-ui;letter-spacing:.08em;text-transform:uppercase}.dice{display:flex;flex-wrap:wrap;justify-content:center;gap:8px}.piece{position:relative;width:44px;height:52px}.die{position:relative;z-index:1;display:grid;place-items:center;width:44px;height:44px;border:2px solid #fff;border-radius:10px;background:linear-gradient(145deg,#f8fafc,#cbd5e1);color:#111827;font:900 20px system-ui;box-shadow:0 0 18px #93c5fd80}.shadow{position:absolute;top:37px;left:4px;width:38px;height:13px;border-radius:50%;background:#000b;filter:blur(5px)}.die.rolling{animation:tumble 1.2s cubic-bezier(.2,.8,.3,1) both;animation-delay:calc(var(--i)*30ms)}.shadow.rolling{animation:shadow 1.2s ease both;animation-delay:calc(var(--i)*30ms)}.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}@keyframes tumble{0%{transform:translate(calc(-50vw + 178px),calc(-50vh + 80px)) rotate(-540deg) scale(.5)}48%{transform:translate(-90px,-60px) rotate(190deg) scale(1.1)}72%{transform:translate(20px,-25px) rotate(320deg) scale(.85)}88%{transform:translate(-8px,7px) rotate(370deg) scale(1.05)}100%{transform:translate(0,0) rotate(360deg) scale(1)}}@keyframes shadow{0%{transform:translate(calc(-50vw + 178px),calc(-50vh + 80px)) scale(.3);opacity:.1}48%{transform:translate(-90px,-60px) scale(1.3);opacity:.6}72%{transform:translate(20px,-25px) scale(.7);opacity:.3}100%{transform:translate(0,0) scale(1);opacity:.7}}@media(prefers-reduced-motion:reduce){.die.rolling,.shadow.rolling{animation:none}}
</style>
