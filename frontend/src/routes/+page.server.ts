import { api } from '../lib/server/api';
import type { PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ locals, cookies }) => {
	const { response, data } = await api('/api/campaigns', cookies.get('session'));
	return {
		user: locals.user,
		campaigns: response.ok ? data : [],
		error: response.ok ? null : 'Could not load campaigns'
	};
};
