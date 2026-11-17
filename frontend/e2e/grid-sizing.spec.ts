import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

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
// Set TASK364_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK364_SHOTS;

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

function sql(query: string) {
	return execFileSync(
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
			'psql -tA -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
		],
		{ input: query, encoding: 'utf8' }
	).trim();
}
const stored = (key: string) =>
	JSON.parse(sql(`SELECT state->'${key}' FROM room_state WHERE campaign_id='${campaignId}';`) || 'null');

async function at(page: Page, list: string, pattern: string) {
	const text = await page
		.getByLabel(list)
		.getByText(new RegExp(`^\\s*${pattern} at`))
		.textContent();
	const [, x, y] = text!.match(/at (-?\d+), (-?\d+)/)!;
	return { x: Number(x), y: Number(y) };
}

// Screen point of a map point while the 1400x900 map is fitted to the canvas.
async function screen(page: Page, x: number, y: number) {
	const box = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const scale = Math.min(box.width / 1400, box.height / 900) * 0.96;
	return {
		x: box.x + (box.width - 1400 * scale) / 2 + x * scale,
		y: box.y + (box.height - 900 * scale) / 2 + y * scale
	};
}

async function drag(page: Page, from: [number, number], to: [number, number]) {
	const a = await screen(page, ...from),
		b = await screen(page, ...to);
	await page.mouse.move(a.x, a.y);
	await page.mouse.down();
	await page.mouse.move(b.x, b.y, { steps: 5 });
	await page.mouse.up();
}

async function click(page: Page, x: number, y: number) {
	const p = await screen(page, x, y);
	await page.mouse.click(p.x, p.y);
}

// fit refits the map at phone size and after. Refitting mid wall chain moved later clicks (cause not found).
async function shoot(page: Page, name: string, fit = false) {
	if (!shots) return;
	await page.screenshot({ path: `${shots}/${name}-desktop.png` });
	const size = page.viewportSize()!;
	await page.setViewportSize({ width: 390, height: 800 });
	await page.waitForTimeout(300);
	if (fit) await page.getByRole('button', { name: 'Fit map' }).click();
	await page.waitForTimeout(300);
	await page.screenshot({ path: `${shots}/${name}-phone.png` });
	await page.setViewportSize(size);
	await page.waitForTimeout(300);
	if (fit) await page.getByRole('button', { name: 'Fit map' }).click();
	await page.waitForTimeout(300);
}

