import {
	Brush,
	Copy,
	Dices,
	MessageCircle,
	MessageSquareLock,
	Move,
	MousePointer2,
	Pencil,
	Ruler,
	ScrollText,
	Swords
} from '@lucide/svelte';
import type { Component } from 'svelte';

// Player capabilities a DM can set. Keep in step with `Known` in backend/room/perms.go.
// The parity test in permissions.test.ts fails when the two lists differ.
export type Permission = {
	key: string;
	label: string;
	description: string;
	group: string;
	icon: Component;
};

export const permissions: Permission[] = [
	{
		key: 'token.move',
		label: 'Move tokens',
		description: 'Players can move their own tokens.',
		group: 'Map',
		icon: Move
	},
	{
		key: 'token.edit',
		label: 'Edit own tokens',
		description: 'Players can rename, resize, and set conditions on their tokens.',
		group: 'Map',
		icon: Pencil
	},
	{
		key: 'token.create',
		label: 'Duplicate and delete own tokens',
		description: 'Players can copy and remove their tokens.',
		group: 'Map',
		icon: Copy
	},
	{
		key: 'map.measure',
		label: 'Measure',
		description: 'Players can measure distances on the map.',
		group: 'Map',
		icon: Ruler
	},
	{
		key: 'map.pointer',
		label: 'Point',
		description: 'Players can show a pointer and ping the map.',
		group: 'Map',
		icon: MousePointer2
	},
	{ key: 'drawing', label: 'Draw', description: 'Players can draw on the map.', group: 'Map', icon: Brush },
	{
		key: 'dice.roll',
		label: 'Roll dice',
		description: 'Players can roll dice at the table.',
		group: 'Dice and combat',
		icon: Dices
	},
	{
		key: 'combat',
		label: 'Combat tracker',
		description: 'Players can edit their own entries in the initiative list.',
		group: 'Dice and combat',
		icon: Swords
	},
	{
		key: 'quest.status',
		label: 'Quest status',
		description: 'Players can change the status of quests.',
		group: 'Story',
		icon: ScrollText
	},
	{
		key: 'chat',
		label: 'Group chat',
		description: 'Players can send messages to everyone.',
		group: 'Chat',
		icon: MessageCircle
	},
	{
		key: 'chat.private',
		label: 'Private messages',
		description: 'Players can whisper to one person.',
		group: 'Chat',
		icon: MessageSquareLock
	}
];

export const groups = [...new Set(permissions.map((permission) => permission.group))];

export type Perms = {
	defaults: Record<string, boolean>;
	overrides: Record<string, Record<string, boolean>>;
};
export type Choice = 'default' | 'allow' | 'deny';

const labels = Object.fromEntries(permissions.map((permission) => [permission.key, permission.label]));

// A missing default means allowed, as in the backend.
export const isOn = (perms: Perms, key: string) => perms.defaults[key] ?? true;

export const choiceOf = (perms: Perms, account: string, key: string): Choice => {
	const value = perms.overrides[account]?.[key];
	return value === undefined ? 'default' : value ? 'allow' : 'deny';
};

export const setDefault = (perms: Perms, key: string, on: boolean): Perms => ({
	...perms,
	defaults: { ...perms.defaults, [key]: on }
});

// "default" removes the override key. An account with no overrides left is dropped.
export const setChoice = (perms: Perms, account: string, key: string, choice: Choice): Perms => {
	const mine = { ...perms.overrides[account] };
	if (choice === 'default') delete mine[key];
	else mine[key] = choice === 'allow';
	const overrides = { ...perms.overrides };
	if (Object.keys(mine).length) overrides[account] = mine;
	else delete overrides[account];
	return { ...perms, overrides };
};

export const resetPlayer = (perms: Perms, account: string): Perms => {
	const overrides = { ...perms.overrides };
	delete overrides[account];
	return { ...perms, overrides };
};

export const summary = (perms: Perms, account: string): string => {
	const parts = (['deny', 'allow'] as const)
		.map((choice) => ({
			choice,
			names: permissions
				.filter((permission) => choiceOf(perms, account, permission.key) === choice)
				.map((permission) => labels[permission.key])
		}))
		.filter((part) => part.names.length)
		.map((part) => `${part.choice === 'deny' ? 'Deny' : 'Allow'}: ${part.names.join(', ')}`);
	return parts.length ? parts.join(' · ') : 'Follows defaults';
};
