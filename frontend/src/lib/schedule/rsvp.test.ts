import { describe, expect, it } from 'vitest';
import { rsvpSummary } from './rsvp';

describe('rsvpSummary', () => {
	it('counts each answer and the members who have not answered', () => {
		expect(
			rsvpSummary(
				[
					{ account_id: 'a', display_name: 'Dana', response: 'yes' },
					{ account_id: 'b', display_name: 'Pat', response: 'no' },
					{ account_id: 'c', display_name: 'Kai', response: 'maybe' }
				],
				4
			)
		).toBe("1 going · 1 maybe · 1 can't make it · 1 not answered");
	});
	it('omits empty groups', () => {
		expect(rsvpSummary([], 2)).toBe('2 not answered');
	});
});
