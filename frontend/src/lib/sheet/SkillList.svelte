<script lang="ts">
	import ProfDot from './ProfDot.svelte';
	import { signed } from './modifiers.ts';
	import type { SheetStore } from './sheet.svelte.ts';
	import { ABILITIES, SKILLS, nextRank } from './skills.ts';

	let { store, readonly }: { store: SheetStore; readonly: boolean } = $props();
	const abbr = (key: string) => ABILITIES.find((a) => a.key === key)?.abbr;
	const rank = (key: string) => store.data.skill_proficiencies?.[key] ?? 0;

	function cycle(key: string) {
		store.data.skill_proficiencies = { ...store.data.skill_proficiencies, [key]: nextRank(rank(key)) };
		store.touch();
	}
</script>

<ul class="skills" aria-label="Skills">
	{#each SKILLS as skill (skill.key)}
		<li>
			<ProfDot rank={rank(skill.key)} label={skill.label} {readonly} onclick={() => cycle(skill.key)} />
			<span class="name">{skill.label}</span>
			<span class="ability">{abbr(skill.ability)}</span>
			<span class="total">{signed(store.modifiers.skills[skill.key])}</span>
		</li>
	{/each}
</ul>
<p class="passive">
	Passive Perception <strong>{10 + store.modifiers.skills.perception}</strong>
</p>

<style>
	.skills {
		display: grid;
		grid-auto-flow: column;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		grid-template-rows: repeat(9, auto);
		column-gap: var(--space-5);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto 2.5rem;
		align-items: center;
		gap: var(--space-2);
		border-bottom: 1px solid var(--line);
	}
	.ability {
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.total {
		font-weight: var(--weight-medium);
		font-variant-numeric: tabular-nums;
		text-align: end;
	}
	.passive {
		margin: var(--space-3) 0 0;
		color: var(--ink-muted);
	}
	.passive strong {
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	@media (max-width: 720px) {
		.skills {
			grid-auto-flow: row;
			grid-template-columns: 1fr;
			grid-template-rows: none;
		}
	}
</style>
