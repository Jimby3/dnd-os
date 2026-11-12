import { fail } from '@sveltejs/kit';
import { api } from '../../../lib/server/api';
import { sheetFromForm } from '../../../lib/server/sheet-form';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const token = cookies.get('session');
	const [sheet, campaigns] = await Promise.all([
		api(`/api/characters/${params.id}`, token),
		api('/api/campaigns', token)
	]);
	return {
		sheet: sheet.response.ok ? sheet.data : null,
		campaigns: campaigns.response.ok ? campaigns.data : [],
		error: sheet.response.ok ? null : sheet.data.error
	};
};
export const actions: Actions = {
	update: async ({ request, params, cookies }) => {
		const form = await request.formData();
		let data;
		try {
			data = sheetFromForm(form);
		} catch {
			return fail(400, { error: 'Check the section JSON fields.' });
		}
		const result = await api(
			`/api/characters/${params.id}`,
			cookies.get('session'),
			{ revision: Number(form.get('revision')), rules_version: Number(form.get('rules_version')), data },
			undefined,
			'PUT'
		);
		if (!result.response.ok) return fail(result.response.status, { error: result.data.error, draft: data });
		return { message: 'Sheet saved.' };
	},
	assign: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const result = await api(`/api/characters/${params.id}/assign`, cookies.get('session'), {
			revision: Number(form.get('revision')),
			campaign_id: form.get('campaign_id') || null
		});
		if (!result.response.ok) return fail(result.response.status, { error: result.data.error });
		return { message: 'Assignment saved.' };
	},
	archive: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const result = await api(`/api/characters/${params.id}/archive`, cookies.get('session'), {
			revision: Number(form.get('revision'))
		});
		if (!result.response.ok) return fail(result.response.status, { error: result.data.error });
		return { message: 'Sheet archived.' };
	},
	restore: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const result = await api(`/api/characters/${params.id}/restore`, cookies.get('session'), {
			revision: Number(form.get('revision'))
		});
		if (!result.response.ok) return fail(result.response.status, { error: result.data.error });
		return { message: 'Sheet restored.' };
	}
};
