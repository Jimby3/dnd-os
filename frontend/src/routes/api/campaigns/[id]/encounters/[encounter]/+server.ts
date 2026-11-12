import process from 'node:process';
import type { RequestHandler } from './$types';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
function headers(token: string | undefined): Record<string, string> {
	return token ? { Authorization: `Bearer ${token}` } : {};
}
async function proxy(event: Parameters<RequestHandler>[0], method: string): Promise<Response> {
	const body = method === 'PATCH' ? await event.request.text() : undefined;
	const response = await fetch(
		`${backend}/api/campaigns/${event.params.id}/encounters/${event.params.encounter}`,
		{
			method,
			headers:
				body === undefined
					? headers(event.cookies.get('session'))
					: { ...headers(event.cookies.get('session')), 'Content-Type': 'application/json' },
			body
		}
	);
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
}
export const PUT: RequestHandler = (event) => proxy(event, 'PUT');
export const PATCH: RequestHandler = (event) => proxy(event, 'PATCH');
export const DELETE: RequestHandler = (event) => proxy(event, 'DELETE');
