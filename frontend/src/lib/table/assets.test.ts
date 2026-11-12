import { describe, expect, it } from 'vitest';
import { filterAssets, type LibraryAsset } from './assets';

const assets: LibraryAsset[] = [
	{
		id: '1',
		name: 'Goblin Scout',
		kind: 'token',
		visibility: 'shared',
		image_url: '/one',
		favorite: true,
		can_delete: false
	},
	{
		id: '2',
		name: 'Arcane Burst',
		kind: 'effect',
		visibility: 'private',
		image_url: '/two',
		favorite: false,
		can_delete: true
	},
	{
		id: '3',
		name: 'Wooden Crate',
		kind: 'prop',
		visibility: 'shared',
		image_url: '/three',
		favorite: false,
		can_delete: false
	}
];

describe('asset library', () => {
	it('filters by name, kind, and favorites', () => {
		expect(filterAssets(assets, 'goblin', 'token').map((asset) => asset.id)).toEqual(['1']);
		expect(filterAssets(assets, '', '', true).map((asset) => asset.id)).toEqual(['1']);
		expect(filterAssets(assets, 'arcane', 'prop')).toEqual([]);
	});
});
