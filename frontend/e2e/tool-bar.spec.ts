import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel } from './panels';

const dmEmail = `task393-${randomUUID()}@example.invalid`;
const playerEmail = `task393-player-${randomUUID()}@example.invalid`;
const password = `Task393-${randomUUID()}!`;
let campaignId = '';

test.afterAll(() => {
	if (!campaignId) return;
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
			input: `DELETE FROM campaigns WHERE id='${campaignId}';\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');\n`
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

async function moveToMap(page: Page, x: number, y: number) {
	const canvas = page.locator('canvas:not(.dice-canvas)');
	const box = await canvas.boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await page.mouse.move(originX + x * scale, originY + y * scale, { steps: 4 });
}

test('tool bar splits DM and player tools, keys switch tools, and undo restores fog', async ({ browser }) => {
	test.setTimeout(180000);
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
			'Task 393 DM',
			'--campaign',
			'Task 393 pointers'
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
	await player.getByLabel('Display name').fill('Task 393 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');
	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await dm.getByRole('button', { name: 'Choose frost-cavern.svg' }).click();
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	const dmTools = dm.getByRole('toolbar', { name: 'Table tools' });
	const playerTools = player.getByRole('toolbar', { name: 'Table tools' });
	// The DM sees Fog and Walls. A player does not.
	await expect(playerTools.getByRole('button', { name: 'Move', exact: true })).toBeVisible();
	for (const name of ['Fog', 'Walls', 'Tokens', 'Map'])
		await expect(dmTools.getByRole('button', { name, exact: true })).toBeVisible();
	for (const name of ['Fog', 'Walls', 'Tokens', 'Map', 'Asset library'])
		await expect(playerTools.getByRole('button', { name, exact: true })).toHaveCount(0);
	// A player with map.measure off sees Measure disabled.
	await expect(playerTools.getByRole('button', { name: 'Measure', exact: true })).not.toHaveAttribute(
		'aria-disabled',
		'true'
	);
	const session = (await dmContext.cookies()).find((cookie) => cookie.name === 'session')?.value;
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
	await expect(playerTools.getByRole('button', { name: 'Measure', exact: true })).toHaveAttribute(
		'aria-disabled',
		'true'
	);
	// Letter keys switch tools. Digits switch modes. Hidden and disabled tools ignore keys.
	const pressed = (page: Page, name: string) =>
		page.getByRole('button', { name, exact: true }).getAttribute('aria-pressed');
	for (const [key, name] of [
		['h', 'Pan'],
		['f', 'Fog'],
		['w', 'Walls'],
		['d', 'Draw'],
		['m', 'Measure'],
		['q', 'Pointer'],
		['t', 'Text'],
		['v', 'Move']
	]) {
		await dm.keyboard.press(key);
		expect(await pressed(dm, name)).toBe('true');
	}
	await dm.keyboard.press('f');
	await dm.keyboard.press('2');
	expect(await pressed(dm, 'Hide')).toBe('true');
	await dm.keyboard.press('4');
	expect(await pressed(dm, 'Polygon')).toBe('true');
	await dm.keyboard.press('1');
	await dm.keyboard.press('3');
	await dm.keyboard.press('v');
	await player.keyboard.press('f');
	expect(await pressed(player, 'Move')).toBe('true');
	await player.keyboard.press('m');
	expect(await pressed(player, 'Measure')).toBe('false');
	// Keys do nothing while typing in the chat input.
	await dm.getByRole('tab', { name: 'Chat' }).click();
	await dm.getByRole('textbox').first().click();
	await dm.keyboard.type('fd');
	expect(await pressed(dm, 'Move')).toBe('true');
	await dm.getByRole('textbox').first().fill('');
	await dm.locator('body').click({ position: { x: 5, y: 5 } });
	// Draw a fog rect. Undo removes it. Redo restores it.
	await dm.keyboard.press('f');
	await dm.keyboard.press('1');
	await moveToMap(dm, 400, 300);
	await dm.mouse.down();
	await moveToMap(dm, 700, 500);
	await dm.mouse.up();
	await openPanel(dm, 'Shapes');
	const shape = dm.getByRole('button', { name: 'Reveal rect 1', exact: true });
	await expect(shape).toBeVisible();
	await dm.keyboard.press('Control+z');
	await expect(shape).toHaveCount(0);
	await dm.keyboard.press('Control+Shift+z');
	await expect(shape).toBeVisible();
	// Escape closes the open DM panel.
	await dm.keyboard.press('Escape');
	await expect(shape).toHaveCount(0);
	await expect(dm.getByRole('button', { name: 'Shapes', exact: true })).toHaveAttribute(
		'aria-pressed',
		'false'
	);
	await dmContext.close();
	await playerContext.close();
});
