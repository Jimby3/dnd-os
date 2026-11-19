import { fail } from '@sveltejs/kit';
import { api } from '../../../lib/server/api';
import { sheetFromForm } from '../../../lib/server/sheet-form';
import type { RollCatalog } from '#lib/SheetRolls.svelte';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const token = cookies.get('session');
	const [sheet, campaigns, rolls] = await Promise.all([
		api(`/api/characters/${params.id}`, token),
		api('/api/campaigns', token),
		api(`/api/characters/${params.id}/rolls`, token)
	]);
	return {
		sheet: sheet.response.ok ? sheet.data : null,
		// Null when the actor may not roll from this sheet.
		rolls: rolls.response.ok ? (rolls.data as RollCatalog) : null,
		campaigns: campaigns.response.ok ? campaigns.data : [],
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