test('DM sizes by handle, snaps fog and walls, and chains and deletes walls', async ({ browser }) => {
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
	const viewport = { width: 1400, height: 860 };
	const dmContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders, viewport });
	const dm = await dmContext.newPage();
	await login(dm, email);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders, viewport });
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
	await (await mapURL(dm)).fill('/maps/ashen-keep.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	// The bare checkboxes are gone. The zoom cluster has the toggles, for the DM only.
	await expect(dm.getByLabel('Snap positions')).toHaveCount(0);
	await dm.keyboard.press('Escape');
	const magnet = dm.getByRole('button', { name: 'Snap to grid' }),
		gridToggle = dm.getByRole('button', { name: 'Show grid' });
	await expect(magnet).toHaveAttribute('aria-pressed', 'true');
	await magnet.click();
	await expect(magnet).toHaveAttribute('aria-pressed', 'false');
	await magnet.click();
	await expect(magnet).toHaveAttribute('aria-pressed', 'true');
	await gridToggle.click();
	await expect(gridToggle).toHaveAttribute('aria-pressed', 'false');
	await gridToggle.click();
	await expect(gridToggle).toHaveAttribute('aria-pressed', 'true');
	await expect(player.getByRole('button', { name: 'Snap to grid' })).toHaveCount(0);
	await expect(player.getByRole('button', { name: 'Show grid' })).toHaveCount(0);

	await openPanel(dm, 'Tokens');
	await expect(dm.getByLabel('Selected token size (squares)')).toHaveCount(0);
	await dm.getByLabel('Name (optional)').fill('Hero');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await dm.getByRole('button', { name: 'Hero', exact: true }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 331 player' });
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();

	// Give Hero darkvision from the item menu, so the player sees the token.
	const hero = await at(dm, 'Visible tokens', 'Hero');
	const heroPoint = await screen(dm, hero.x, hero.y);
	await dm.mouse.click(heroPoint.x, heroPoint.y, { button: 'right' });
	await dm.getByRole('menuitem', { name: 'Vision' }).click();
	await dm.getByRole('menuitemradio', { name: 'Darkvision 60 ft' }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');

	// Select Hero and drag the corner handle one square out: 2x2, top-left corner kept.
	await click(dm, hero.x, hero.y);
	await expect(dm.getByRole('toolbar', { name: 'Selected tokens' })).toBeVisible();
	await shoot(dm, 'token-handle', true);
	await drag(dm, [hero.x + 35, hero.y + 35], [hero.x + 108, hero.y + 100]);
	await expect(player.getByLabel('Visible tokens')).toContainText(
		`Hero at ${hero.x + 35}, ${hero.y + 35}, 2×2`
	);

	// A plain drag snaps. Alt places the token off grid.
	await drag(dm, [hero.x + 35, hero.y + 35], [hero.x + 175, hero.y + 35]);
	await expect(player.getByLabel('Visible tokens')).toContainText(`Hero at ${hero.x + 175}, ${hero.y + 35}`);
	await dm.keyboard.down('Alt');
	await drag(dm, [hero.x + 175, hero.y + 35], [hero.x + 195, hero.y + 47]);
	await dm.keyboard.up('Alt');
	await expect(player.getByLabel('Visible tokens')).toContainText(/Hero at \d+, \d+, 2×2/);
	const free = await at(player, 'Visible tokens', 'Hero');
	expect(Math.abs(free.x - (hero.x + 195))).toBeLessThanOrEqual(2);
	expect(Math.abs(free.y - (hero.y + 47))).toBeLessThanOrEqual(2);

	// A prop resizes by its handle too.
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
	await expect(dm.getByLabel('Selected placement size (squares)')).toHaveCount(0);
	await expect(player.getByLabel('Placed assets')).toContainText('prop asset at', { timeout: 15000 });
	await dm.keyboard.press('Escape');
	const prop = await at(dm, 'Placed assets', 'prop asset');
	await click(dm, prop.x, prop.y);
	await drag(dm, [prop.x + 35, prop.y + 35], [prop.x + 105, prop.y + 105]);
	await expect(player.getByLabel('Placed assets')).toContainText(
		`prop asset at ${prop.x + 35}, ${prop.y + 35}, 2×2`
	);

	// A sloppy fog rectangle lands on half-grid points.
	await dm.getByRole('button', { name: 'Fog', exact: true }).click();
	await drag(dm, [283, 298], [567, 482]);
	await expect.poll(() => stored('fog')?.length ?? 0).toBe(1);
	for (const point of stored('fog')[0].points) for (const v of point) expect(v % 35).toBe(0);

	// Walls chain: click, click, click, double-click. Each segment snaps.
	await dm.getByRole('button', { name: 'Walls', exact: true }).click();
	await click(dm, 284, 276);
	await click(dm, 486, 283);
	await click(dm, 494, 487);
	const end = await screen(dm, 277, 492);
	await dm.mouse.move(end.x - 20, end.y);
	await dm.mouse.move(end.x - 6, end.y - 4);
	await expect(dm.getByRole('group', { name: 'Wall actions' })).toBeVisible();
	await shoot(dm, 'wall-chain');
	await dm.mouse.dblclick(end.x, end.y);
	await expect.poll(() => stored('walls')?.length ?? 0).toBe(3);
	expect(
		stored('walls').map((w: { x1: number; y1: number; x2: number; y2: number }) => [w.x1, w.y1, w.x2, w.y2])
	).toEqual([
		[280, 280, 490, 280],
		[490, 280, 490, 490],
		[490, 490, 280, 490]
	]);
	// Click a wall, then Delete removes it on the canvas.
	await click(dm, 490, 385);
	await expect(dm.getByRole('button', { name: 'Delete wall' })).toBeVisible();
	await dm.keyboard.press('Delete');
	await expect.poll(() => stored('walls')?.length ?? 0).toBe(2);
	await openPanel(dm, 'Shapes');
	await expect(dm.getByText(/^Wall \d/)).toHaveCount(0);

	await dm.reload();
	await player.reload();
	await expect(player.getByLabel('Visible tokens')).toContainText(/Hero at \d+, \d+, 2×2/);
	await expect(player.getByLabel('Placed assets')).toContainText('2×2');
	await dmContext.close();
	await playerContext.close();
});
