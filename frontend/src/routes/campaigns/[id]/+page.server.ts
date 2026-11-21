import { fail } from '@sveltejs/kit';
import type { GameSession } from '../../../lib/schedule/rsvp';
import { api, requestOrigin } from '../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';
export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const { response, data } = await api(`/api/campaigns/${params.id}`, cookies.get('session'));
	if (!response.ok)
		return {
			campaign: null,
			members: [],
			error: data.error ?? 'Could not load campaign',
			status: response.status,
			isOwner: false
		};
	const isDM = data.members.some(
		(member: { account_id: string; role: string }) =>
			member.account_id === locals.user?.id && member.role === 'dm'
	);
	const [sheets, sessions] = await Promise.all([
		api(`/api/characters?campaign=${params.id}`, cookies.get('session')),
		api(`/api/campaigns/${params.id}/game-sessions`, cookies.get('session'))
	]);
	const scheduled: GameSession[] = sessions.response.ok ? sessions.data.game_sessions : [];
	const now = Date.now();
	return {
		campaign: data.campaign,
		members: data.members,
		sheets: sheets.response.ok ? sheets.data : [],
		nextSession: scheduled.find(
			(session) => session.status === 'scheduled' && Date.parse(session.starts_at) >= now
		),
		sessions: scheduled,
		scheduleError: sessions.response.ok ? undefined : 'Could not load sessions.',
		error: null,
		status: 200,
		isOwner: data.campaign.owner_account_id === locals.user?.id,
		isDM,
		viewerId: locals.user?.id
	};
};
const memberAction = async (
	method: 'PATCH' | 'DELETE',
	{ request, params, cookies }: Parameters<Actions[string]>[0],
	body?: (form: FormData) => unknown
) => {
	const form = await request.formData();
	const { response, data } = await api(
		`/api/campaigns/${params.id}/members/${encodeURIComponent(String(form.get('account') ?? ''))}`,
		cookies.get('session'),
		body?.(form),
		undefined,
		method
	);
	if (!response.ok)
		return fail(response.status, { memberError: data.error ?? 'Could not change the member.' });
	return { memberSaved: true };
};
export const actions: Actions = {
	role: (event) => memberAction('PATCH', event, (form) => ({ role: form.get('role') })),
	remove: (event) => memberAction('DELETE', event),
	invite: async ({ request, params, cookies, url }) => {
		const form = await request.formData();
		const { response, data } = await api(`/api/campaigns/${params.id}/invites`, cookies.get('session'), {
			role: form.get('role')
		});
		if (!response.ok) return fail(response.status, { error: data.error ?? 'Could not create invite' });
		return { inviteURL: new URL(`/invite/${data.token}`, requestOrigin(request, url)).toString() };
	}
};
