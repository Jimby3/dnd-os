import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const email = `task357-${randomUUID()}@example.invalid`;
const playerEmail = `task357-player-${randomUUID()}@example.invalid`;
const password = 'Task 357 Quest-Board-Password-1!';
const firstQuest = `The Sunken Vault ${randomUUID()}`;
const secondQuest = `The Missing Cart ${randomUUID()}`;
const firstObjective = `Find the brass key ${randomUUID()}`;
const secondObjective = `Open the vault ${randomUUID()}`;
const discardedObjective = `Burn the map ${randomUUID()}`;
const baseURL = process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com';
const apiBaseURL = process.env.DNDOS_API_BASE_URL ?? 'http://127.0.0.1:3111';
const testOrigin = new URL(baseURL);
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
let campaignId = '';

test.afterAll(() => {
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	execFileSync(
		'docker',
		[
			'compose',
			'-p',
			project,
			'exec',
			'-T',
			'db',
			'sh',
			'-c',
			'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
		],
		{
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));
DELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');
`
		}
	);
});

async function login(page: Page, address: string) {
	const response = await fetch(`${apiBaseURL}/api/login`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ email: address, password })
	});
	expect(response.ok).toBe(true);
	const { token } = (await response.json()) as { token: string };
	await page
		.context()
		.addCookies([{ name: 'session', value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }]);
	await page.goto('/');
	return token;
}

async function addQuest(page: Page, title: string) {
	await page.getByRole('button', { name: 'New quest' }).click();
	await expect(page.getByLabel('Quest title')).toBeFocused();
	await page.getByLabel('Quest title').fill(title);
	await page.getByLabel('Quest title').press('Enter');
	await expect(page.getByRole('heading', { name: title })).toBeVisible();
}

test('DM and player use the quest board without page reloads', async ({ browser }) => {
	test.setTimeout(240000);
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	const output = (name: string) => test.info().outputPath(name);
	const owner = execFileSync(
		'docker',
		[
			'compose',
			'-p',
			project,
			'exec',
			'-T',
			'backend',
			'/backend',
			'create-owner',
			'--email',
			email,
			'--name',
			'Task 357 DM',
			'--campaign',
			'Task 357 quests'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = owner.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);

	const dmContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const dm = await dmContext.newPage();
	const dmToken = await login(dm, email);
	await dm.goto(`/campaigns/${campaignId}/quests`);
	await expect(dm.getByText("No quests yet. Add the party's first goal.")).toBeVisible();
	await dm.setViewportSize({ width: 1400, height: 860 });
	await dm.screenshot({ path: output('quests-empty-dm-desktop.png') });
	await dm.setViewportSize({ width: 390, height: 800 });
	await dm.screenshot({ path: output('quests-empty-dm-phone.png') });

	const inviteResponse = await fetch(`${apiBaseURL}/api/campaigns/${campaignId}/invites`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
			Authorization: `Bearer ${dmToken}`
		},
		body: JSON.stringify({ role: 'player' })
	});
	expect(inviteResponse.ok).toBe(true);
	const { token: inviteToken } = (await inviteResponse.json()) as { token: string };
	const playerResponse = await fetch(`${apiBaseURL}/api/invites/${inviteToken}/register`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ email: playerEmail, name: 'Task 357 player', password })
	});
	expect(playerResponse.ok).toBe(true);
	const { token: playerToken } = (await playerResponse.json()) as { token: string };
	const playerContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const player = await playerContext.newPage();
	await playerContext.addCookies([
		{ name: 'session', value: playerToken, url: baseURL, httpOnly: true, sameSite: 'Lax' }
	]);
	await player.goto(`/campaigns/${campaignId}/quests`);
	await expect(player.getByText('No quests yet. Your DM will add them here.')).toBeVisible();
	await player.setViewportSize({ width: 1400, height: 860 });
	await player.screenshot({ path: output('quests-empty-player-desktop.png') });
	await player.setViewportSize({ width: 390, height: 800 });
	await player.screenshot({ path: output('quests-empty-player-phone.png') });

	await dm.goto(`/campaigns/${campaignId}/quests`);
	await addQuest(dm, firstQuest);
	await expect(dm.getByRole('button', { name: 'Reveal quest' })).toBeVisible();
	await dm.getByRole('button', { name: 'Reveal quest' }).click();
	const addObjective = dm.getByLabel('Add objective');
	await addObjective.fill(firstObjective);
	await addObjective.press('Enter');
	await expect(dm.getByText(firstObjective)).toBeVisible();
	await dm.getByLabel('Add objective').fill(secondObjective);
	await dm.getByLabel('Add objective').press('Enter');
	await expect(dm.getByText('0 of 2')).toBeVisible();
	await dm.getByLabel('Add objective').fill(discardedObjective);
	await dm.getByLabel('Add objective').press('Enter');
	await expect(dm.getByText('0 of 3')).toBeVisible();

	await dm.getByRole('button', { name: 'Add a description' }).click();
	await dm.getByLabel('Quest description').fill('A sealed vault rests below the old road.');
	await dm.getByLabel('Quest description').press('Tab');
	await expect(dm.getByText('A sealed vault rests below the old road.')).toBeVisible();
	await dm.getByRole('button', { name: firstQuest, exact: true }).click();
	await expect(dm.getByLabel('Quest title')).toBeFocused();
	await dm.getByLabel('Quest title').fill(`${firstQuest} (Revised)`);
	await dm.getByLabel('Quest title').press('Enter');
	await expect(dm.getByRole('heading', { name: `${firstQuest} (Revised)` })).toBeVisible();

	await addQuest(dm, secondQuest);
	await dm.reload();
	await expect(dm.locator('.quests article').first()).toContainText(secondQuest);
	const questOrderSave = dm.waitForResponse(
		(response) => response.url().includes('?/order') && response.request().method() === 'POST'
	);
	await dm.getByRole('button', { name: /Reorder The Sunken Vault/ }).press('Alt+ArrowUp');
	await questOrderSave;
	await expect(dm.getByRole('status').getByText('Saved')).toBeVisible();
	await expect(dm.locator('.quests article').first()).toContainText(firstQuest);
	await dm.reload();
	await expect(dm.locator('.quests article').first()).toContainText(firstQuest);

	let questCard = dm
		.locator('article')
		.filter({ has: dm.getByRole('heading', { name: `${firstQuest} (Revised)` }) });
	await questCard.getByRole('button', { name: 'Change quest status' }).click();
	await dm.getByRole('menuitem', { name: 'Completed' }).click();
	await expect(dm.getByText('Finished (1)')).toBeVisible();
	const cartCard = dm.locator('.quests article').filter({ hasText: secondQuest });
	await cartCard.getByRole('button', { name: 'Quest actions' }).click();
	await expect(dm.getByRole('menuitem', { name: 'Move up' })).toHaveAttribute('aria-disabled', 'true');
	await dm.keyboard.press('Escape');
	await dm.getByText('Finished (1)').click();
	const completedCard = dm.locator('details.finished article').filter({ hasText: `${firstQuest} (Revised)` });
	await completedCard.getByRole('button', { name: 'Change quest status' }).click();
	await completedCard.getByRole('menuitem', { name: 'Active' }).click();
	await expect(dm.getByRole('heading', { name: `${firstQuest} (Revised)` })).toBeVisible();

	questCard = dm
		.locator('article')
		.filter({ has: dm.getByRole('heading', { name: `${firstQuest} (Revised)` }) });
	await questCard.getByRole('button', { name: /Reorder Burn the map/ }).press('Alt+ArrowUp');
	await expect(questCard.locator('li').nth(1)).toContainText(discardedObjective);
	const discardedRow = questCard.locator('li').filter({ hasText: discardedObjective });
	await discardedRow.getByRole('button', { name: 'Objective actions' }).click();
	await dm.getByRole('menuitem', { name: 'Delete objective' }).click();
	await expect(questCard.getByText(discardedObjective)).toHaveCount(0);
	const hiddenRow = questCard.locator('li').filter({ hasText: secondObjective });
	await hiddenRow.getByRole('button', { name: 'Objective actions' }).click();
	await dm.getByRole('menuitem', { name: 'Hide objective' }).click();
	await expect(hiddenRow.getByText('Hidden')).toBeVisible();
	await questCard.getByRole('button', { name: firstObjective, exact: true }).click();
	await expect(dm.getByLabel('Objective text')).toBeFocused();
	await dm.getByLabel('Objective text').fill(`${firstObjective} (Revised)`);
	await dm.getByLabel('Objective text').press('Enter');
	await expect(questCard.getByText(`${firstObjective} (Revised)`)).toBeVisible();
	await dm.setViewportSize({ width: 1400, height: 860 });
	await questCard.getByRole('button', { name: 'Quest actions' }).click();
	await dm.screenshot({ path: output('quests-dm-menu-desktop.png') });
	await dm.setViewportSize({ width: 390, height: 800 });
	await dm.screenshot({ path: output('quests-dm-menu-phone.png') });
	await dm.keyboard.press('Escape');

	await player.goto(`/campaigns/${campaignId}/quests`);
	await expect(player.getByRole('heading', { name: `${firstQuest} (Revised)` })).toBeVisible();
	await expect(player.getByText(`${firstObjective} (Revised)`)).toBeVisible();
	await expect(player.getByText(secondObjective)).toHaveCount(0);
	await player.setViewportSize({ width: 1400, height: 860 });
	await player.screenshot({ path: output('quests-player-desktop.png') });
	await player.setViewportSize({ width: 390, height: 800 });
	await player.screenshot({ path: output('quests-player-phone.png') });

	const playerCard = player
		.locator('article')
		.filter({ has: player.getByRole('heading', { name: `${firstQuest} (Revised)` }) });
	await playerCard.getByRole('checkbox').first().check();
	await expect(playerCard.getByText('1 of 1')).toBeVisible();
	await playerCard.getByRole('button', { name: 'Change quest status' }).click();
	await player.getByRole('menuitem', { name: 'Completed' }).click();
	await expect(player.getByText('Finished (1)')).toBeVisible();

	await dm.goto(`/campaigns/${campaignId}/quests`);
	await dm.getByRole('link', { name: 'Settings' }).click();
	await dm.getByRole('switch', { name: 'Quest status' }).click();
	await expect(dm.getByRole('status').getByText('Saved')).toBeVisible();
	await player.goto(`/campaigns/${campaignId}/quests`);
	await player.getByText('Finished (1)').click();
	const disabledCard = player
		.locator('details.finished article')
		.filter({ hasText: `${firstQuest} (Revised)` });
	await expect(disabledCard.getByRole('checkbox').first()).toBeDisabled();
	await expect(disabledCard.getByText('Your DM turned off quest updates.')).toBeVisible();
	await expect(disabledCard.getByLabel('Change quest status')).toHaveCount(0);

	await dm.goto(`/campaigns/${campaignId}/quests`);
	await dm.getByText('Finished (1)').click();
	const completedDmCard = dm
		.locator('details.finished article')
		.filter({ hasText: `${firstQuest} (Revised)` });
	await completedDmCard.getByRole('button', { name: 'Change quest status' }).click();
	const axe = await new AxeBuilder({ page: dm }).include('.board').analyze();
	expect(axe.violations).toEqual([]);
	await dm.keyboard.press('Escape');
	await completedDmCard.getByRole('button', { name: 'Quest actions' }).click();
	await dm.getByRole('menuitem', { name: 'Delete quest' }).first().click();
	const dialog = dm.getByRole('dialog', { name: 'Delete quest?' });
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: 'Delete quest' }).click();
	await expect(dm.getByRole('heading', { name: `${firstQuest} (Revised)` })).toHaveCount(0);

	await dmContext.close();
	await playerContext.close();
});
