import process from 'node:process';
import type { RequestHandler } from './$types';

async function update(event: Parameters<RequestHandler>[0], method: 'PUT' | 'DELETE') {
	const token = event.cookies.get('session');
	if (!token) return new Response('login required', { status: 401 });
	const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
	const response = await fetch(`${backend}/api/assets/${event.params.asset}/favorite`, {
		method,
		headers: { Authorization: `Bearer ${token}` }
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? '' }
	});
}
export const PUT: RequestHandler = (event) => update(event, 'PUT');
export const DELETE: RequestHandler = (event) => update(event, 'DELETE');
