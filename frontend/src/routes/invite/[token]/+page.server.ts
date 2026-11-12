import { fail, redirect } from '@sveltejs/kit';
import { api, clientIP, requestOrigin } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ params, locals }) => {
	const { response, data } = await api(`/api/invites/${params.token}`);
	return {
		invite: response.ok ? data : null,
		error: response.ok ? null : (data.error ?? 'Invite is invalid or used'),
		user: locals.user
	};
};
export const actions: Actions = {
	register: async ({ request, params, cookies, url }) => {
		const form = await request.formData();
		const email = String(form.get('email') ?? '').trim();
		const name = String(form.get('name') ?? '').trim();
		const password = String(form.get('password') ?? '');
		if (!email || !name || password.length < 8 || password.length > 72)
			return fail(400, {
				error: 'Check the highlighted fields.',
				email,
				name,
				emailError: email ? undefined : 'Enter your email.',
				nameError: name ? undefined : 'Enter your display name.',
				passwordError: password.length < 8 || password.length > 72 ? 'Use 8 to 72 characters.' : undefined
			});
		const { response, data } = await api(`/api/invites/${params.token}/register`, undefined, {
			email,
			name,
			password
		});
		if (!response.ok)
			return fail(response.status, {
				error: data.error ?? 'Could not accept invite',
				email,
				name,
				nameError: undefined,
				emailError: response.status === 409 ? 'This email may already have an account.' : undefined,
				passwordError: data.error?.includes('password') ? data.error : undefined
			});
		cookies.set('session', data.token, {
			httpOnly: true,
			sameSite: 'lax',
			path: '/',
			secure: requestOrigin(request, url).protocol === 'https:'
		});
		redirect(303, '/');
	},
	join: async ({ request, params, cookies, url, getClientAddress }) => {
		const form = await request.formData();
		const email = String(form.get('email') ?? '').trim();
		const password = String(form.get('password') ?? '');
		const { response, data } = await api(
			`/api/invites/${params.token}/join`,
			undefined,
			{ email, password },
			clientIP(request, getClientAddress())
		);
		if (!response.ok)
			return fail(response.status, {
				error: data.error ?? 'Could not accept invite',
				email,
				nameError: undefined,
				emailError: data.error === 'invalid email or password' ? 'Check your email.' : undefined,
				passwordError: data.error === 'invalid email or password' ? 'Check your password.' : undefined
			});
		cookies.set('session', data.token, {
			httpOnly: true,
			sameSite: 'lax',
			path: '/',
			secure: requestOrigin(request, url).protocol === 'https:'
		});
		redirect(303, '/');
	}
};
