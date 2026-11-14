import { describe, expect, it } from 'vitest';
import { dropCell, newToken, uniqueName, type MapData } from './state';

const named = (...names: string[]) => names.map((name) => ({ name }));

describe('uniqueName', () => {
	it('keeps a new name', () => expect(uniqueName('Goblin', named('Orc'))).toBe('Goblin'));
	it('numbers the second copy 2', () => expect(uniqueName('Goblin', named('Goblin'))).toBe('Goblin 2'));
	it('counts past used numbers', () =>
		expect(uniqueName('Goblin', named('Goblin', 'Goblin 2', 'Goblin 3'))).toBe('Goblin 4'));
	it('fills the lowest gap', () =>
		expect(uniqueName('Goblin', named('Goblin', 'Goblin 3'))).toBe('Goblin 2'));
	it('does not confuse a prefix', () => expect(uniqueName('Gob', named('Goblin'))).toBe('Gob'));
});

describe('dropCell', () => {
	const map: MapData = { url: 'm', width: 700, height: 350, grid: 70, feetPerGrid: 5, snap: true };
	it('returns the center of the cell under the point', () =>
		expect(dropCell(map, 100, 20)).toEqual({ x: 105, y: 35 }));
	it('uses the grid offset', () =>
		expect(dropCell({ ...map, gridOffsetX: 20, gridOffsetY: 10 }, 15, 85)).toEqual({ x: 55, y: 115 }));
	it('keeps the cell on the map', () => expect(dropCell(map, 699, 349)).toEqual({ x: 665, y: 315 }));
	it('keeps the point when snap is off', () =>
		expect(dropCell({ ...map, snap: false }, 101, 22)).toEqual({ x: 101, y: 22 }));
});

describe('newToken', () => {
	it('asks for a free cell only when told to', () => {
		expect(newToken({ name: 'A', image: '/a.svg' }, 1, 2)).not.toHaveProperty('free');
		expect(newToken({ name: 'A', image: '/a.svg', asset_id: 'x' }, 1, 2, true)).toMatchObject({
			free: true,
			asset_id: 'x',
			x: 1,
			y: 2
		});
	});
});
