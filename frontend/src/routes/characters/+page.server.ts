import { fail, redirect } from '@sveltejs/kit';
import { api, apiFile } from '../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

type Membership = { campaign: { id: string; name: string }; role: string };

export const load: PageServerLoad = async ({ cookies, url }) => {
	const token = cookies.get('session');
	const [sheets, campaigns] = await Promise.all([
		api('/api/characters?archived=true', token),
		api('/api/campaigns', token)
	]);
	const memberships: Membership[] = campaigns.response.ok ? campaigns.data : [];
	// A DM can create a character for a player, so the dialog needs each DM campaign's players.
	const players: Record<string, { account_id: string; display_name: string }[]> = {};
	await Promise.all(
		memberships
			.filter((item) => item.role === 'dm')
			.map(async (item) => {
				const detail = await api(`/api/campaigns/${item.campaign.id}`, token);
				players[item.campaign.id] = detail.response.ok
					? detail.data.members.filter((member: { role: string }) => member.role === 'player')
					: [];
			})
	);
	return {
		sheets: sheets.response.ok ? sheets.data : [],
		campaigns: memberships,
		campaignID: url.searchParams.get('campaign'),
		players,
		error: sheets.response.ok ? null : sheets.data.error
	};
};

export const actions: Actions = {
	create: async ({ request, cookies }) => {
		const form = await request.formData();
		const name = String(form.get('name') ?? '').trim();
		const owner = String(form.get('owner_account_id') ?? '');
		if (!name) return fail(400, { field: 'name', error: 'Enter a name.' });
		const { response, data } = await api('/api/characters', cookies.get('session'), {
			owner_account_id: owner || undefined,
			campaign_id: form.get('campaign_id') || null,
			rules_version: Number(form.get('rules_version') || 2024),
			data: {
				version: 1,
				name,
				level: 1,
				abilities: {
					strength: 10,
					dexterity: 10,
					constitution: 10,
					intelligence: 10,
					wisdom: 10,
					charisma: 10
				}
			}
		});
		if (!response.ok) {
			const taken = response.status === 409;
			return fail(response.status, {
				field: taken ? 'campaign' : name.length > 120 ? 'name' : undefined,
				error: taken
					? owner
						? 'This player already has a character in that campaign.'
						: data.error
					: (data.error ?? 'Could not create the character.')
			});
		}
		redirect(303, `/characters/${data.id}#core`);
	},
	preview: async ({ request, cookies }) => {
		const form = await request.formData();
		const { response, data } = await apiFile('/api/characters/import/preview', cookies.get('session'), form);
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not read PDF' });
		return { preview: data };
	}
};
