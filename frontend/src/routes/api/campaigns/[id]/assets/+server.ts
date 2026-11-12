import process from 'node:process';
import type { RequestHandler } from './$types';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
function auth(token: string | undefined): Record<string, string> {
	return token ? { Authorization: `Bearer ${token}` } : {};
}

export const GET: RequestHandler = async ({ params, cookies, url }) => {
	const response = await fetch(`${backend}/api/campaigns/${params.id}/assets${url.search}`, {
		headers: auth(cookies.get('session'))
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};

export const POST: RequestHandler = async ({ params, cookies, request }) => {
	const response = await fetch(`${backend}/api/campaigns/${params.id}/assets`, {
		method: 'POST',
		headers: auth(cookies.get('session')),
		body: await request.formData()
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};
