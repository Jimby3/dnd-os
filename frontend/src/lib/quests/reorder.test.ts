import { describe, expect, it } from 'vitest';
import { dropIndex, moveDown, moveToIndex, moveUp } from './reorder';

describe('quest reordering', () => {
	const items = ['first', 'second', 'third'];

	it('moves an item up or down without changing the source', () => {
		expect(moveUp(items, 1)).toEqual(['second', 'first', 'third']);
		expect(moveDown(items, 1)).toEqual(['first', 'third', 'second']);
		expect(items).toEqual(['first', 'second', 'third']);
	});

	it('keeps moves inside the list', () => {
		expect(moveUp(items, 0)).toBe(items);
		expect(moveDown(items, 2)).toBe(items);
		expect(moveToIndex(items, -1, 1)).toBe(items);
	});

	it('converts a dragged item position to its final index', () => {
		expect(dropIndex(0, 2, true, 3)).toBe(2);
		expect(dropIndex(2, 0, false, 3)).toBe(0);
		expect(dropIndex(1, 1, true, 3)).toBe(1);
	});
});
