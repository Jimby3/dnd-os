import { fail } from '@sveltejs/kit';
import { api } from '../../../lib/server/api';
import type { RollCatalog } from '#lib/SheetRolls.svelte';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies, locals, depends, url }) => {
	depends(`app:${url.pathname}`);
	const token = cookies.get('session');
	const [sheet, campaigns, rolls] = await Promise.all([
		api(`/api/characters/${params.id}`, token),
		api('/api/campaigns', token),
		api(`/api/characters/${params.id}/rolls`, token)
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
		// Null when the actor may not roll from this sheet.
		rolls: rolls.response.ok ? (rolls.data as RollCatalog) : null,
		campaigns: memberships,
		isOwner,
		canEdit,
		status: sheet.response.status,
		error: sheet.response.ok ? null : sheet.data.error
	};
};
export const actions: Actions = {
	// The API validates the complete roll request.
	roll: async ({ request, params, cookies }) => {
		const form = await request.formData();
		let input: unknown;
		try {
			input = JSON.parse(String(form.get('roll')));
		} catch {
			return fail(400, { rollError: 'The roll request is not valid JSON.' });
		}
		if (!input || typeof input !== 'object' || Array.isArray(input))
			return fail(400, { rollError: 'Send a roll object.' });
		const result = await api(`/api/characters/${params.id}/rolls`, cookies.get('session'), input);
		if (!result.response.ok)
			return fail(result.response.status, { rollError: String(result.data.error ?? 'The roll failed.') });
		return { rolled: result.data };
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
