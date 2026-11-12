import process from 'node:process';
import type { RequestHandler } from './$types';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
function headers(token: string | undefined): Record<string, string> {
	return token ? { Authorization: `Bearer ${token}` } : {};
}

export const GET: RequestHandler = async ({ params, cookies }) => {
	const response = await fetch(`${backend}/api/campaigns/${params.id}/encounters`, {
		headers: headers(cookies.get('session'))
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};

export const POST: RequestHandler = async ({ params, cookies, request }) => {
	const response = await fetch(`${backend}/api/campaigns/${params.id}/encounters`, {
		method: 'POST',
		headers: { ...headers(cookies.get('session')), 'Content-Type': 'application/json' },
		body: await request.text()
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};
