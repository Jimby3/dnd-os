import { fail, redirect } from '@sveltejs/kit';
import { api, apiFile } from '../../lib/server/api';
import { sheetFromForm } from '../../lib/server/sheet-form';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ cookies, url }) => {
	const token = cookies.get('session');
	const [sheets, campaigns] = await Promise.all([
		api('/api/characters?archived=true', token),
		api('/api/campaigns', token)
	]);
	const campaignID = url.searchParams.get('campaign');
	const campaign = campaignID ? await api(`/api/campaigns/${campaignID}`, token) : null;
	return {
		sheets: sheets.response.ok ? sheets.data : [],
		campaigns: campaigns.response.ok ? campaigns.data : [],
		campaignID,
		members: campaign?.response.ok ? campaign.data.members : [],
		error: sheets.response.ok ? null : sheets.data.error
	};
};
export const actions: Actions = {
	create: async ({ request, cookies }) => {
		const form = await request.formData();
		let data;
		try {
			data = sheetFromForm(form);
		} catch {
			return fail(400, { error: 'Check the section JSON fields.' });
		}
		const { response, data: result } = await api('/api/characters', cookies.get('session'), {
			owner_account_id: form.get('owner_account_id') || undefined,
			campaign_id: form.get('campaign_id') || null,
			rules_version: Number(form.get('rules_version') || 2024),
			data
		});
		if (!response.ok)
			return fail(response.status, { error: result.error ?? 'Could not create sheet', draft: data });
		redirect(303, `/characters/${result.id}`);
	},
	preview: async ({ request, cookies }) => {
		const form = await request.formData();
		const { response, data } = await apiFile('/api/characters/import/preview', cookies.get('session'), form);
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not read PDF' });
		return { preview: data };
	}
};
