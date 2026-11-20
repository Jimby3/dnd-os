import { describe, expect, it } from 'vitest';
import { filterAssets, groupTokens, sortAssets, type LibraryAsset } from './assets';
import { dropCell, freeCell, type MapData } from './state';

const extra = {
	can_rename: false,
	thumb_url: '',
	grid_size: null,
	grid_offset_x: 0,
	grid_offset_y: 0,
	category: null,
	walls: 0
};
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
	it('sorts favorites first, then by name', () => {
		const maps = [assets[2], assets[1], assets[0]].map((a) => ({ ...a, kind: 'map' as const }));
		expect(sortAssets(maps).map((a) => a.id)).toEqual(['1', '2', '3']);
		expect(sortAssets(filterAssets(maps, 'CRA', 'map')).map((a) => a.id)).toEqual(['3']);
	});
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
		const builtinToken = (id: string, category: string | null) => ({
			...token(id, category),
			visibility: 'builtin'
		});
		const groups = groupTokens([
			builtinToken('a', 'monster'),
			builtinToken('b', 'hero'),
			builtinToken('c', null),
			token('d', null)
		]);
		expect(groups.map((g) => [g.label, g.items.map((t) => t.id)])).toEqual([
			['Heroes', ['b']],
			['Monsters', ['a']],
			['Uploads', ['d']]
		]);
		expect(groupTokens([builtinToken('c', null)])).toEqual([]);
	});
});

describe('prop drop cell', () => {
	const map = { url: '', width: 700, height: 700, grid: 70, feetPerGrid: 5 } as MapData;
	it('centres a size 1 prop on the cell under the pointer', () => {
		expect(dropCell(map, 150, 80)).toEqual({ x: 175, y: 105 });
		expect(dropCell(map, 699, 1)).toEqual({ x: 665, y: 35 });
	});
	it('centres a size 2 prop on the nearest grid corner, inside the map', () => {
		expect(dropCell(map, 150, 80, 2)).toEqual({ x: 140, y: 70 });
		expect(dropCell(map, 699, 1, 2)).toEqual({ x: 630, y: 70 });
	});
	it('moves a pressed prop to the nearest cell no prop covers', () => {
		expect(freeCell(map, 350, 350, [])).toEqual({ x: 385, y: 385 });
		expect(freeCell(map, 350, 350, [{ x: 385, y: 385, size: 1 }])).toEqual({ x: 315, y: 385 });
		expect(freeCell(map, 350, 350, [{ x: 350, y: 350, size: 2 }])).not.toMatchObject({ x: 385, y: 385 });
	});
});
