import { fail, redirect } from '@sveltejs/kit';
import { api, clientIP, requestOrigin } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ params, locals }) => {
	const { response, data } = await api(`/api/invites/${params.token}`);
	return { invite: response.ok ? data : null, error: response.ok ? null : data.error ?? 'Invite is invalid or used', user: locals.user };
};
export const actions: Actions = {
	register: async ({ request, params, cookies, url }) => {
		const form = await request.formData();
		const { response, data } = await api(`/api/invites/${params.token}/register`, undefined, { email: form.get('email'), name: form.get('name'), password: form.get('password') });
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not accept invite' });
		cookies.set('session', data.token, { httpOnly: true, sameSite: 'lax', path: '/', secure: requestOrigin(request, url).protocol === 'https:' });
		redirect(303, '/');
	},
	join: async ({ request, params, cookies, url, getClientAddress }) => {
		const form = await request.formData();
		const { response, data } = await api(`/api/invites/${params.token}/join`, undefined, { email: form.get('email'), password: form.get('password') }, clientIP(request, getClientAddress()));
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not accept invite' });
		cookies.set('session', data.token, { httpOnly: true, sameSite: 'lax', path: '/', secure: requestOrigin(request, url).protocol === 'https:' });
		redirect(303, '/');
	}
};
