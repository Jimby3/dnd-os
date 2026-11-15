import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const email = `task359-${randomUUID()}@example.invalid`;
const playerEmail = `task359-player-${randomUUID()}@example.invalid`;
const password = 'Task359-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
// Set TASK359_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK359_SHOTS;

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

// Screen point of a map point while the 1400x900 map is fitted to the canvas.
async function screen(page: Page, x: number, y: number) {
	const box = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const scale = Math.min(box.width / 1400, box.height / 900) * 0.96;
	return {
		x: box.x + (box.width - 1400 * scale) / 2 + x * scale,
		y: box.y + (box.height - 900 * scale) / 2 + y * scale
	};
}

// Press at the first map point, move through the others, and release.
async function drag(page: Page, points: [number, number][], release = true) {
	const [first, ...rest] = points;
	const start = await screen(page, ...first);
	await page.mouse.move(start.x, start.y);
	await page.mouse.down();
	for (const p of rest) {
		const s = await screen(page, ...p);
		await page.mouse.move(s.x, s.y, { steps: 4 });
	}
	if (release) await page.mouse.up();
}

const tool = (page: Page, name: string) =>
	page.getByRole('toolbar', { name: 'Table tools' }).getByRole('button', { name, exact: true }).click();
const mode = (page: Page, name: string) => page.getByRole('button', { name, exact: true }).click();
const drawings = (page: Page) => page.getByLabel('Drawings', { exact: true });

test('DM and player draw, erase, write, move, delete, and clear drawings', async ({ browser }) => {
	test.setTimeout(300000);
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
			'Task 359 DM',
			'--campaign',
			'Task 359 drawing'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	const campaignId = result.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext({
		extraHTTPHeaders: forwardedHeaders,
		viewport: { width: 1400, height: 860 }
	});
	const dm = await dmContext.newPage();
	await login(dm, email);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext({
		extraHTTPHeaders: forwardedHeaders,
		viewport: { width: 1400, height: 860 }
	});
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 359 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	await player.goto(`/campaigns/${campaignId}/table`);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await expect(dm.getByLabel('Map URL')).toHaveValue('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await expect(dm.getByLabel('Grid size')).toHaveValue('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await dm.keyboard.press('Escape');
	await expect(player.getByText('Map rendered')).toBeAttached();
	for (const page of [dm, player]) await page.getByRole('button', { name: 'Fit map' }).click();

	// The player draws a rectangle. The DM sees it.
	await tool(player, 'Draw');
	await mode(player, 'Rectangle');
	if (shots) await player.screenshot({ path: `${shots}/draw-tool-desktop.png` });
	await drag(
		player,
		[
			[400, 300],
			[600, 450]
		],
		false
	);
	if (shots) await player.screenshot({ path: `${shots}/shape-drag-desktop.png` });
	await player.mouse.up();
	await expect(drawings(dm)).toContainText(/Rectangle at 40\d, 30\d/);
	await expect(drawings(player)).toContainText(/Rectangle at 40\d, 30\d, yours/);

	// The player erases the rectangle across its left edge.
	await mode(player, 'Eraser');
	await drag(player, [
		[380, 375],
		[420, 375]
	]);
	await expect(drawings(dm)).not.toContainText('Rectangle');

	// The DM draws a line. The player cannot erase it.
	await tool(dm, 'Draw');
	await mode(dm, 'Line');
	await drag(dm, [
		[500, 600],
		[800, 600]
	]);
	await expect(drawings(player)).toContainText(/Line at 50\d, 60\d/);
	await drag(player, [
		[650, 570],
		[650, 630]
	]);
	await player.waitForTimeout(500);
	await expect(drawings(dm)).toContainText('Line at');
	await expect(drawings(player)).toContainText('Line at');

	// The DM adds a note at the click point.
	await tool(dm, 'Text');
	const notePoint = await screen(dm, 300, 200);
	await dm.mouse.click(notePoint.x, notePoint.y);
	const noteBox = dm.getByLabel('Note text');
	await expect(noteBox).toBeFocused();
	await noteBox.pressSequentially('Door');
	if (shots) await dm.screenshot({ path: `${shots}/text-box-desktop.png` });
	await noteBox.press('Enter');
	await expect(noteBox).toHaveCount(0);
	await expect(drawings(player)).toContainText(/Note "Door" at (29\d|30\d), (19\d|20\d)/);

	// The DM selects the note with Move and drags it.
	await tool(dm, 'Move');
	await drag(dm, [
		[310, 210],
		[410, 260]
	]);
	const bar = dm.getByRole('toolbar', { name: 'Selected drawing' });
	await expect(bar).toBeVisible();
	await expect(drawings(player)).toContainText(/Note "Door" at (39\d|40\d), (24\d|25\d)/);
	if (shots) await dm.screenshot({ path: `${shots}/selected-drawing-desktop.png` });

	// Delete removes the note. Undo restores it.
	await bar.getByRole('button', { name: 'Delete selected' }).click();
	await expect(drawings(player)).not.toContainText('Door');
	await expect(bar).toHaveCount(0);
	await dm.keyboard.press('Control+z');
	await expect(drawings(player)).toContainText('Door');

	// Clear mine removes only the player's drawings. Clear all removes the rest.
	await mode(player, 'Circle');
	await drag(player, [
		[1000, 400],
		[1050, 400]
	]);
	await expect(drawings(dm)).toContainText('Circle at');
	await player.getByRole('button', { name: 'Clear mine' }).click();
	await expect(player.getByText('Cleared 1 drawing. Press Ctrl+Z to undo.')).toBeVisible();
	await expect(drawings(dm)).not.toContainText('Circle');
	await expect(drawings(dm)).toContainText('Line at');
	await tool(dm, 'Draw');
	await expect(player.getByRole('button', { name: 'Clear all' })).toHaveCount(0);
	await dm.getByRole('button', { name: 'Clear all' }).click();
	await expect(drawings(player).getByRole('listitem')).toHaveCount(0);

	// Phone screenshots of the same states.
	if (shots) {
		await dm.setViewportSize({ width: 390, height: 800 });
		await dm.getByRole('button', { name: 'Fit map' }).click();
		await mode(dm, 'Rectangle');
		await dm.screenshot({ path: `${shots}/draw-tool-phone.png` });
		await drag(
			dm,
			[
				[400, 300],
				[700, 600]
			],
			false
		);
		await dm.screenshot({ path: `${shots}/shape-drag-phone.png` });
		await dm.mouse.up();
		await tool(dm, 'Text');
		const p = await screen(dm, 300, 200);
		await dm.mouse.click(p.x, p.y);
		await dm.getByLabel('Note text').pressSequentially('Door');
		await dm.screenshot({ path: `${shots}/text-box-phone.png` });
		await dm.getByLabel('Note text').press('Enter');
		await tool(dm, 'Move');
		const r = await screen(dm, 400, 450);
		await dm.mouse.click(r.x, r.y);
		await expect(bar).toBeVisible();
		await dm.screenshot({ path: `${shots}/selected-drawing-phone.png` });
	}
	await dmContext.close();
	await playerContext.close();
});
