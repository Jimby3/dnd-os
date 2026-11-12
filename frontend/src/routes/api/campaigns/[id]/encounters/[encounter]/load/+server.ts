import process from 'node:process';
import type { RequestHandler } from './$types';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
export const POST: RequestHandler = async ({ params, cookies }) => {
	const token = cookies.get('session');
	const response = await fetch(`${backend}/api/campaigns/${params.id}/encounters/${params.encounter}/load`, {
		method: 'POST',
		headers: token ? { Authorization: `Bearer ${token}` } : {}
	});
	return new Response(response.body, {
		status: response.status,
		headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' }
	});
};
