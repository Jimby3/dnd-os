import { redirect } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { api } from './lib/server/api';

export const handle: Handle = async ({ event, resolve }) => {
	const token = event.cookies.get('session');
	event.locals.user = undefined;
	if (token) {
		const { response, data } = await api('/api/me', token);
		if (response.ok) event.locals.user = data;
		else event.cookies.delete('session', { path: '/' });
	}
	const isPublic =
		event.url.pathname === '/login' ||
		event.url.pathname.startsWith('/invite/') ||
		event.url.pathname === '/api/feedback';
	if (!event.locals.user && !isPublic) redirect(303, '/login');
	if (event.locals.user && event.url.pathname === '/login') redirect(303, '/');
	return resolve(event);
};
