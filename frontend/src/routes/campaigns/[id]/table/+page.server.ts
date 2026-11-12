import process from 'node:process';
import type { PageServerLoad } from './$types';
import { api } from '../../../../lib/server/api';
export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { response, data } = await api(`/api/campaigns/${params.id}`, cookies.get('session'));
	const wsURL = process.env.PUBLIC_WS_URL ?? 'ws://127.0.0.1:3111/ws';
	if (!response.ok)
		return {
			error: data.error ?? 'Could not load campaign',
			campaign: null,
			members: [],
			role: 'player' as const,
			wsURL,
			accountId: locals.user?.id ?? ''
		};
	const member = data.members.find((item: { account_id: string }) => item.account_id === locals.user?.id);
	return {
		error: null,
		campaign: data.campaign,
		members: data.members,
		role:
			data.campaign.owner_account_id === locals.user?.id || member?.role === 'dm'
				? ('dm' as const)
				: ('player' as const),
		wsURL,
		accountId: locals.user?.id ?? ''
	};
};
