import { fail } from '@sveltejs/kit';
import { api, requestOrigin } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { response, data } = await api(`/api/campaigns/${params.id}`, cookies.get('session'));
	if (!response.ok)
		return {
			campaign: null,
			members: [],
			error: data.error ?? 'Could not load campaign',
			status: response.status,
			isOwner: false
		};
	const isDM = data.members.some(
		(member: { account_id: string; role: string }) =>
			member.account_id === locals.user?.id && member.role === 'dm'
	);
	const permissions = isDM
		? await api(`/api/campaigns/${params.id}/permissions`, cookies.get('session'))
		: null;
	const sheets = await api(`/api/characters?campaign=${params.id}`, cookies.get('session'));
	return {
		campaign: data.campaign,
		members: data.members,
		sheets: sheets.response.ok ? sheets.data : [],
		error: null,
		status: 200,
		isOwner: data.campaign.owner_account_id === locals.user?.id,
		isDM,
		permissions: permissions?.data
	};
};
export const actions: Actions = {
	invite: async ({ request, params, cookies, url }) => {
		const form = await request.formData();
		const { response, data } = await api(`/api/campaigns/${params.id}/invites`, cookies.get('session'), {
			role: form.get('role')
		});
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not create invite' });
		return { inviteURL: new URL(`/invite/${data.token}`, requestOrigin(request, url)).toString() };
	},
	permissions: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const capabilities = ['token.move', 'dice.roll', 'combat', 'map.measure', 'map.pointer', 'quest.status'];
		const defaults = Object.fromEntries(
			capabilities.map((capability) => [capability, form.get(`default:${capability}`) === 'on'])
		);
		const overrides: Record<string, Record<string, boolean>> = {};
		for (const [name, value] of form.entries()) {
			const match = /^player:([^:]+):(.+)$/.exec(name);
			if (match && value !== 'default') (overrides[match[1]] ??= {})[match[2]] = value === 'allow';
		}
		const { response, data } = await api(
			`/api/campaigns/${params.id}/permissions`,
			cookies.get('session'),
			{ defaults, overrides },
			undefined,
			'PUT'
		);
		if (!response.ok)
			return fail(response.status, { permissionError: data.error ?? 'Could not save permissions' });
		return { permissionsSaved: true };
	}
};
