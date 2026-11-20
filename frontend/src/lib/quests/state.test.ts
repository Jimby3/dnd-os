import { describe, expect, it } from 'vitest';
import { progressText, snapshot } from './state';

describe('quest state helpers', () => {
	it('formats objective progress', () => {
		expect(progressText(2, 5)).toBe('2 of 5');
		expect(progressText(0, 0)).toBe('0 of 0');
	});

	it('restores the saved value after an optimistic update', () => {
		const quests = [{ id: 'quest-1', status: 'active' }];
		const revert = snapshot(quests);
		quests[0].status = 'completed';
		expect(revert()).toEqual([{ id: 'quest-1', status: 'active' }]);
	});
});
