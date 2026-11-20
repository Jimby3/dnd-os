import { fail } from '@sveltejs/kit';
import { api } from '../../../../lib/server/api';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, cookies, locals }) => {
	const token = cookies.get('session');
	const [campaign, quests, permissions] = await Promise.all([
		api(`/api/campaigns/${params.id}`, token),
		api(`/api/campaigns/${params.id}/quests`, token),
		api(`/api/campaigns/${params.id}/permissions`, token)
	]);
	if (!campaign.response.ok)
		return {
			campaignId: params.id,
			quests: [],
			isDM: false,
			canUpdateStatus: false,
			error: campaign.data.error ?? 'Could not load campaign'
		};
	const isDM = campaign.data.members.some(
		(member: { account_id: string; role: string }) =>
			member.account_id === locals.user?.id && member.role === 'dm'
	);
	return {
		campaignId: params.id,
		quests: quests.response.ok ? quests.data.quests : [],
		isDM,
		canUpdateStatus:
			isDM || (permissions.response.ok && permissions.data.effective?.['quest.status'] === true),
		error: quests.response.ok ? null : (quests.data.error ?? 'Could not load quests')
	};
};

export const actions: Actions = {
	create: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const { response, data } = await api(`/api/campaigns/${params.id}/quests`, cookies.get('session'), {
			title: form.get('title'),
			description: form.get('description'),
			hidden: form.get('hidden') === 'true',
			sort_order: Number(form.get('sort_order'))
		});
		return response.ok ? { quest: data } : fail(response.status, { error: data.error });
	},
	update: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const id = String(form.get('id'));
		const field = String(form.get('field'));
		const value = form.get('value');
		const body =
			field === 'hidden'
				? { hidden: value === 'true' }
				: field === 'sort_order'
					? { sort_order: Number(value) }
					: { [field]: value };
		const { response, data } = await api(
			`/api/campaigns/${params.id}/quests/${id}`,
			cookies.get('session'),
			body,
			undefined,
			'PATCH'
		);
		return response.ok ? { quest: data } : fail(response.status, { error: data.error });
	},
	delete: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const { response, data } = await api(
			`/api/campaigns/${params.id}/quests/${form.get('id')}`,
			cookies.get('session'),
			undefined,
			undefined,
			'DELETE'
		);
		return response.ok
			? { deletedQuestId: String(form.get('id')) }
			: fail(response.status, { error: data.error });
	},
	objective: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const quest = String(form.get('quest'));
		const mode = String(form.get('mode'));
		if (mode === 'create') {
			const { response, data } = await api(
				`/api/campaigns/${params.id}/quests/${quest}/objectives`,
				cookies.get('session'),
				{ text: form.get('text'), sort_order: Number(form.get('sort_order')) }
			);
			return response.ok ? { questId: quest, objective: data } : fail(response.status, { error: data.error });
		}
		const objective = String(form.get('objective'));
		if (mode === 'delete') {
			const { response, data } = await api(
				`/api/campaigns/${params.id}/quests/${quest}/objectives/${objective}`,
				cookies.get('session'),
				undefined,
				undefined,
				'DELETE'
			);
			return response.ok
				? { questId: quest, deletedObjectiveId: objective }
				: fail(response.status, { error: data.error });
		}
		if (mode === 'text') {
			const { response, data } = await api(
				`/api/campaigns/${params.id}/quests/${quest}/objectives/${objective}`,
				cookies.get('session'),
				{ text: form.get('text') },
				undefined,
				'PATCH'
			);
			return response.ok ? { questId: quest, objective: data } : fail(response.status, { error: data.error });
		}
		const { response, data } = await api(
			`/api/campaigns/${params.id}/quests/${quest}/objectives/${objective}`,
			cookies.get('session'),
			mode === 'done' ? { done: form.get('done') === 'on' } : { hidden: form.get('hidden') === 'true' },
			undefined,
			'PATCH'
		);
		return response.ok ? { questId: quest, objective: data } : fail(response.status, { error: data.error });
	},
	order: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const ids = String(form.get('ids')).split(',').filter(Boolean);
		const { response, data } = await api(
			`/api/campaigns/${params.id}/quests/order`,
			cookies.get('session'),
			{ ids },
			undefined,
			'PUT'
		);
		return response.ok ? { questOrder: ids } : fail(response.status, { error: data.error });
	},
	objectiveOrder: async ({ request, params, cookies }) => {
		const form = await request.formData();
		const quest = String(form.get('quest'));
		const ids = String(form.get('ids')).split(',').filter(Boolean);
		const { response, data } = await api(
			`/api/campaigns/${params.id}/quests/${quest}/objectives/order`,
			cookies.get('session'),
			{ ids },
			undefined,
			'PUT'
		);
		return response.ok
			? { questId: quest, objectiveOrder: ids }
			: fail(response.status, { error: data.error });
	}
};
