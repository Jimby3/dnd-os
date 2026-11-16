import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const dmEmail = `task322-${randomUUID()}@example.invalid`;
const playerEmail = `task322-player-${randomUUID()}@example.invalid`;
const password = `Task322-${randomUUID()}!`;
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
}

// The page point of a map point, in the fitted view.
async function mapPoint(page: Page, x: number, y: number): Promise<[number, number]> {
	const canvas = page.locator('canvas:not(.dice-canvas)');
	const box = await canvas.boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	return [originX + x * scale, originY + y * scale];
}

async function moveToMap(page: Page, x: number, y: number) {
	await page.mouse.move(...(await mapPoint(page, x, y)), { steps: 4 });
}

// The live pointer names, from the canvas host.
const pointers = (page: Page) => page.locator('[data-pointers]');

test('DM and player share live pointers and permissions can disable player pointers', async ({ browser }) => {
	test.setTimeout(120000);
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
			'Task 322 DM',
			'--campaign',
			'Task 322 pointers'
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
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 322 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');
	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await moveToMap(player, 500, 400);
	await expect(pointers(dm)).toHaveAttribute('data-pointers', '');
	for (const page of [dm, player]) await page.getByRole('button', { name: 'Pointer', exact: true }).click();
	await moveToMap(player, 520, 410);
	await expect(pointers(dm)).toHaveAttribute('data-pointers', 'Task 322 Player (player)');
	await moveToMap(dm, 600, 450);
	await expect(pointers(player)).toHaveAttribute('data-pointers', 'Task 322 DM (dm)');
	await player.mouse.move(1, 1);
	await expect(pointers(dm)).toHaveAttribute('data-pointers', '');
	// A long-press on the empty map pings for everyone.
	await moveToMap(player, 300, 300);
	await player.mouse.down();
	await player.waitForTimeout(700);
	await player.mouse.up();
	await expect(dm.getByTestId('ping-status')).toHaveText('Task 322 Player pinged the map');
	await expect(player.getByTestId('ping-status')).toHaveText('Task 322 Player pinged the map');
	// A DM Shift+double-click pans each player view and tells the player.
	await player.mouse.move(1, 1);
	await player.waitForTimeout(2500);
	const canvas = player.locator('canvas:not(.dice-canvas)');
	const before = await canvas.screenshot();
	await moveToMap(dm, 1000, 650);
	await dm.keyboard.down('Shift');
	await dm.mouse.dblclick(...(await mapPoint(dm, 1000, 650)));
	await dm.keyboard.up('Shift');
	await expect(dm.getByTestId('ping-status')).toHaveText('Task 322 DM pinged the map');
	await expect(player.getByText('Task 322 DM moved your view')).toBeVisible();
	await dm.mouse.move(1, 1);
	await player.waitForTimeout(2500);
	expect((await canvas.screenshot()).equals(before)).toBe(false);
	const session = (await dmContext.cookies()).find((cookie) => cookie.name === 'session')?.value;
	expect(session).toBeTruthy();
	const backend = execFileSync('docker', ['compose', '-p', project, 'port', 'backend', '8080'], {
		encoding: 'utf8'
	}).trim();
	const api = process.env.DNDOS_API_URL ?? `http://${backend}`;
	const permission = await fetch(`${api}/api/campaigns/${campaignId}/permissions`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${session}` },
		body: JSON.stringify({ defaults: { 'map.pointer': false }, overrides: {} })
	});
	expect(permission.status).toBe(200);
	await moveToMap(player, 700, 500);
	await expect(pointers(dm)).toHaveAttribute('data-pointers', '');
	await dmContext.close();
	await playerContext.close();
});
