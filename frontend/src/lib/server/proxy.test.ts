import { afterEach, expect, it, vi } from 'vitest';
import { proxy } from './proxy.ts';

afterEach(() => vi.unstubAllGlobals());

const event = (method: string, body?: string) => ({
	cookies: { get: () => 'tok' } as never,
	request: new Request('http://x/api', { method, body })
});

it('sends the session token and passes the status and body through', async () => {
	const fetchMock = vi.fn(async () => new Response('{"error":"stale"}', { status: 409 }));
	vi.stubGlobal('fetch', fetchMock);
	const response = await proxy(event('PUT', '{"revision":1}'), '/api/characters/1', 'PUT');
	const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
	expect(url).toMatch(/\/api\/characters\/1$/);
	expect(init.method).toBe('PUT');
	expect(init.body).toBe('{"revision":1}');
	expect((init.headers as Record<string, string>).Authorization).toBe('Bearer tok');
	expect(response.status).toBe(409);
	expect(await response.json()).toEqual({ error: 'stale' });
});

it('sends no body on GET', async () => {
	const fetchMock = vi.fn(async () => new Response('{}'));
	vi.stubGlobal('fetch', fetchMock);
	await proxy(event('GET'), '/api/characters/1');
	expect((fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1].body).toBeUndefined();
});
