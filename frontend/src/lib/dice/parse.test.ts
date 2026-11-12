import { describe, expect, it } from 'vitest';
import { buildExpression, parseExpression } from './parse';

describe('parseExpression', () => {
	it('parses plain, counted, modified and mixed dice', () => {
		expect(parseExpression('d20')).toEqual({ dice: [20], modifier: 0, mode: '' });
		expect(parseExpression(' 2d6+3 ')).toEqual({ dice: [6, 6], modifier: 3, mode: '' });
		expect(parseExpression('20d100-100')?.dice.length).toBe(20);
		expect(parseExpression('2d20+d6-1')).toEqual({ dice: [20, 20, 6], modifier: -1, mode: '' });
	});
	it('turns adv and dis into 2d20', () => {
		expect(parseExpression('d20+5', 'adv')).toEqual({ dice: [20, 20], modifier: 5, mode: 'adv' });
		expect(parseExpression('1d20', 'dis')?.dice).toEqual([20, 20]);
		expect(parseExpression('2d20kh1')?.mode).toBe('adv');
		expect(parseExpression('2d20kl1-2')).toEqual({ dice: [20, 20], modifier: -2, mode: 'dis' });
	});
	it('re-parses a stored roll for roll again', () => {
		// History rows store the expression and the mode the server returned.
		expect(parseExpression('2d20kh1+5', 'adv')).toEqual({ dice: [20, 20], modifier: 5, mode: 'adv' });
		expect(parseExpression('2d6+1d8-1', '')?.dice).toEqual([6, 6, 8]);
	});
	it('rejects what the server rejects', () => {
		for (const bad of [
			'',
			'd1',
			'd101',
			'0d6',
			'21d6',
			'10d6+11d4',
			'2d6+101',
			'd6+',
			'2d6+1+2',
			'2 d6',
			'2d6kh1',
			'3d20kh1',
			'2d20+d6kh1'
		])
			expect(parseExpression(bad), bad).toBeNull();
		expect(parseExpression('d6', 'adv')).toBeNull();
		expect(parseExpression('d20+d6', 'adv')).toBeNull();
		expect(parseExpression('2d20kh1', 'dis')).toBeNull();
		expect(parseExpression('3d20', 'adv')).toBeNull();
	});
	it('builds expressions from a pool, largest die first', () => {
		expect(buildExpression({ 20: 1 }, 0)).toBe('1d20');
		expect(buildExpression({ 6: 1, 20: 2 }, 3)).toBe('2d20+1d6+3');
		expect(buildExpression({ 8: 1, 4: 0 }, -1)).toBe('1d8-1');
		expect(buildExpression({}, 5)).toBe('');
	});
});
