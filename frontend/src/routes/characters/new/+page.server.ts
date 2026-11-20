import { fail, redirect } from '@sveltejs/kit';
import { api } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ cookies }) => {
	const campaigns = await api('/api/campaigns', cookies.get('session'));
	return { campaigns: campaigns.response.ok ? campaigns.data : [] };
};

export const actions: Actions = {
	create: async ({ request, cookies }) => {
		const form = await request.formData();
		let data: unknown;
		try {
			data = JSON.parse(String(form.get('data')));
		} catch {
			return fail(400, { error: 'Could not read the sheet. Import the PDF again.' });
		}
		const { response, data: result } = await api('/api/characters', cookies.get('session'), {
			campaign_id: form.get('campaign_id') || null,
			rules_version: Number(form.get('rules_version') || 2024),
			data
		});
		if (!response.ok)
			return fail(response.status, { error: result.error ?? 'Could not create the character.' });
		redirect(303, `/characters/${result.id}#core`);
	}
};
