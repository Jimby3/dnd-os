import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { expect, test, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const suffix = randomUUID();
const dmEmail = `task367-dm-${suffix}@example.invalid`;
const firstEmail = `task367-player1-${suffix}@example.invalid`;
const secondEmail = `task367-player2-${suffix}@example.invalid`;
const password = `Task367-${randomUUID()}!`;
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${firstEmail}','${secondEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${firstEmail}','${secondEmail}');\n`
		}
	);
});

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
}

async function joinPlayer(page: Page, invite: string, email: string, name: string) {
	await page.goto(invite);
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email', { exact: true }).first().fill(email);
	await page.getByLabel('Display name').fill(name);
	await page.getByLabel('Password', { exact: true }).first().fill(password);
	await page.getByRole('button', { name: 'Create account and join' }).click();
	await page.waitForURL('**/');
}

test('DM assigns token vision to one player and server filters the other player', async ({ browser }) => {
	test.setTimeout(240000);
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	const output = execFileSync(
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
			dmEmail,
			'--name',
			'Task 367 DM',
			'--campaign',
			'Task 367 visibility'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext();
	const dm = await dmContext.newPage();
	await dm.setExtraHTTPHeaders(forwardedHeaders);
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}`);
	const inviteFor = async () => {
		await dm.getByLabel('Invite role').selectOption('player');
		await dm.getByRole('button', { name: 'Create invite' }).click();
		const invite = await dm.getByLabel('Invite link').inputValue();
		expect(invite).toBeTruthy();
		return invite;
	};
	const first = await browser.newPage();
	await first.setExtraHTTPHeaders(forwardedHeaders);
	await joinPlayer(first, await inviteFor(), firstEmail, 'Task 367 Player One');
	await dm.goto(`/campaigns/${campaignId}`);
	const second = await browser.newPage();
	await second.setExtraHTTPHeaders(forwardedHeaders);
	await joinPlayer(second, await inviteFor(), secondEmail, 'Task 367 Player Two');
	await Promise.all([
		dm.goto(`/campaigns/${campaignId}/table`),
		first.goto(`/campaigns/${campaignId}/table`),
		second.goto(`/campaigns/${campaignId}/table`)
	]);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(first.getByLabel('Visible tokens')).toBeVisible();
	await expect(second.getByLabel('Visible tokens')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/ashen-keep.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Warden');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const box = await dm.locator('canvas:not(.dice-canvas)').boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await dm.mouse.click(originX + 735 * scale, originY + 455 * scale);
	await dm.getByRole('button', { name: 'Edit Warden' }).click();
	await expect(dm.getByLabel('Owner')).toBeVisible();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 367 Player One' });
	// Vision is set from the item menu. The panel has no vision input.
	await dm.mouse.click(originX + 735 * scale, originY + 455 * scale, { button: 'right' });
	await dm.getByRole('menuitem', { name: 'Vision' }).click();
	await dm.getByRole('menuitemradio', { name: 'Darkvision 60 ft' }).click();
	await expect(first.getByLabel('Visible tokens').getByText(/Warden at/)).toBeVisible();
	await expect(second.getByLabel('Visible tokens').locator('li')).toHaveCount(0);
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Goblin');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await expect(first.getByLabel('Visible tokens').getByText(/Goblin at/)).toBeVisible();
	await expect(second.getByLabel('Visible tokens').locator('li')).toHaveCount(0);
	await dm.mouse.click(originX + 735 * scale, originY + 455 * scale, { button: 'right' });
	await dm.getByRole('menuitem', { name: 'Vision' }).click();
	await dm.getByRole('menuitemradio', { name: 'Normal' }).click();
	await expect(first.getByLabel('Visible tokens').locator('li')).toHaveCount(0);
	await expect(second.getByLabel('Visible tokens').locator('li')).toHaveCount(0);
	await dmContext.close();
	await first.context().close();
	await second.context().close();
});
