import { fail, redirect } from '@sveltejs/kit';
import { api, clientIP, requestOrigin } from '../../lib/server/api';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async ({ request, cookies, getClientAddress }) => {
		const form = await request.formData();
		const email = String(form.get('email') ?? '').trim();
		const password = String(form.get('password') ?? '');
		if (!email || !password)
			return fail(400, {
				error: 'Check the highlighted fields.',
				email,
				emailError: email ? undefined : 'Enter your email.',
				passwordError: password ? undefined : 'Enter your password.'
			});
		const { response, data } = await api(
			'/api/login',
			undefined,
			{ email, password },
			clientIP(request, getClientAddress())
		);
		if (!response.ok)
			return fail(response.status, {
				error: data.error ?? 'Login failed',
				email,
				emailError: data.error === 'invalid email or password' ? 'Check your email.' : undefined,
				passwordError: data.error === 'invalid email or password' ? 'Check your password.' : undefined
			});
		cookies.set('session', data.token, {
			httpOnly: true,
			sameSite: 'lax',
			path: '/',
			secure: requestOrigin(request, new URL(request.url)).protocol === 'https:'
		});
		redirect(303, '/');
	}
};
