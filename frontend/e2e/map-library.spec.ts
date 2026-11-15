import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test, expect, type Page } from '@playwright/test';
import { openPanel } from './panels';

const dmEmail = `task309-${randomUUID()}@example.invalid`;
const playerEmail = `task309-player-${randomUUID()}@example.invalid`;
const password = `Task309-${randomUUID()}!`;
const shots = process.env.T309_SHOTS;
let campaignId = '';

test.afterAll(() => {
	execFileSync(
		'docker',
		[
			'compose',
			'-p',
			process.env.DNDOS_COMPOSE_PROJECT!,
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
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}

// Uploads a map from the Map panel and closes the grid alignment dialog it opens.
async function uploadMap(page: Page, name: string, file: string) {
	await page.getByLabel('Map image file').setInputFiles({
		name: `${name}.webp`,
		mimeType: 'image/webp',
		buffer: readFileSync(`static/maps/${file}`)
	});
	await page.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByRole('button', { name: `Choose ${name}` })).toBeVisible();
}

test('the DM finds, stars, applies, renames, and deletes a map in the Map panel', async ({ browser }) => {
	test.setTimeout(180000);
	const output = execFileSync(
		'docker',
		[
			'compose',
			'-p',
			process.env.DNDOS_COMPOSE_PROJECT!,
			'exec',
			'-T',
			'backend',
			'/backend',
			'create-owner',
			'--email',
			dmEmail,
			'--name',
			'Task 309 DM',
			'--campaign',
			'Task 309 maps'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dm = await (await browser.newContext({ viewport: { width: 1400, height: 860 } })).newPage();
	const errors: string[] = [];
	dm.on('pageerror', (e) => errors.push(e.message));
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const player = await (await browser.newContext()).newPage();
	await player.goto(await dm.getByLabel('Invite link').inputValue());
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 309 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/');

	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByRole('button', { name: 'Map', exact: true })).toHaveCount(0);
	await openPanel(dm, 'Map');
	const tiles = dm.getByRole('list', { name: 'Maps' });
	await expect(tiles.getByRole('button', { name: /^Choose / })).toHaveCount(4);
	await uploadMap(dm, 'Cellar', 'tavern-roadside-inn-48x27.thumb.webp');
	await uploadMap(dm, 'Crypt', 'dungeon-lich-tomb-48x27.thumb.webp');
	await expect(tiles.getByRole('button', { name: /^Choose / })).toHaveCount(6);

	// Search filters as the DM types. A star sorts the map first.
	await dm.getByLabel('Search maps').fill('cel');
	await expect(tiles.getByRole('button', { name: /^Choose / })).toHaveCount(1);
	await tiles.getByRole('button', { name: 'Favorite Cellar' }).click();
	await expect(tiles.getByRole('button', { name: 'Favorite Cellar' })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await dm.getByLabel('Search maps').fill('');
	await expect(tiles.getByRole('button', { name: /^Choose / }).first()).toHaveAccessibleName('Choose Cellar');

	// One tile click and Apply map.
	await tiles.getByRole('button', { name: 'Choose Cellar' }).click();
	await expect(tiles.getByRole('button', { name: 'Choose Cellar' })).toHaveAttribute('aria-pressed', 'true');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await expect(player.getByText('Map rendered')).toBeAttached();

	if (shots) {
		await tiles.getByRole('button', { name: 'More for Crypt' }).click();
		await expect(dm.getByRole('menu', { name: 'Crypt' })).toBeVisible();
		await dm.screenshot({ path: `${shots}/map-panel-menu-desktop.png` });
		await dm.keyboard.press('Escape');
		await dm.getByLabel('Search maps').fill('c');
		await dm.screenshot({ path: `${shots}/map-panel-search-desktop.png` });
		await dm.getByLabel('Search maps').fill('');
	}

	// Right-click opens the tile menu. Only own uploads can be renamed.
	await tiles.getByRole('button', { name: 'Choose Roadside Inn' }).click({ button: 'right' });
	await expect(dm.getByRole('menuitem', { name: 'Favorite' })).toBeVisible();
	await expect(dm.getByRole('menuitem', { name: 'Rename…' })).toHaveCount(0);
	await dm.keyboard.press('Escape');
	await tiles.getByRole('button', { name: 'Choose Cellar' }).click({ button: 'right' });
	await dm.getByRole('menuitem', { name: 'Rename…' }).click();
	await dm.getByRole('dialog', { name: 'Rename Cellar' }).getByLabel('Name').fill('Wine cellar');
	await dm.getByRole('button', { name: 'Save' }).click();
	await expect(dm.getByText('Map renamed')).toBeVisible();
	await expect(tiles.getByRole('button', { name: 'Choose Wine cellar' })).toBeVisible();

	// Delete waits for the Undo toast.
	await tiles.getByRole('button', { name: 'More for Crypt' }).click();
	await dm.getByRole('menuitem', { name: 'Delete' }).click();
	await expect(tiles.getByRole('button', { name: 'Choose Crypt' })).toHaveCount(0);
	await dm.getByRole('status').getByRole('button', { name: 'Undo' }).click();
	await expect(tiles.getByRole('button', { name: 'Choose Crypt' })).toBeVisible();
	await tiles.getByRole('button', { name: 'More for Crypt' }).click();
	await dm.getByRole('menuitem', { name: 'Delete' }).click();
	await expect(dm.getByText('Crypt deleted')).toBeVisible();
	await expect(dm.getByText('Crypt deleted')).toHaveCount(0, { timeout: 10000 });
	const names = await dm.evaluate(
		async (campaign) =>
			(
				(await (await fetch(`/api/campaigns/${campaign}/assets?kind=map`)).json()).assets as {
					name: string;
				}[]
			).map((a) => a.name),
		campaignId
	);
	expect(names).toContain('Wine cellar');
	expect(names).not.toContain('Crypt');

	// The asset library no longer lists maps.
	await openPanel(dm, 'Asset library');
	await expect(dm.locator('section[aria-label="Asset library"] option[value="map"]')).toHaveCount(0);
	await expect(dm.locator('.asset').filter({ hasText: 'Wine cellar' })).toHaveCount(0);
	expect(errors).toEqual([]);

	if (shots) {
		await uploadMapFromPanel(dm);
		await dm.setViewportSize({ width: 390, height: 800 });
		await dm.reload();
		await expect(dm.getByText('Connected')).toBeVisible();
		await openPanel(dm, 'Map');
		await tiles.getByRole('button', { name: 'Choose Crypt 2' }).click({ button: 'right' });
		await expect(dm.getByRole('menu', { name: 'Crypt 2' })).toBeVisible();
		await dm.screenshot({ path: `${shots}/map-panel-menu-phone.png` });
		await dm.keyboard.press('Escape');
		await dm.getByLabel('Search maps').fill('c');
		await dm.screenshot({ path: `${shots}/map-panel-search-phone.png` });
	}
});

// A sixth map for the phone screenshots.
async function uploadMapFromPanel(page: Page) {
	await openPanel(page, 'Map');
	await uploadMap(page, 'Crypt 2', 'dungeon-lich-tomb-48x27.thumb.webp');
}
