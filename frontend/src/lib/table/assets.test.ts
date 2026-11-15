import { describe, expect, it } from 'vitest';
import { filterAssets, groupTokens, type LibraryAsset } from './assets';

const extra = { thumb_url: '', grid_size: null, grid_offset_x: 0, grid_offset_y: 0, category: null };
const assets: LibraryAsset[] = [
	{
		id: '1',
		name: 'Goblin Scout',
		kind: 'token',
		visibility: 'shared',
		image_url: '/one',
		favorite: true,
		can_delete: false,
		...extra
	},
	{
		id: '2',
		name: 'Arcane Burst',
		kind: 'effect',
		visibility: 'private',
		image_url: '/two',
		favorite: false,
		can_delete: true,
		...extra
	},
	{
		id: '3',
		name: 'Wooden Crate',
		kind: 'prop',
		visibility: 'shared',
		image_url: '/three',
		favorite: false,
		can_delete: false,
		...extra
	}
];

describe('asset library', () => {
	it('filters by name, kind, and favorites', () => {
		expect(filterAssets(assets, 'goblin', 'token').map((asset) => asset.id)).toEqual(['1']);
		expect(filterAssets(assets, '', '', true).map((asset) => asset.id)).toEqual(['1']);
		expect(filterAssets(assets, 'arcane', 'prop')).toEqual([]);
	});
	it('groups tokens into heroes and monsters', () => {
		const token = (id: string, category: string | null): LibraryAsset => ({
			...assets[0],
			id,
			category
		});
		const groups = groupTokens([token('a', 'monster'), token('b', 'hero'), token('c', null)]);
		expect(groups.map((g) => [g.label, g.items.map((t) => t.id)])).toEqual([
			['Heroes', ['b']],
			['Monsters', ['a']]
		]);
		expect(groupTokens([token('c', null)])).toEqual([]);
	});
});
