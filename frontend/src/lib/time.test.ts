import { describe, expect, it } from 'vitest';
import { relativeTime, sessionDateTime, timeUntil } from './time';

const now = new Date('2026-11-16T12:00:00Z');
const ago = (seconds: number) => new Date(now.getTime() - seconds * 1000);

describe('relativeTime', () => {
	it('says just now under a minute, and for a future time', () => {
		expect(relativeTime(ago(30), now)).toBe('just now');
		expect(relativeTime(ago(-500), now)).toBe('just now');
	});
	it('counts minutes, hours, days, months, years', () => {
		expect(relativeTime(ago(5 * 60), now)).toBe('5 minutes ago');
		expect(relativeTime(ago(3 * 3600), now)).toBe('3 hours ago');
		expect(relativeTime(ago(3 * 86400), now)).toBe('3 days ago');
		expect(relativeTime(ago(86400), now)).toBe('yesterday');
		expect(relativeTime(ago(60 * 86400), now)).toBe('2 months ago');
		expect(relativeTime(ago(400 * 86400), now)).toBe('last year');
	});
});

it('shows the local date, clock and zone across the spring clock change', () => {
	const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	const before = sessionDateTime('2026-03-08T06:00:00Z');
	const after = sessionDateTime('2026-03-30T06:00:00Z');
	if (zone === 'America/Denver') {
		expect(before).toBe('Sat 7 Mar, 11:00 pm MST');
		expect(after).toBe('Mon 30 Mar, 12:00 am MDT');
	} else if (zone === 'Europe/London') {
		expect(before).toBe('Sun 8 Mar, 6:00 am GMT');
		expect(after).toBe('Mon 30 Mar, 7:00 am GMT+1');
	} else {
		expect(before).toMatch(/Mar, \d+:\d+ [ap]m \S+/);
	}
});

it('shows the time until a session', () => {
	expect(timeUntil('2026-03-08T06:00:00Z', new Date('2026-03-05T06:00:00Z'))).toBe('in 3 days');
});
