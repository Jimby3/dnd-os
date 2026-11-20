import { fail } from '@sveltejs/kit';
import { api } from '../../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

const uuid = /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i;

function sessionPath(campaignId: string, form: FormData) {
	const id = form.get('id');
	if (uuid.test(campaignId) && typeof id === 'string' && uuid.test(id)) {
		return `/api/campaigns/${campaignId}/game-sessions/${id}`;
	}
}

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	if (!uuid.test(params.id)) return { sessions: [], isDM: false, error: 'Invalid campaign ID.' };
	const token = cookies.get('session');
	const [campaign, sessions] = await Promise.all([
		api(`/api/campaigns/${params.id}`, token),
		api(`/api/campaigns/${params.id}/game-sessions`, token)
	]);
	if (!campaign.response.ok)
		return { sessions: [], isDM: false, error: campaign.data.error ?? 'Could not load campaign' };
	const isDM = campaign.data.members.some(
		(member: { account_id: string; role: string }) =>
			member.account_id === locals.user?.id && member.role === 'dm'
	);
	return {
		campaignId: params.id,
		accountId: locals.user?.id,
		sessions: sessions.response.ok ? sessions.data.game_sessions : [],
		isDM,
		error: sessions.response.ok ? null : (sessions.data.error ?? 'Could not load game sessions')
	};
};

export const actions: Actions = {
	create: async ({ request, params, cookies }) => {
		if (!uuid.test(params.id)) return fail(400, { error: 'Invalid campaign ID.' });
		const form = await request.formData();
		const { response, data } = await api(
			`/api/campaigns/${params.id}/game-sessions`,
			cookies.get('session'),
			{
				title: form.get('title'),
				starts_at: form.get('starts_at'),
				ends_at: form.get('ends_at') || undefined,
				notes: form.get('notes')
			}
		);
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	},
	update: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const path = sessionPath(params.id, form);
		if (!path) return fail(400, { error: 'Invalid game session ID.' });
		const body: Record<string, unknown> = {
			title: form.get('title'),
			notes: form.get('notes'),
			status: form.get('status')
		};
		if (form.get('starts_at')) body.starts_at = form.get('starts_at');
		if (form.get('ends_at')) body.ends_at = form.get('ends_at');
		if (form.get('clear_ends_at') === 'on') body.ends_at = null;
		const { response, data } = await api(path, cookies.get('session'), body, undefined, 'PATCH');
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	},
	delete: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const path = sessionPath(params.id, form);
		if (!path) return fail(400, { error: 'Invalid game session ID.' });
		const { response, data } = await api(path, cookies.get('session'), undefined, undefined, 'DELETE');
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	},
	rsvp: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const session = sessionPath(params.id, form);
		if (!session) return fail(400, { error: 'Invalid game session ID.' });
		const path = `${session}/rsvp`;
		const response_ = String(form.get('response'));
		const { response, data } =
			response_ === ''
				? await api(path, cookies.get('session'), undefined, undefined, 'DELETE')
				: await api(path, cookies.get('session'), { response: response_ }, undefined, 'PUT');
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	}
};
