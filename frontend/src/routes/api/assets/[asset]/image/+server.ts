import process from 'node:process';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ params, cookies, url }) => {
	const backend = process.env.BACKEND_URL ?? 'http://backend:8080';
	const token = cookies.get('session');
	if (!token) return new Response('login required', { status: 401 });
	const response = await fetch(`${backend}/api/assets/${params.asset}/image${url.search}`, {
		headers: { Authorization: `Bearer ${token}` },
		redirect: 'manual'
	});
	const headers = new Headers();
	for (const name of ['content-type', 'cache-control', 'location', 'x-content-type-options']) {
		const value = response.headers.get(name);
		if (value) headers.set(name, value);
	}
	return new Response(response.body, { status: response.status, headers });
};
