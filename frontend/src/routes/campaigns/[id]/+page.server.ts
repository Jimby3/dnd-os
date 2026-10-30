import { fail } from '@sveltejs/kit';
import { api, requestOrigin } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { response, data } = await api(`/api/campaigns/${params.id}`, cookies.get('session'));
	if (!response.ok) return { campaign: null, members: [], error: data.error ?? 'Could not load campaign', status: response.status, isOwner: false };
	return { campaign: data.campaign, members: data.members, error: null, status: 200, isOwner: data.campaign.owner_account_id === locals.user?.id };
};
export const actions: Actions = { invite: async ({ request, params, cookies, url }) => {
	const form = await request.formData();
	const { response, data } = await api(`/api/campaigns/${params.id}/invites`, cookies.get('session'), { role: form.get('role') });
	if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not create invite' });
	return { inviteURL: new URL(`/invite/${data.token}`, requestOrigin(request, url)).toString() };
} };
