import { describe, expect, it } from 'vitest';
import { resizeLabelPosition } from './resizeLabel';

const label = { width: 100, height: 20 };
const canvas = { width: 1400, height: 860 };

describe('resizeLabelPosition', () => {
	it('keeps a central label above-left of the handle', () => {
		expect(resizeLabelPosition({ x: 700, y: 430 }, label, canvas, 800)).toEqual({
			x: 586,
			y: 396
		});
	});

	it('clamps a top-left handle to the gap', () => {
		expect(resizeLabelPosition({ x: 5, y: 5 }, label, canvas, 800)).toEqual({ x: 14, y: 14 });
	});

	it('keeps the whole label above the controls at the bottom-right', () => {
		expect(resizeLabelPosition({ x: 1400, y: 860 }, label, canvas, 800)).toEqual({
			x: 1286,
			y: 766
		});
	});

	it.each([
		{ x: -200, y: 430 },
		{ x: 1600, y: 430 },
		{ x: 700, y: -200 },
		{ x: 700, y: 1060 }
	])('keeps a label inside the canvas for an off-screen handle at $x, $y', (handle) => {
		const point = resizeLabelPosition(handle, label, canvas, 800);
		expect(point.x).toBeGreaterThanOrEqual(14);
		expect(point.y).toBeGreaterThanOrEqual(14);
		expect(point.x + label.width).toBeLessThanOrEqual(canvas.width - 14);
		expect(point.y + label.height).toBeLessThanOrEqual(800 - 14);
	});

	it('uses the Fit control top edge on a phone canvas', () => {
		const phone = { width: 390, height: 800 };
		expect(resizeLabelPosition({ x: 390, y: 760 }, label, phone, 700)).toEqual({
			x: 276,
			y: 666
		});
		expect(resizeLabelPosition({ x: 5, y: 5 }, label, phone, 700)).toEqual({ x: 14, y: 14 });
	});

	it('uses the current bottom limit, capped at the canvas height', () => {
		const handle = { x: 1400, y: 1000 };
		expect(resizeLabelPosition(handle, label, canvas, 700).y).toBe(666);
		expect(resizeLabelPosition(handle, label, canvas, 800).y).toBe(766);
		expect(resizeLabelPosition(handle, label, canvas, 1000).y).toBe(826);
	});

	it('normalizes upper limits to the gap when space is too small', () => {
		expect(resizeLabelPosition({ x: 390, y: 760 }, label, { width: 80, height: 30 }, 0)).toEqual({
			x: 14,
			y: 14
		});
	});
});
