import { redirect } from '@sveltejs/kit';
import { api } from '../../lib/server/api';
import type { Actions } from './$types';
export const actions: Actions = {
	default: async ({ cookies }) => {
		const token = cookies.get('session');
		if (token) await api('/api/logout', token, {});
		cookies.delete('session', { path: '/' });
		redirect(303, '/login');
	}
};
