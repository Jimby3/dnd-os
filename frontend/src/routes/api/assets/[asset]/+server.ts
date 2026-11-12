import process from 'node:process';
import type { RequestHandler } from './$types';

export const DELETE: RequestHandler = async ({ params, cookies, url }) => {
	const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
	const token = cookies.get('session');
	if (!token) return new Response('login required', { status: 401 });
	const response = await fetch(`${backend}/api/assets/${params.asset}${url.search}`, {
		method: 'DELETE',
		headers: { Authorization: `Bearer ${token}` }
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};
