import process from 'node:process';
import type { Cookies } from '@sveltejs/kit';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';

/** Forwards the request to the backend with the session token and returns the backend's answer unchanged. */
export async function proxy(
	event: { cookies: Cookies; request: Request },
	path: string,
	method = event.request.method
) {
	const token = event.cookies.get('session');
	const hasBody = method !== 'GET' && method !== 'HEAD';
	const response = await fetch(`${backend}${path}`, {
		method,
		headers: {
			...(token ? { Authorization: `Bearer ${token}` } : {}),
			...(hasBody ? { 'Content-Type': 'application/json' } : {})
		},
		body: hasBody ? await event.request.text() : undefined
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
}
