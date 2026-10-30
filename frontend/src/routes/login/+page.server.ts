import { fail, redirect } from '@sveltejs/kit';
import { api, clientIP, requestOrigin } from '../../lib/server/api';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async ({ request, cookies, getClientAddress }) => {
		const form = await request.formData();
		const { response, data } = await api('/api/login', undefined, { email: form.get('email'), password: form.get('password') }, clientIP(request, getClientAddress()));
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Login failed', email: form.get('email') });
		cookies.set('session', data.token, { httpOnly: true, sameSite: 'lax', path: '/', secure: requestOrigin(request, new URL(request.url)).protocol === 'https:' });
		redirect(303, '/');
	}
};
