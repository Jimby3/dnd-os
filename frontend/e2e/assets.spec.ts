import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel } from './panels';

const email = `task366-${randomUUID()}@example.invalid`;
const playerEmail = `task366-player-${randomUUID()}@example.invalid`;
const password = 'Task366-Test-Password-1!';
const assetName = `Task 366 token ${randomUUID()}`;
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, address: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(address);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await expect(page.getByRole('alert')).toHaveCount(0);
	await page.waitForURL((url) => url.pathname === '/');
}

test('asset upload, search, favorite, placement, sync, and retained image', async ({ browser }) => {
	test.setTimeout(240000);
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	const result = execFileSync(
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
			'Task 366 DM',
			'--campaign',
			'Task 366 assets'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = result.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const context = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const dm = await context.newPage();
	await login(dm, email);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const playerContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const player = await playerContext.newPage();
	await player.goto(await dm.getByLabel('Invite link').inputValue());
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 366 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/');
	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(dm.getByLabel('Dungeon master tools')).toBeVisible();
	await openPanel(dm, 'Asset library');
	await dm.getByLabel('Name', { exact: true }).fill(assetName);
	await dm.locator('input[type=file]').setInputFiles({
		name: 'bad.svg',
		mimeType: 'image/svg+xml',
		buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg"/>')
	});
	await dm.getByRole('button', { name: 'Upload' }).click();
	await expect(dm.getByRole('alert').filter({ hasText: 'only PNG, JPEG, and WebP' })).toBeVisible();
	const png = Buffer.from(
		'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/pXcAAAAASUVORK5CYII=',
		'base64'
	);
	await dm
		.locator('input[type=file]')
		.setInputFiles({ name: 'token.png', mimeType: 'image/png', buffer: png });
	await dm.getByRole('button', { name: 'Upload' }).click();
	await expect(dm.getByText(assetName)).toHaveCount(1);
	const item = dm.locator('.asset').filter({ hasText: assetName });
	const img = await item.locator('img').getAttribute('src');
	expect(img).toBeTruthy();
	const assetId = img!.match(/assets\/([^/]+)\/image/)?.[1] ?? '';
	expect(assetId).toBeTruthy();
	await item.getByRole('button', { name: 'Favorite' }).click();
	await expect(item.getByRole('button', { name: 'Unfavorite' })).toBeVisible();
	await item.getByRole('button', { name: 'Place' }).click();
	await expect(dm.getByLabel('Visible tokens').getByText(assetName)).toHaveCount(1);
	const privateName = `Task 366 private ${randomUUID()}`;
	await dm.getByLabel('Name', { exact: true }).fill(privateName);
	await dm.locator('section[aria-label="Asset library"] select').last().selectOption('prop');
	await dm.getByLabel('Private to me').check();
	await dm
		.locator('input[type=file]')
		.setInputFiles({ name: 'private.png', mimeType: 'image/png', buffer: png });
	await dm.getByRole('button', { name: 'Upload' }).click();
	const privateItem = dm.locator('.asset').filter({ hasText: privateName });
	await expect(privateItem).toBeVisible();
	// Task 462: the asset library is DM only.
	const libraryStatus = await player.evaluate(
		async ([campaign, query]) =>
			(await fetch(`/api/campaigns/${campaign}/assets?name=${encodeURIComponent(query)}`)).status,
		[campaignId, privateName]
	);
	expect(libraryStatus).toBe(403);
	await privateItem.getByRole('button', { name: 'Place' }).click();
	await expect(player.getByLabel('Placed assets').getByText(/prop asset at/)).toBeVisible();
	const privateURL = await privateItem.locator('img').getAttribute('src');
	const privateID = privateURL!.match(/assets\/([^/]+)\/image/)?.[1] ?? '';
	const privateImageStatus = await player.evaluate(async (path) => {
		const response = await fetch(path);
		return response.status;
	}, `/api/assets/${privateID}/image?campaign=${campaignId}`);
	expect(privateImageStatus).toBe(200);
	await dm.reload();
	await expect(dm.getByLabel('Visible tokens').getByText(assetName)).toHaveCount(1);
	await expect(dm.getByLabel('Placed assets').getByText(/prop asset at/)).toBeVisible();
	await dm.waitForTimeout(1200);
	await openPanel(dm, 'Asset library');
	await dm.locator('.asset').filter({ hasText: assetName }).getByRole('button', { name: 'Remove' }).click();
	await expect(dm.getByRole('status').filter({ hasText: 'Asset removed from search' })).toBeVisible();
	const imageCheck = await player.evaluate(async (path) => {
		const response = await fetch(path);
		return { status: response.status, body: await response.text() };
	}, `/api/assets/${assetId}/image?campaign=${campaignId}`);
	expect(imageCheck.status, imageCheck.body).toBe(200);
	await dm.setViewportSize({ width: 1400, height: 860 });
	await openPanel(dm, 'Map');
	await dm.getByRole('button', { name: 'Choose Dwarven Forge Cavern' }).click();
	await expect(dm.getByLabel('Grid size')).toHaveValue('96');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	const confirmMap = dm.getByRole('alertdialog', { name: 'Confirm map change' });
	if (await confirmMap.isVisible()) await confirmMap.getByRole('button', { name: 'Change map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await openPanel(dm, 'Tokens');
	await expect(dm.getByRole('list', { name: 'Token presets' }).getByRole('button')).toHaveCount(20);
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await expect(dm.getByLabel('Visible tokens').getByText(/Fighter at/)).toBeVisible();
	await dm.getByRole('button', { name: 'Close Tokens' }).click();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	await dm.screenshot({ path: test.info().outputPath('sample-art-desktop.png') });
	await dm.setViewportSize({ width: 390, height: 800 });
	await dm.getByRole('button', { name: 'Fit map' }).click();
	await dm.screenshot({ path: test.info().outputPath('sample-art-phone.png') });
	await context.close();
	await playerContext.close();
});
