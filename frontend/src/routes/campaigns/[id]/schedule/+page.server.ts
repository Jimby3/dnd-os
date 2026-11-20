import { fail } from '@sveltejs/kit';
import { api } from '../../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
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
		const body: Record<string, unknown> = {
			title: form.get('title'),
			notes: form.get('notes'),
			status: form.get('status')
		};
		if (form.get('starts_at')) body.starts_at = form.get('starts_at');
		if (form.get('ends_at')) body.ends_at = form.get('ends_at');
		if (form.get('clear_ends_at') === 'on') body.ends_at = null;
		const { response, data } = await api(
			`/api/campaigns/${params.id}/game-sessions/${form.get('id')}`,
			cookies.get('session'),
			body,
			undefined,
			'PATCH'
		);
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	},
	delete: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const { response, data } = await api(
			`/api/campaigns/${params.id}/game-sessions/${form.get('id')}`,
			cookies.get('session'),
			undefined,
			undefined,
			'DELETE'
		);
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	},
	rsvp: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const path = `/api/campaigns/${params.id}/game-sessions/${form.get('id')}/rsvp`;
		const response_ = String(form.get('response'));
		const { response, data } =
			response_ === ''
				? await api(path, cookies.get('session'), undefined, undefined, 'DELETE')
				: await api(path, cookies.get('session'), { response: response_ }, undefined, 'PUT');
		return response.ok ? { saved: true } : fail(response.status, { error: data.error });
	}
};
