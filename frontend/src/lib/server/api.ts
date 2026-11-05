import process from 'node:process';

const backend = process.env.BACKEND_URL ?? 'http://backend:8080';

export async function api(path: string, token?: string, body?: unknown, clientIP?: string, method?: string) {
	const response = await fetch(`${backend}${path}`, {
		method: method ?? (body === undefined ? 'GET' : 'POST'),
		headers: {
			...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
			...(token ? { Authorization: `Bearer ${token}` } : {}),
			...(clientIP ? { 'X-Client-IP': clientIP } : {})
		},
		...(body === undefined ? {} : { body: JSON.stringify(body) })
	});
	const data = await response.json().catch(() => ({}));
	return { response, data };
}

export async function apiFile(path: string, token: string | undefined, form: FormData) {
	const response = await fetch(`${backend}${path}`, {
		method: 'POST',
		headers: token ? { Authorization: `Bearer ${token}` } : {},
		body: form
	});
	const data = await response.json().catch(() => ({}));
	return { response, data };
}

export function clientIP(request: Request, socketAddress: string) {
	return request.headers.get('cf-connecting-ip') ?? socketAddress;
}

export function requestOrigin(request: Request, fallback: URL) {
	return new URL(request.headers.get('origin') ?? fallback.origin);
}
