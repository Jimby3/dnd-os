import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel } from './panels';

const email = `task331-${randomUUID()}@example.invalid`;
const playerEmail = `task331-player-${randomUUID()}@example.invalid`;
const password = 'Task331-Test-Password-1!';
const propName = `Task 331 prop ${randomUUID()}`;
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
let campaignId = '';

test.afterAll(() => {
	execFileSync(
		'docker',
		[
			'compose',
			...composeArgs,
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, address: string) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(address);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
}

test('DM sizes and moves a token and prop; player and reload see accepted state', async ({ browser }) => {
	test.setTimeout(240000);
	const result = execFileSync(
		'docker',
		[
			'compose',
			...composeArgs,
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
			'Task 331 DM',
			'--campaign',
			'Task 331 grid'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = result.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const dm = await dmContext.newPage();
	await login(dm, email);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 331 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	await player.goto(`/campaigns/${campaignId}/table`);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await dm.getByLabel('Map URL').fill('/maps/ashen-keep.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await dm.getByLabel('Show grid').uncheck();
	await dm.getByLabel('Snap positions').uncheck();
	await dm.getByLabel('Snap positions').check();
	await dm.getByLabel('Show grid').check();
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Hero');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await dm.getByRole('button', { name: 'Hero', exact: true }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 331 player' });
	await dm.getByLabel('Vision radius (squares)').fill('10');
	await dm.getByLabel('Vision radius (squares)').press('Tab');
	await dm.getByLabel('Selected token size (squares)').fill('2');
	await dm.getByLabel('Selected token size (squares)').press('Tab');
	await expect(player.getByLabel('Visible tokens').getByText(/Hero at 770, 490/)).toBeVisible();
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const canvas = dm.locator('canvas:not(.dice-canvas)');
	const box = await canvas.boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await dm.mouse.click(originX + 400 * scale, originY + 300 * scale);
	await expect(dm.getByRole('button', { name: 'Edit Hero' })).toHaveCount(0);
	await dm.mouse.move(originX + 770 * scale, originY + 490 * scale);
	await dm.mouse.down();
	await expect(dm.getByRole('button', { name: 'Edit Hero' })).toBeVisible();
	await dm.mouse.move(originX + 910 * scale, originY + 490 * scale);
	await dm.mouse.up();
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at 910, 490', {
		timeout: 15000
	});
	await openPanel(dm, 'Asset library');
	const png = Buffer.from(
		'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/pXcAAAAASUVORK5CYII=',
		'base64'
	);
	await dm.getByLabel('Name', { exact: true }).fill(propName);
	await dm.locator('section[aria-label="Asset library"] select').last().selectOption('prop');
	await dm
		.locator('input[type=file]')
		.setInputFiles({ name: 'prop.png', mimeType: 'image/png', buffer: png });
	await dm.getByRole('button', { name: 'Upload' }).click();
	await dm.locator('.asset').filter({ hasText: propName }).getByRole('button', { name: 'Place' }).click();
	await dm.getByRole('button', { name: 'prop', exact: true }).click();
	await dm.getByLabel('Selected placement size (squares)').fill('2');
	await dm.getByLabel('Selected placement size (squares)').press('Tab');
	await expect(player.getByLabel('Placed assets')).toContainText('prop asset at 770, 490', {
		timeout: 15000
	});
	await dm.mouse.click(originX + 400 * scale, originY + 300 * scale);
	await dm.mouse.move(originX + 770 * scale, originY + 490 * scale);
	await dm.mouse.down();
	await dm.mouse.move(originX + 770 * scale, originY + 630 * scale);
	await dm.mouse.up();
	await expect(player.getByLabel('Placed assets')).toContainText('prop asset at 770, 630');
	await dm.reload();
	await player.reload();
	await expect(dm.getByLabel('Visible tokens')).toContainText('Hero at 910, 490');
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at 910, 490');
	await expect(player.getByLabel('Placed assets')).toContainText('prop asset at 770, 630');
	await dmContext.close();
	await playerContext.close();
});
