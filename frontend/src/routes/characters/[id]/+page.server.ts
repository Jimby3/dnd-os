import { fail } from '@sveltejs/kit';
import { api } from '../../../lib/server/api';
import { sheetFromForm } from '../../../lib/server/sheet-form';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const token = cookies.get('session');
	const [sheet, campaigns] = await Promise.all([
		api(`/api/characters/${params.id}`, token),
		api('/api/campaigns', token)
	]);
	const memberships = campaigns.response.ok ? campaigns.data : [];
	const found = sheet.response.ok ? sheet.data : null;
	const isOwner = found?.owner_account_id === locals.user?.id;
	// The owner edits. A DM of the campaign the sheet is assigned to edits it too. Everyone else reads.
	const canEdit =
		isOwner ||
		memberships.some(
			(item: { campaign: { id: string }; role: string }) =>
				item.role === 'dm' && item.campaign.id === found?.campaign_id
		);
	return {
		sheet: found,
		campaigns: memberships,
		isOwner,
		canEdit,
		status: sheet.response.status,
		error: sheet.response.ok ? null : sheet.data.error
	};
};
export const actions: Actions = {
	update: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const data = sheetFromForm(form);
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
