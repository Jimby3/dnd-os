import { fail, redirect } from '@sveltejs/kit';
import { inviteToken } from '../lib/invite';
import { api } from '../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ locals, cookies }) => {
	const { response, data } = await api('/api/campaigns', cookies.get('session'));
	return {
		user: locals.user,
		campaigns: response.ok ? data : [],
		error: response.ok ? null : 'Could not load campaigns'
	};
};
export const actions: Actions = {
	create: async ({ request, cookies }) => {
		const name = String((await request.formData()).get('name') ?? '').trim();
		const { response, data } = await api('/api/campaigns', cookies.get('session'), { name });
		if (response.status === 401) redirect(303, '/login');
		if (!response.ok) {
			const error = data.error ?? 'Could not create the campaign.';
			return fail(response.status, response.status === 400 ? { name, nameError: error } : { name, error });
		}
		redirect(303, `/campaigns/${data.id}`);
	},
	join: async ({ request }) => {
		const link = String((await request.formData()).get('link') ?? '');
		const token = inviteToken(link);
		if (!token) return fail(400, { link, joinError: 'That does not look like an invite link.' });
		redirect(303, `/invite/${token}`);
	}
};
