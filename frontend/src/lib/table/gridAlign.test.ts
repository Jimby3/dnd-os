import { describe, expect, it } from 'vitest';
import { fitGrid, lines, nudge, wrap } from './gridAlign';

describe('fitGrid', () => {
	it('derives spacing and offset from a box over printed cells', () => {
		expect(fitGrid({ left: 135, top: 52, width: 280 }, 4)).toEqual({ grid: 70, offsetX: 65, offsetY: 52 });
	});
	it('rejects an empty box or a bad cell count', () => {
		expect(fitGrid({ left: 0, top: 0, width: 0 }, 3)).toBeNull();
		expect(fitGrid({ left: 0, top: 0, width: 100 }, 0)).toBeNull();
		expect(fitGrid({ left: 0, top: 0, width: 100 }, 2.5)).toBeNull();
	});
	it('keeps offsets inside one cell', () => {
		const fit = fitGrid({ left: 140, top: 0, width: 70 }, 1)!;
		expect(fit.offsetX).toBe(0);
	});
});

describe('nudge and wrap', () => {
	it('wraps offsets at both ends', () => {
		const fit = { grid: 10, offsetX: 9, offsetY: 0 };
		expect(nudge(fit, 2, -1)).toEqual({ grid: 10, offsetX: 1, offsetY: 9 });
		expect(wrap(-0.001, 10)).toBe(0);
	});
});

describe('lines', () => {
	it('starts at the offset', () => {
		expect(lines(100, 30, 10)).toEqual([10, 40, 70, 100]);
		expect(lines(100, 0, 0)).toEqual([]);
	});
});
