import { describe, expect, it } from 'vitest';
import { buildExpression, diceSides, parseExpression } from './parse';

describe('parseExpression', () => {
	it('parses plain, counted and modified dice', () => {
		expect(parseExpression('d20')).toEqual({ count: 1, sides: 20, modifier: 0, mode: '' });
		expect(parseExpression(' 2d6+3 ')).toEqual({ count: 2, sides: 6, modifier: 3, mode: '' });
		expect(parseExpression('20d100-100')?.count).toBe(20);
	});
	it('turns adv and dis into 2d20', () => {
		expect(parseExpression('d20+5', 'adv')).toEqual({ count: 2, sides: 20, modifier: 5, mode: 'adv' });
		expect(diceSides(parseExpression('1d20', 'dis')!)).toEqual([20, 20]);
		expect(parseExpression('2d20kh1')?.mode).toBe('adv');
		expect(parseExpression('2d20kl1-2')).toEqual({ count: 2, sides: 20, modifier: -2, mode: 'dis' });
	});
	it('rejects what the server rejects', () => {
		for (const bad of ['', 'd1', 'd101', '0d6', '21d6', '2d6+101', 'd6+d4', '2d6+1+2', '2 d6', '2d6kh1', '3d20kh1'])
			expect(parseExpression(bad), bad).toBeNull();
		expect(parseExpression('d6', 'adv')).toBeNull();
		expect(parseExpression('2d20kh1', 'dis')).toBeNull();
		expect(parseExpression('3d20', 'adv')).toBeNull();
	});
	it('builds expressions', () => {
		expect(buildExpression(1, 20, 0)).toBe('1d20');
		expect(buildExpression(2, 6, 3)).toBe('2d6+3');
		expect(buildExpression(1, 8, -1)).toBe('1d8-1');
	});
});
