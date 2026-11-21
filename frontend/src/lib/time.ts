const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });
const steps: [limit: number, size: number, unit: Intl.RelativeTimeFormatUnit][] = [
	[3600, 60, 'minute'],
	[86400, 3600, 'hour'],
	[2592000, 86400, 'day'],
	[31536000, 2592000, 'month'],
	[Infinity, 31536000, 'year']
];

/** "3 days ago", "yesterday", "just now". A time ahead of `now` counts as now. */
export function relativeTime(date: Date | string, now = new Date()) {
	const seconds = Math.floor((now.getTime() - new Date(date).getTime()) / 1000);
	if (seconds < 60) return 'just now';
	const [, size, unit] = steps.find(([limit]) => seconds < limit)!;
	return relative.format(-Math.floor(seconds / size), unit);
}

/** The exact time in the viewer's time zone, for a title attribute. */
export const localDateTime = (date: Date | string) =>
	new Date(date).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

const sessionDate = new Intl.DateTimeFormat('en-GB', {
	weekday: 'short',
	day: 'numeric',
	month: 'short'
});
const sessionClock = new Intl.DateTimeFormat('en-US', {
	hour: 'numeric',
	minute: '2-digit',
	hour12: true,
	timeZoneName: 'short'
});

export function sessionZone(date: Date) {
	return sessionClock.formatToParts(date).find((part) => part.type === 'timeZoneName')!.value;
}

export function sessionTime(date: Date | string) {
	return sessionClock
		.formatToParts(new Date(date))
		.map((part) => (part.type === 'dayPeriod' ? part.value.toLowerCase() : part.value))
		.join('')
		.replaceAll('\u202f', ' ');
}

export function sessionDateTime(date: Date | string) {
	return `${sessionDate.format(new Date(date))}, ${sessionTime(date)}`;
}

export function timeUntil(date: Date | string, now = new Date()) {
	const seconds = Math.floor((new Date(date).getTime() - now.getTime()) / 1000);
	if (seconds < 60) return 'Starting now';
	const [, size, unit] = steps.find(([limit]) => seconds < limit)!;
	return new Intl.RelativeTimeFormat('en', { numeric: 'always' }).format(Math.floor(seconds / size), unit);
}
