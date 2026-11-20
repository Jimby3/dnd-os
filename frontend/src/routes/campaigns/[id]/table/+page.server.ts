import process from 'node:process';
import type { PageServerLoad } from './$types';
import { api } from '#lib/server/api.ts';
import type { Sheet } from '#lib/table/combat.ts';
export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { response, data } = await api(`/api/campaigns/${params.id}`, cookies.get('session'));
	const wsURL = process.env.PUBLIC_WS_URL ?? '';
	const wsPort = process.env.PUBLIC_WS_PORT ?? '3111';
	if (!response.ok)
		return {
			error: data.error ?? 'Could not load campaign',
			campaign: null,
			members: [],
			role: 'player' as const,
			wsURL,
			wsPort,
			accountId: locals.user?.id ?? '',
			sheets: [],
			mySheetId: null
		};
	const member = data.members.find((item: { account_id: string }) => item.account_id === locals.user?.id);
	const role = member?.role === 'dm' ? ('dm' as const) : ('player' as const);
	// The DM rolls initiative with each player's sheet modifier. Everyone gets a link to their own sheet.
	const sheets = await api(`/api/characters?campaign=${params.id}`, cookies.get('session'));
	const list = (sheets.response.ok ? sheets.data : []) as (Sheet & { id: string })[];
	return {
		error: null,
		campaign: data.campaign,
		members: data.members,
		role,
		wsURL,
		wsPort,
		accountId: locals.user?.id ?? '',
		sheets: role === 'dm' ? list : [],
		mySheetId: list.find((sheet) => sheet.owner_account_id === locals.user?.id)?.id ?? null
	};
};
