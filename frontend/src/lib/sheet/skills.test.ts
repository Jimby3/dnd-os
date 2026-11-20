import { describe, expect, it } from 'vitest';
import { SKILLS, nextRank } from './skills.ts';

describe('skills', () => {
	it('cycles none, proficient, expertise, none', () => {
		expect([0, 1, 2].map(nextRank)).toEqual([1, 2, 0]);
	});
	it('lists 18 skills', () => {
		expect(SKILLS).toHaveLength(18);
	});
});
