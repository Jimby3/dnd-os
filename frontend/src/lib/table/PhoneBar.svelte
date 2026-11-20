<script lang="ts">
	import { Crown, Dices, MessageSquare, Swords, UserRound } from '@lucide/svelte';
	import { toolIcons } from './ToolBar.svelte';
	import { tools, type ToolId } from './tools';

	// The phone bottom bar. Each button opens one sheet. A second tap closes it.
	export type Sheet = 'tools' | 'dice' | 'chat' | 'character' | 'initiative' | 'dm';
	let {
		role,
		tool,
		sheet = $bindable(),
		unread,
		fighting,
		canRoll,
		dmTab,
		startCombat
	}: {
		role: string;
		tool: ToolId;
		sheet: Sheet | null;
		unread: number;
		fighting: boolean;
		/** Shows the Character button: the viewer has a sheet to roll from. */
		canRoll: boolean;
		/** The DM sheet shows this DM panel. */
		dmTab: string;
		startCombat: () => void;
	} = $props();
	let dm = $derived(role === 'dm');
	let toolName = $derived(tools.find((t) => t.id === tool)?.label ?? '');
	let items = $derived([
		{ id: 'tools', label: 'Tools', name: `Tools, ${toolName} active`, icon: toolIcons[tool] },
		{ id: 'dice', label: 'Dice', name: 'Dice', icon: Dices },
		{ id: 'chat', label: 'Chat', name: unread ? `Chat, ${unread} unread` : 'Chat', icon: MessageSquare },
		...(canRoll ? [{ id: 'character', label: 'Character', name: 'Character', icon: UserRound }] : []),
		...(fighting
			? [
					{
						id: 'initiative',
						label: dm ? 'Initiative' : 'Turn',
						name: dm ? 'Initiative' : 'Turn',
						icon: Swords
					}
				]
			: dm
				? [{ id: 'start', label: 'Combat', name: 'Start combat', icon: Swords }]
				: []),
		...(dm ? [{ id: 'dm', label: 'DM', name: 'DM panels', icon: Crown }] : [])
	]);
	// Roving focus: one tab stop, arrow keys move between buttons.
	let focus = $state(0);
	function arrows(e: KeyboardEvent) {
		const n = items.length;
		const next = { ArrowRight: focus + 1, ArrowLeft: focus - 1, Home: 0, End: n - 1 }[e.key];
		if (next === undefined) return;
		e.preventDefault();
		focus = (next + n) % n;
		(e.currentTarget as HTMLElement).querySelectorAll('button')[focus]?.focus();
	}
</script>

<div class="bar" role="toolbar" aria-label="Table controls" tabindex="-1" onkeydown={arrows}>
	{#each items as item, i (item.id)}
		<button
			type="button"
			id="bar-{item.id}"
			tabindex={i === focus ? 0 : -1}
			aria-label={item.name}
			aria-expanded={item.id === 'start' ? undefined : sheet === item.id}
			aria-controls={item.id === 'start' ? undefined : `panel-${item.id === 'dm' ? dmTab : item.id}`}
			onfocus={() => (focus = i)}
			onclick={() => {
				if (item.id === 'start') startCombat();
				else sheet = sheet === item.id ? null : (item.id as Sheet);
			}}
		>
			<span class="icon"
				><item.icon size={22} aria-hidden="true" />{#if item.id === 'chat' && unread}<b
						class="badge"
						aria-hidden="true">{unread > 99 ? '99+' : unread}</b
					>{/if}</span
			>
			<span class="label" aria-hidden="true">{item.label}</span>
		</button>
	{/each}
</div>

<style>
	.bar {
		display: flex;
		flex: 1;
		gap: var(--space-1);
		min-height: var(--table-bar-height);
		padding: var(--space-1);
		border: 1px solid var(--surface-table-line);
		border-radius: var(--radius-lg);
		background: var(--table-panel);
		backdrop-filter: var(--table-blur);
		box-shadow: var(--table-shadow);
	}
	button {
		display: flex;
		flex: 1 1 0;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: calc(var(--space-1) / 2);
		min-width: 0;
		min-height: var(--tap);
		padding: var(--space-1) 0;
		border-radius: var(--radius-md);
		background: none;
		color: var(--table-ink-muted);
		font: var(--weight-medium) var(--text-xs) / 1.1 var(--font);
	}
	button[aria-expanded='true'] {
		background: var(--table-accent);
		color: var(--table-on-accent);
	}
	@media (hover: hover) {
		button:hover:not([aria-expanded='true']) {
			background: var(--table-control);
			color: var(--table-ink);
		}
	}
	.icon {
		position: relative;
		display: grid;
	}
	.label {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.badge {
		position: absolute;
		inset-block-start: 0;
		inset-inline-end: 0;
		translate: 60% -40%;
		min-width: 1.15rem;
		padding: 0 var(--space-1);
		border: 2px solid var(--surface-table-raised);
		border-radius: var(--radius-pill);
		background: var(--table-accent-bright);
		color: var(--table-on-accent);
		font: var(--weight-bold) var(--text-xs) / 1rem var(--font);
		text-align: center;
	}
</style>
