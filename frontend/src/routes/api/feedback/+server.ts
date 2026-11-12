import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

const submissions = new Map<string, number[]>();
const windowMs = 60 * 60 * 1000;
const limit = 3;
let reservationSequence = 0;

function pagePath(value: unknown): string {
	if (typeof value !== 'string') return '/';
	try {
		const path = new URL(value, 'http://dnd-os.local').pathname;
		return path.replace(/^\/invite\/[^/]+/, '/invite/[token]');
	} catch {
		return '/';
	}
}

export const POST: RequestHandler = async ({ request, getClientAddress, url }) => {
	let body: unknown;
	try {
		body = await request.json();
	} catch {
		return json({ error: 'Send valid JSON.' }, { status: 400 });
	}
	if (!body || typeof body !== 'object' || !('feedback' in body) || typeof body.feedback !== 'string') {
		return json({ error: 'Enter feedback before sending.' }, { status: 400 });
	}
	const payload = body as { feedback: string; pagePath?: unknown };
	const feedback = payload.feedback.trim();
	if (!feedback || feedback.length > 2000) {
		return json({ error: 'Feedback must contain 1 to 2,000 characters.' }, { status: 400 });
	}

	const ip = getClientAddress();
	const now = Date.now();
	for (const [address, times] of submissions) {
		if (!times.some((time) => now - time < windowMs)) submissions.delete(address);
	}
	const recent = (submissions.get(ip) ?? []).filter((time) => now - time < windowMs);
	if (recent.length >= limit) {
		submissions.set(ip, recent);
		return json({ error: 'You reached the feedback limit. Try again in an hour.' }, { status: 429 });
	}
	const reservation = now + (++reservationSequence % 1000) / 1000;
	recent.push(reservation);
	submissions.set(ip, recent);

	const token = process.env.GITHUB_FEEDBACK_TOKEN;
	if (!token) {
		submissions.set(
			ip,
			(submissions.get(ip) ?? []).filter((time) => time !== reservation)
		);
		return json({ error: 'Feedback is unavailable right now.' }, { status: 503 });
	}

	const title = feedback.split('\n', 1)[0].slice(0, 120);
	const path = pagePath(url.origin + (typeof payload.pagePath === 'string' ? payload.pagePath : '/'));
	try {
		const response = await fetch('https://api.github.com/repos/Jimby3/backlog/issues', {
			method: 'POST',
			headers: {
				Accept: 'application/vnd.github+json',
				Authorization: `Bearer ${token}`,
				'X-GitHub-Api-Version': '2022-11-28',
				'Content-Type': 'application/json'
			},
			body: JSON.stringify({
				title,
				body: `Feedback:\n\n${feedback}\n\nPage: ${path}`,
				labels: ['project/dnd-os', 'status/open']
			})
		});
		if (!response.ok) throw new Error('GitHub issue creation failed');
		return json({ ok: true });
	} catch {
		submissions.set(
			ip,
			(submissions.get(ip) ?? []).filter((time) => time !== reservation)
		);
		return json({ error: 'Feedback could not be sent. Try again later.' }, { status: 502 });
	}
};
