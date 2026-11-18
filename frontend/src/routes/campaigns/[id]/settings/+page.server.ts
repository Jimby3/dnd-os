import { error, fail } from '@sveltejs/kit';
import { api } from '../../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const token = cookies.get('session');
	const { response, data } = await api(`/api/campaigns/${params.id}`, token);
	if (!response.ok) error(response.status, data.error ?? 'Could not load campaign');
	const members: { account_id: string; display_name: string; role: string }[] = data.members;
	if (!members.some((member) => member.account_id === locals.user?.id && member.role === 'dm'))
		error(403, 'Only DMs can change player permissions.');
	const loaded = await api(`/api/campaigns/${params.id}/permissions`, token);
	return {
		campaign: data.campaign,
		players: members.filter((member) => member.role === 'player'),
		// null shows the "could not load" alert. The API may return null maps.
		permissions: loaded.response.ok
			? { defaults: loaded.data.defaults ?? {}, overrides: loaded.data.overrides ?? {} }
			: null
	};
};

export const actions: Actions = {
	// The page sends the whole { defaults, overrides } object. PUT replaces it.
	save: async ({ request, params, cookies }) => {
		let permissions: unknown;
		try {
			permissions = JSON.parse(String((await request.formData()).get('perms')));
		} catch {
			return fail(400, { error: 'Invalid permissions' });
		}
		const { response, data } = await api(
			`/api/campaigns/${params.id}/permissions`,
			cookies.get('session'),
			permissions,
			undefined,
			'PUT'
		);
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not save permissions' });
		return { saved: true };
	}
};
