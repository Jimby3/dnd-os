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
