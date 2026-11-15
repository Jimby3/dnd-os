import process from 'node:process';
import type { RequestHandler } from './$types';

async function proxy(event: Parameters<RequestHandler>[0], method: 'PATCH' | 'DELETE'): Promise<Response> {
	const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
	const token = event.cookies.get('session');
	if (!token) return new Response('login required', { status: 401 });
	const body = method === 'PATCH' ? await event.request.text() : undefined;
	const response = await fetch(`${backend}/api/assets/${event.params.asset}${event.url.search}`, {
		method,
		headers:
			body === undefined
				? { Authorization: `Bearer ${token}` }
				: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
		body
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
}
export const PATCH: RequestHandler = (event) => proxy(event, 'PATCH');
export const DELETE: RequestHandler = (event) => proxy(event, 'DELETE');
