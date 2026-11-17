import { describe, expect, it } from 'vitest';
import { relativeTime } from './time';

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
