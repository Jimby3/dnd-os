import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { POST } from './+server';
import { handle } from '../../../hooks.server';

function requestEvent(feedback: unknown, ip = '192.0.2.1', pagePath = '/'): Parameters<typeof POST>[0] {
	return {
		request: new Request('http://localhost/api/feedback', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(feedback)
		}),
		getClientAddress: () => ip,
		url: new URL(`http://localhost${pagePath}`)
	} as Parameters<typeof POST>[0];
}

describe('feedback endpoint', () => {
	const fetchMock = vi.fn();
	const oldToken = process.env.GITHUB_FEEDBACK_TOKEN;

	beforeEach(() => {
		process.env.GITHUB_FEEDBACK_TOKEN = 'test-token';
		fetchMock.mockReset().mockResolvedValue(new Response('{}', { status: 201 }));
		vi.stubGlobal('fetch', fetchMock);
	});
	afterEach(() => {
		if (oldToken === undefined) delete process.env.GITHUB_FEEDBACK_TOKEN;
		else process.env.GITHUB_FEEDBACK_TOKEN = oldToken;
		vi.unstubAllGlobals();
	});

	it('rejects empty, malformed, and long feedback', async () => {
		const empty = await POST(requestEvent({ feedback: '  ' }));
		const long = await POST(requestEvent({ feedback: 'x'.repeat(2001) }));
		const malformed = await POST(requestEvent(null));
		expect(empty.status).toBe(400);
		expect(long.status).toBe(400);
		expect(malformed.status).toBe(400);
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('redirects guests to login and creates a labeled issue with a masked path', async () => {
		const resolve = vi.fn(async () => new Response('ok'));
		const event = {
			cookies: { get: () => undefined },
			locals: {},
			url: new URL('http://localhost/api/feedback'),
			request: new Request('http://localhost/api/feedback', { method: 'POST' })
		} as never;
		await expect(handle({ event, resolve } as never)).rejects.toMatchObject({
			status: 303,
			location: '/login'
		});
		expect(resolve).not.toHaveBeenCalled();

		const response = await POST(
			requestEvent({ feedback: 'A bug\nDetails', pagePath: '/invite/secret?token=hidden' }, '192.0.2.2')
		);
		expect(response.status).toBe(200);
		const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
		expect(url).toBe('https://api.github.com/repos/Jimby3/backlog/issues');
		expect(new Headers(init.headers).get('authorization')).toBe('Bearer test-token');
		const payload = JSON.parse(String(init.body));
		expect(payload).toEqual({
			title: 'A bug',
			body: 'Feedback:\n\nA bug\nDetails\n\nPage: /invite/[token]',
			labels: ['project/dnd-os', 'status/open']
		});
		expect(JSON.stringify(await response.json())).not.toContain('test-token');
	});

	it('limits successful submissions by IP and does not spend a slot on GitHub failure', async () => {
		fetchMock.mockRejectedValueOnce(new Error('offline'));
		const ip = '192.0.2.3';
		expect((await POST(requestEvent({ feedback: 'retry' }, ip))).status).toBe(502);
		for (let i = 0; i < 3; i++)
			expect((await POST(requestEvent({ feedback: `ok ${i}` }, ip))).status).toBe(200);
		expect((await POST(requestEvent({ feedback: 'limited' }, ip))).status).toBe(429);
		expect(fetchMock).toHaveBeenCalledTimes(4);
	});

	it('returns a safe error when the server token is missing', async () => {
		delete process.env.GITHUB_FEEDBACK_TOKEN;
		const response = await POST(requestEvent({ feedback: 'hello' }, '192.0.2.4'));
		expect(response.status).toBe(503);
		expect(fetchMock).not.toHaveBeenCalled();
	});
});
