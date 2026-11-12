import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';

const dmEmail = `task316-${randomUUID()}@example.invalid`;
const playerEmail = `task316-player-${randomUUID()}@example.invalid`;
const password = `Task316-${randomUUID()}!`;
let campaignId = '';

test.afterAll(() => {
	const project = process.env.DNDOS_COMPOSE_PROJECT ?? 'dnd-os';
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
}

async function measure(page: Page, mode: 'Line' | 'Range', owner: Page, kind: 'line' | 'range') {
	if (await page.getByRole('button', { name: 'Measure', exact: true }).count())
		await page.getByRole('button', { name: 'Measure', exact: true }).click();
	const dmControls = page.getByLabel('Measure tools');
	const controls = (await dmControls.count()) ? dmControls : page.getByLabel('Measure map');
	await controls.getByRole('button', { name: mode, exact: true }).click();
	const canvas = page.locator('canvas:not(.dice-canvas)');
	const box = await canvas.boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await page.mouse.move(originX + 800 * scale, originY + 650 * scale);
	await page.mouse.down();
	await page.mouse.move(originX + 940 * scale, originY + 650 * scale, { steps: 8 });
	await expect(owner.getByLabel('Active measurements')).toContainText(`measures ${kind}: 20.0 feet`);
	await page.mouse.up();
	await expect(page.getByLabel('Active measurements')).toBeEmpty();
	await controls.getByRole('button', { name: mode, exact: true }).click();
}

test('DM and player share line and range measurements with map scale and permission checks', async ({
	browser
}) => {
	test.setTimeout(120000);
	const project = process.env.DNDOS_COMPOSE_PROJECT ?? 'dnd-os';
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
			'Task 316 DM',
			'--campaign',
			'Task 316 measure smoke'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext();
	const dm = await dmContext.newPage();
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext();
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 316 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');
	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByText('Connected')).toBeVisible();
	await dm.getByRole('button', { name: 'Map', exact: true }).click();
	await dm.getByRole('button', { name: 'Choose frost-cavern.svg' }).click();
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByLabel('Feet per grid square').fill('10');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await measure(dm, 'Line', player, 'line');
	await measure(player, 'Range', dm, 'range');
	const session = (await dmContext.cookies()).find((cookie) => cookie.name === 'session')?.value;
	expect(session).toBeTruthy();
	const backend = execFileSync('docker', ['compose', '-p', project, 'port', 'backend', '8080'], {
		encoding: 'utf8'
	}).trim();
	const api = process.env.DNDOS_API_URL ?? `http://${backend}`;
	const permission = await fetch(`${api}/api/campaigns/${campaignId}/permissions`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${session}` },
		body: JSON.stringify({ defaults: { 'map.measure': false }, overrides: {} })
	});
	expect(permission.status).toBe(200);
	await expect(player.getByLabel('Measure map').getByRole('button', { name: 'Line' })).toBeDisabled();
	await expect(player.getByLabel('Measure map').getByRole('button', { name: 'Range' })).toBeDisabled();
	await dm.getByRole('button', { name: 'Map', exact: true }).click();
	await dm.getByRole('button', { name: 'Choose ashen-keep.svg' }).click();
	await expect(dm.getByLabel('Feet per grid square')).toHaveValue('10');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await dmContext.close();
	await playerContext.close();
});
