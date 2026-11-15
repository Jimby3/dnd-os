import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { test, expect, type BrowserContext, type Page } from '@playwright/test';
import { openPanel, openSide, mapURL } from './panels';

const email = `task302-${randomUUID()}@example.invalid`;
const playerEmail = `player-${randomUUID()}@example.invalid`;
const password = `Task302-${randomUUID()}!`;
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
let campaignId = '';

async function navigate(page: Page, url: string) {
	for (let attempt = 0; attempt < 3; attempt++) {
		try {
			await page.goto(url, { waitUntil: 'domcontentloaded' });
			return;
		} catch (error) {
			if (!String(error).includes('ERR_NETWORK_CHANGED') || attempt === 2) throw error;
			await page.waitForTimeout(250);
		}
	}
}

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
	await navigate(page, '/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByLabel('Email').fill(address);
	await expect(page.getByLabel('Email')).toHaveValue(address);
	await page.getByRole('button', { name: 'Log in' }).click();
	await expect(page.getByRole('alert')).toHaveCount(0);
	await page.waitForURL('**/', { timeout: 10000 });
}

test('DM and player share map and token changes, including hidden tokens', async ({ browser }) => {
	test.setTimeout(540000);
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
			email,
			'--name',
			'Task 370 DM',
			'--campaign',
			'Task 370 test'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const dm = await dmContext.newPage();
	dm.setDefaultTimeout(10000);
	await login(dm, email);
	await navigate(dm, `/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const inviteField = dm.getByLabel('Invite link');
	await expect(inviteField).toBeVisible();
	const invite = await inviteField.inputValue();
	expect(invite).toBeTruthy();
	const playerContext: BrowserContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const player = await playerContext.newPage();
	player.setDefaultTimeout(10000);
	await navigate(player, invite!);
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 302 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await expect(player).toHaveURL(/\/$/);
	await navigate(player, `/campaigns/${campaignId}/table`);
	await expect(player.getByLabel('Visible tokens')).toBeVisible();
	await expect(player.getByLabel('Dungeon master tools')).toHaveCount(0);
	await navigate(dm, `/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await dm.getByRole('button', { name: 'Scenes', exact: true }).click();
	const scenes = dm.getByRole('region', { name: 'Scenes' });
	await expect(scenes).toBeVisible();
	await expect(player.getByRole('region', { name: 'Scenes' })).toHaveCount(0);
	expect(
		await player.evaluate(async (id) => (await fetch(`/api/campaigns/${id}/scenes`)).status, campaignId)
	).toBe(403);
	await scenes.getByLabel('New scene name').fill('Second room');
	await scenes.getByRole('button', { name: 'New scene' }).click();
	await expect(scenes.getByRole('button', { name: /Second room/ })).toBeDisabled();
	await expect(scenes.getByRole('button', { name: /Current table/ })).toBeEnabled();
	await scenes.getByRole('button', { name: /Current table/ }).click();
	await expect(scenes.getByRole('button', { name: /Second room/ })).toBeEnabled();
	await scenes
		.getByRole('listitem')
		.filter({ hasText: 'Second room' })
		.getByRole('button', { name: 'Delete' })
		.click();
	await scenes.getByRole('button', { name: 'Delete scene' }).click();
	await expect(scenes.getByRole('button', { name: /Second room/ })).toHaveCount(0);
	await dm.getByRole('button', { name: 'Scenes', exact: true }).click();
	await dm.getByRole('button', { name: 'More', exact: true }).click();
	await dm.getByRole('menuitem', { name: 'Send feedback' }).click();
	await expect(dm.getByRole('dialog', { name: 'Send feedback' })).toBeVisible();
	await dm.getByRole('button', { name: 'Close feedback' }).click();
	await openPanel(dm, 'Map');
	// A builtin map sets its own grid.
	await dm.getByRole('button', { name: 'Choose Dwarven Forge Cavern' }).click();
	await expect(dm.getByLabel('Grid size')).toHaveValue('96');
	await dm.getByRole('button', { name: 'Choose Roadside Inn' }).click();
	await expect(dm.getByLabel('Grid size')).toHaveValue('80');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await expect(dm.getByLabel('Map URL')).toHaveValue('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('60');
	await dm.screenshot({ path: test.info().outputPath('map-grid-preview.png') });
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await dm.getByRole('button', { name: 'Zoom in' }).click();
	await dm.getByRole('button', { name: 'Zoom out' }).click();
	await dm.getByRole('button', { name: 'Pan', exact: true }).click();
	await dm.mouse.move(600, 430);
	await dm.mouse.down();
	await dm.mouse.move(650, 460);
	await dm.mouse.up();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	await dm.getByRole('button', { name: 'Move', exact: true }).click();
	await dm.screenshot({ path: test.info().outputPath('table-desktop.png') });
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Hero');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await expect(dm.getByText(/Hero at/)).toBeVisible();
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fog', exact: true }).click();
	await dm.getByRole('button', { name: 'Reveal', exact: true }).click();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const dmCanvas = dm.locator('canvas:not(.dice-canvas)');
	const dmBox = await dmCanvas.boundingBox();
	expect(dmBox).toBeTruthy();
	const scale = Math.min(dmBox!.width / 1400, dmBox!.height / 900) * 0.96;
	const mapOriginX = dmBox!.x + (dmBox!.width - 1400 * scale) / 2,
		mapOriginY = dmBox!.y + (dmBox!.height - 900 * scale) / 2;
	await dm.mouse.move(mapOriginX + 400 * scale, mapOriginY + 200 * scale);
	await dm.mouse.down();
	await dm.mouse.move(mapOriginX + 1000 * scale, mapOriginY + 700 * scale);
	await dm.mouse.up();
	await openPanel(dm, 'Shapes');
	await expect(dm.getByRole('button', { name: 'Reveal rect 1', exact: true })).toBeVisible();
	await expect(player.getByText(/Hero at/)).toBeVisible();
	await dm.getByRole('button', { name: 'Move', exact: true }).click();
	await dm.mouse.click(mapOriginX + 735 * scale, mapOriginY + 455 * scale);
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await expect(dm.getByRole('button', { name: 'Change image' })).toBeVisible();
	await dm.getByLabel('New token name').fill('Rogue');
	await dm.getByRole('button', { name: 'Rename', exact: true }).click();
	await expect(player.getByText(/Rogue at/)).toBeVisible();
	await dm.getByRole('button', { name: 'Change image' }).click();
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Temporary');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await dm.getByRole('button', { name: 'Temporary', exact: true }).click();
	await dm.getByRole('button', { name: 'Delete token' }).click();
	await expect(player.getByText(/Temporary at/)).toHaveCount(0);
	await dm.getByRole('button', { name: 'Fog', exact: true }).click();
	await dm.getByRole('button', { name: 'Reveal', exact: true }).click();
	await dm.mouse.move(mapOriginX + 500 * scale, mapOriginY + 250 * scale);
	await dm.mouse.down();
	await dm.mouse.move(mapOriginX + 900 * scale, mapOriginY + 650 * scale);
	await dm.mouse.up();
	await openPanel(dm, 'Shapes');
	await expect(dm.getByRole('button', { name: 'Reveal rect 1', exact: true })).toBeVisible();
	await dm.getByRole('button', { name: 'Hide', exact: true }).click();
	await expect(dm.getByRole('button', { name: 'Hide', exact: true })).toHaveAttribute('aria-pressed', 'true');
	// The fog options bar covers the top of the map, so this drag starts lower.
	await dm.mouse.move(mapOriginX + 650 * scale, mapOriginY + 300 * scale);
	await dm.mouse.down();
	await dm.mouse.move(mapOriginX + 820 * scale, mapOriginY + 420 * scale);
	await dm.mouse.up();
	// A map click closes the panel, so reopen it.
	await openPanel(dm, 'Shapes');
	await expect(dm.getByRole('button', { name: 'Hide rect 3', exact: true })).toBeVisible();
	await dm.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(dm.getByRole('button', { name: 'Hide rect 3', exact: true })).toHaveCount(0);
	await dm.getByRole('button', { name: 'Polygon', exact: true }).click();
	await dm.getByRole('button', { name: 'Reveal', exact: true }).click();
	for (const [x, y] of [
		[430, 260],
		[610, 260],
		[520, 420]
	])
		await dm.mouse.click(mapOriginX + x * scale, mapOriginY + y * scale);
	await dm.keyboard.press('Enter');
	await openPanel(dm, 'Shapes');
	await expect(dm.getByRole('button', { name: 'Reveal polygon 3', exact: true })).toBeVisible();
	await dm.getByRole('button', { name: 'Select fog' }).click();
	await dm.mouse.click(mapOriginX + 520 * scale, mapOriginY + 310 * scale);
	await openPanel(dm, 'Shapes');
	await expect(dm.getByRole('button', { name: 'Reveal polygon 3', exact: true })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await dm.keyboard.press('Delete');
	await expect(dm.getByRole('button', { name: 'Reveal polygon 3', exact: true })).toHaveCount(0);
	await expect(player.getByText(/Rogue at/)).toBeVisible();
	const canvas = player.locator('canvas:not(.dice-canvas)');
	const box = await canvas.boundingBox();
	expect(box).toBeTruthy();
	await expect(player.getByText('Map rendered')).toBeAttached();
	const startX = box!.x + (box!.width - 1400 * scale) / 2 + 735 * scale;
	const startY = box!.y + (box!.height - 900 * scale) / 2 + 455 * scale;
	const endX = startX + 80,
		endY = startY + 40;
	await player.mouse.move(startX, startY);
	await player.mouse.down();
	await player.mouse.move(endX, endY);
	await player.mouse.up();
	await expect(dm.getByText(/Rogue at (?!735, 455)/)).toBeVisible();
	// Dice: the roller's physics decides, every client replays and sees the same result.
	const shots = process.env.DICE_SHOTS;
	const fab = (page: Page) => page.getByRole('button', { name: 'Dice', exact: true });
	const openDice = async (page: Page) => {
		if ((await fab(page).getAttribute('aria-expanded')) !== 'true') await fab(page).click();
	};
	const closeDice = async (page: Page) => {
		if ((await fab(page).getAttribute('aria-expanded')) === 'true') await fab(page).click();
	};
	const openFlyout = async (page: Page, name: string) => {
		await openDice(page);
		const tool = page.getByRole('button', { name, exact: true });
		if ((await tool.getAttribute('aria-pressed')) !== 'true') await tool.click();
	};
	// The newest history row. Opens the dice column and the history flyout when needed.
	const latest = async (page: Page) => {
		await openFlyout(page, 'Roll history');
		return page.locator('#dice-history li').first();
	};
	const result = async (page: Page) => (await latest(page)).locator('.result');
	const addDie = (page: Page, face: number) =>
		page.getByRole('button', { name: `Add d${face}`, exact: false });
	const rollButton = (page: Page) => page.getByRole('button', { name: 'Roll', exact: true });
	const roll = async (page: Page) => {
		await rollButton(page).click();
		await expect(page.locator('#dice-tray')).toHaveCount(0);
	};
	const modifier = (page: Page) => page.getByRole('textbox', { name: 'Modifier', exact: true });
	await openDice(player);
	await addDie(player, 20).click();
	await roll(player);
	// Rolling clears the pool and closes the column.
	await expect(player.locator('#dice-tray')).toHaveCount(0);
	await expect(dm.locator('.dice-canvas')).toHaveCSS('opacity', '1', { timeout: 20000 });
	await expect(await latest(player)).toContainText('1d20', { timeout: 20000 });
	await expect(await latest(dm)).toContainText('1d20', { timeout: 20000 });
	await expect(await result(dm)).toHaveText(await (await result(player)).innerText());
	await closeDice(dm);
	await closeDice(player);
	// The minus button at a die's top left removes one die.
	await openDice(player);
	await addDie(player, 6).click({ clickCount: 3 });
	await player.getByRole('button', { name: 'Remove one d6' }).click();
	await openFlyout(player, 'Modifier and advantage');
	await modifier(player).fill('3');
	await expect(player.locator('.pool')).toHaveText('2d6 + 3');
	await roll(player);
	await expect(await latest(dm)).toContainText('2d6+3', { timeout: 20000 });
	await closeDice(player);
	await openDice(player);
	await addDie(player, 8).click();
	await openFlyout(player, 'Modifier and advantage');
	await modifier(player).fill('-1');
	await roll(player);
	await expect(await latest(player)).toContainText('1d8-1', { timeout: 20000 });
	await expect(await result(dm)).toHaveText(await (await result(player)).innerText());
	// Advantage keeps the higher die on both clients.
	await closeDice(player);
	await openDice(player);
	await addDie(player, 20).click();
	await openFlyout(player, 'Modifier and advantage');
	await player.getByRole('button', { name: 'Advantage', exact: true }).click();
	await roll(player);
	await expect(await latest(dm)).toContainText('2d20kh1', { timeout: 20000 });
	for (const page of [player, dm]) {
		const row = await latest(page);
		await expect(row.locator('.face.kept')).toHaveCount(1);
		await expect(row.locator('.face.dropped')).toHaveCount(1);
		const kept = Number(await row.locator('.face.kept').innerText()),
			other = Number(await row.locator('.face.dropped').innerText());
		expect(kept).toBeGreaterThanOrEqual(other);
	}
	// Roll again repeats the player's own roll. Only the roller sees the button.
	await expect(dm.getByRole('button', { name: /^Roll again/ })).toHaveCount(0);
	await expect(player.getByRole('button', { name: /^Roll again/ }).first()).toBeVisible();
	const diceAxe = await new AxeBuilder({ page: player }).analyze();
	expect(diceAxe.violations).toEqual([]);
	await player
		.getByRole('button', { name: /^Roll again/ })
		.first()
		.click();
	await expect(player.locator('#dice-tray')).toHaveCount(0);
	await expect(await latest(dm)).toContainText('2d20kh1', { timeout: 20000 });
	await closeDice(player);
	// A private DM roll shows its dice to the DM only.
	await closeDice(dm);
	await openDice(dm);
	await dm.getByRole('button', { name: 'Private roll', exact: true }).click();
	await addDie(dm, 20).click();
	await roll(dm);
	await expect(player.getByText('Task 370 DM rolled in secret.')).toBeVisible({ timeout: 20000 });
	await expect(await latest(dm)).toContainText(/Task 370 DM.*\(private\).*1d20/, {
		timeout: 20000
	});
	await expect(player.getByText(/Task 370 DM.*rolled 1d20/)).toHaveCount(0);
	await expect(player.locator('.dice-canvas')).toHaveCSS('opacity', '0', { timeout: 20000 });
	await openDice(dm);
	await dm.getByRole('button', { name: 'Private roll', exact: true }).click();
	await closeDice(dm);
	await openDice(player);
	await expect(player.getByRole('button', { name: 'Private roll' })).toHaveCount(0);
	await closeDice(player);
	// History pages through the whole campaign and keeps private rolls from players.
	// The room caches rolls while someone is connected, so leave first and reload from the database.
	const [dmUrl, playerUrl] = [dm.url(), player.url()];
	await dm.goto('about:blank');
	await player.goto('about:blank');
	await player.waitForTimeout(1500);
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
			input: `INSERT INTO dice_rolls (campaign_id, roller_name, expression, die_faces, modifier, total, created_at, hidden)
			SELECT '${campaignId}', 'Old Roller', '1d20', ARRAY[(i % 20) + 1], 0, (i % 20) + 1, now() - interval '2 days' - i * interval '1 minute', (i % 10 = 0) FROM generate_series(1, 60) AS i;\n`
		}
	);
	await player.goto(playerUrl);
	await expect(player.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await expect(await latest(player)).toContainText('2d20kh1');
	const history = player.getByLabel('Recent campaign rolls');
	await expect(history.locator('li').first()).toBeVisible();
	await expect(history.locator('li').filter({ hasText: 'Old Roller' })).toHaveCount(40);
	await history.getByRole('button', { name: 'Load older' }).click();
	await expect(history.getByRole('button', { name: 'Load older' })).toHaveCount(0);
	await expect(history.locator('li').filter({ hasText: 'Old Roller' })).toHaveCount(54);
	await expect(history.getByText('(private)')).toHaveCount(0);
	await dm.goto(dmUrl);
	await expect(dm.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await openFlyout(dm, 'Roll history');
	await expect(dm.getByLabel('Recent campaign rolls').getByText('(private)').first()).toBeVisible();
	await expect(dm.locator('.dice-canvas')).toHaveCSS('opacity', '0');
	if (shots) {
		await dm.screenshot({ path: `${shots}/dock-desktop-dm.png` });
		await player.screenshot({ path: `${shots}/dock-desktop-player.png` });
	}
	const historyAxe = await new AxeBuilder({ page: player }).analyze();
	expect(historyAxe.violations).toEqual([]);
	for (const page of [dm, player]) await closeDice(page);
	await openPanel(dm, 'Tokens');
	await dm.getByRole('list', { name: 'Tokens on the map' }).getByRole('button', { name: 'Rogue' }).click();
	await openSide(dm, 'Edit Rogue');
	await dm.getByRole('button', { name: 'Hide token' }).click();
	await expect(player.getByText(/Rogue at/)).toHaveCount(0);
	await openPanel(dm, 'Tokens');
	await dm.getByRole('button', { name: /^Rogue\s*hidden$/ }).click();
	await dm.getByRole('button', { name: 'Show token' }).click();
	await expect(player.getByText(/Rogue at/)).toBeVisible();
	await dm.getByRole('button', { name: 'Hide token' }).click();
	await expect(player.getByText(/Rogue at/)).toHaveCount(0);
	await dm.getByRole('button', { name: 'Fog', exact: true }).click();
	await openPanel(dm, 'Shapes');
	await dm.getByRole('button', { name: 'Delete Reveal rect 1' }).click();
	await expect(dm.getByRole('button', { name: 'Reveal rect 1', exact: true })).toHaveCount(1);
	await expect(dm.getByRole('button', { name: 'Hide rect 2', exact: true })).toHaveCount(0);
	await dm.getByRole('button', { name: 'Clear all', exact: true }).click();
	await dm
		.getByRole('alertdialog', { name: 'Confirm clear fog' })
		.getByRole('button', { name: 'Clear fog' })
		.click();
	// Task 320: player note and stroke sync, DM removes the note, map change clears the stroke.
	// Task 359: the note is typed at the click point. The DM erases it on the canvas.
	const dmDrawings = dm.getByLabel('Drawings', { exact: true }),
		playerDrawings = player.getByLabel('Drawings', { exact: true });
	await player.getByRole('button', { name: 'Text', exact: true }).click();
	await player.mouse.click(startX, startY);
	await player.getByLabel('Note text').fill('Trap here');
	await player.getByLabel('Note text').press('Enter');
	await expect(dmDrawings).toContainText('Note "Trap here"');
	await dm.getByRole('button', { name: 'Draw', exact: true }).click();
	await dm.getByRole('button', { name: 'Eraser', exact: true }).click();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const fitBox = (await dm.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const fit = Math.min(fitBox.width / 1400, fitBox.height / 900) * 0.96;
	const noteX = fitBox.x + (fitBox.width - 1400 * fit) / 2 + 740 * fit,
		noteY = fitBox.y + (fitBox.height - 900 * fit) / 2 + 465 * fit;
	await dm.mouse.move(noteX, noteY);
	await dm.mouse.down();
	await dm.mouse.move(noteX + 40 * fit, noteY, { steps: 5 });
	await dm.mouse.up();
	await expect(playerDrawings).not.toContainText('Trap here');
	await player.getByRole('button', { name: 'Draw', exact: true }).click();
	await player.mouse.move(startX - 60, startY - 60);
	await player.mouse.down();
	await player.mouse.move(startX - 20, startY - 30, { steps: 5 });
	await player.mouse.move(startX + 40, startY - 60, { steps: 5 });
	await player.mouse.up();
	await expect(dmDrawings).toContainText('Brush stroke at');
	await player.reload();
	await expect(player.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await expect(playerDrawings).toContainText('Brush stroke at', { timeout: 15000 });
	await player.getByRole('button', { name: 'Move', exact: true }).click();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await expect(dm.getByLabel('Map URL')).toHaveValue('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('60');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	const mapChange = dm.getByRole('alertdialog', { name: 'Confirm map change' });
	await expect(mapChange).toBeVisible();
	await expect(mapChange).toContainText('drawings');
	await mapChange.getByRole('button', { name: 'Cancel' }).click();
	await expect(mapChange).toHaveCount(0, { timeout: 5000 });
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(mapChange).toBeVisible();
	await dm
		.getByRole('alertdialog', { name: 'Confirm map change' })
		.getByRole('button', { name: 'Change map' })
		.click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await expect(dmDrawings.getByRole('listitem')).toHaveCount(0);
	await expect(playerDrawings.getByRole('listitem')).toHaveCount(0);
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await dm.getByRole('button', { name: 'Move', exact: true }).click();
	await openPanel(dm, 'Tokens');
	await expect(dm.getByRole('button', { name: /^Rogue\s*hidden$/ })).toBeVisible();
	const axeOpen = await new AxeBuilder({ page: dm }).analyze();
	expect(axeOpen.violations).toEqual([]);
	// Task 469: no initiative chrome outside combat. The DM opens the list with I.
	await expect(player.getByRole('button', { name: /^Initiative|Start combat/ })).toHaveCount(0);
	await dm.keyboard.press('i');
	await dm.getByRole('button', { name: 'Add combatant' }).click();
	await dm.getByLabel('Combatant name').fill('Goblin');
	await dm.getByLabel('Add initiative').fill('20');
	await dm.getByRole('checkbox', { name: 'Hidden' }).check();
	await dm.getByRole('button', { name: 'Add', exact: true }).click();
	await dm.getByLabel('Link token').selectOption({ label: 'Rogue' });
	await dm.getByLabel('Add initiative').fill('5');
	await dm.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(
		dm.locator('#panel-initiative').getByRole('button', { name: 'Rogue', exact: true })
	).toBeVisible();
	await dm.getByLabel('Initiative for Rogue').fill('5');
	await dm.getByLabel('Initiative for Rogue').press('Enter');
	await dm.getByLabel('Combatant name').fill('Bandit');
	await dm.getByLabel('Add initiative').fill('0');
	await dm.getByRole('button', { name: 'Add', exact: true }).click();
	const canvasBeforeLocate = await dm.locator('canvas:not(.dice-canvas)').screenshot();
	await dm.getByRole('button', { name: 'Locate Rogue' }).click();
	await expect
		.poll(async () =>
			Buffer.compare(canvasBeforeLocate, await dm.locator('canvas:not(.dice-canvas)').screenshot())
		)
		.not.toBe(0);
	const goblinRow = dm.locator('li').filter({ has: dm.getByLabel('Initiative for Goblin') });
	await goblinRow.getByRole('button', { name: 'Goblin' }).click();
	await goblinRow.getByLabel('Condition rounds for Goblin').fill('2');
	await goblinRow.getByRole('button', { name: 'Poisoned' }).click();
	await dm.locator('#panel-initiative').getByRole('button', { name: 'Start combat' }).click();
	await openSide(player, 'Initiative');
	await player.getByRole('button', { name: 'Add combatant' }).click();
	await player.getByLabel('Combatant name').fill('Player');
	await player.getByLabel('Add initiative').fill('10');
	await player.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(player.getByText('You', { exact: true })).toBeVisible();
	await expect(player.locator('p.turn')).toContainText('DM turn');
	await dm.getByRole('button', { name: 'Next turn' }).click();
	await expect(player.locator('p.turn')).toContainText('Your turn');
	await player.getByRole('button', { name: 'End turn' }).click();
	await expect(goblinRow.getByText('Poisoned · 1')).toBeVisible();
	await dm.getByLabel('Initiative for Bandit').fill('5');
	await dm.getByLabel('Initiative for Bandit').press('Enter');
	const banditRow = dm
		.locator('#panel-initiative li')
		.filter({ has: dm.getByLabel('Initiative for Bandit') });
	await banditRow.getByRole('button', { name: 'Bandit', exact: true }).click();
	await banditRow.getByRole('button', { name: 'Move Bandit up' }).click();
	await banditRow.getByLabel('Name for Bandit').fill('Scout');
	await banditRow.getByLabel('Name for Bandit').press('Enter');
	await expect(dm.getByRole('button', { name: 'Scout', exact: true })).toBeVisible();
	const scoutRow = dm.locator('li').filter({ has: dm.getByRole('button', { name: 'Scout', exact: true }) });
	await scoutRow.getByRole('button', { name: 'Remove' }).click();
	await scoutRow.getByRole('button', { name: 'Confirm remove' }).click();
	await dm.getByRole('button', { name: 'End combat' }).click();
	await dm.getByRole('button', { name: 'Confirm' }).first().click();
	await dm.getByRole('button', { name: 'Clear list' }).click();
	await dm.getByRole('button', { name: 'Confirm' }).last().click();
	const settings = await dmContext.newPage();
	await settings.goto(`/campaigns/${campaignId}`);
	await settings.getByRole('group', { name: 'Campaign defaults' }).getByLabel('Use combat tracker').uncheck();
	await settings.getByRole('button', { name: 'Save permissions' }).click();
	await expect(settings.getByText('Permissions saved.')).toBeVisible();
	await settings.close();
	await expect(player.getByRole('button', { name: 'Add', exact: true })).toHaveCount(0);
	await expect(player.getByRole('button', { name: 'End turn' })).toHaveCount(0);
	await player.addInitScript(() => {
		const w = window as any;
		const Native = window.WebSocket;
		w.WebSocket = class extends Native {
			constructor(...args: any[]) {
				super(...args);
				w.tableSocket = this;
			}
		};
	});
	await player.reload();
	await expect(player.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await player.evaluate(
		() =>
			new Promise((resolve) => {
				const socket = (window as any).tableSocket as WebSocket;
				if (socket.readyState === WebSocket.OPEN) resolve(true);
				else socket.addEventListener('open', () => resolve(true), { once: true });
			})
	);
	await player.evaluate(() =>
		(window as any).tableSocket.send(
			JSON.stringify({ type: 'combat.add', payload: { id: crypto.randomUUID(), name: 'Denied', init: 1 } })
		)
	);
	await expect(player.getByRole('alert')).toContainText('permission denied: combat');
	const axe = await new AxeBuilder({ page: dm }).analyze();
	expect(axe.violations).toEqual([]);
	await openPanel(dm, 'Scenes');
	await scenes.getByLabel('New scene name').fill('Blank scene');
	await scenes.getByRole('button', { name: 'New scene' }).click();
	await expect(dm.getByText(/Rogue at/)).toHaveCount(0);
	await scenes.getByRole('button', { name: /Current table/ }).click();
	await expect(dm.getByText('Map loaded')).toBeAttached();
	await expect(player.getByText('Map loaded')).toBeAttached();
	await expect(dm.getByText(/Rogue at/)).toBeVisible();
	await expect(player.getByText(/Rogue at/)).toHaveCount(0);
	for (const page of [dm, player]) await page.setViewportSize({ width: 1400, height: 860 });
	await dm.screenshot({ path: test.info().outputPath('table-dm-desktop.png') });
	await player.screenshot({ path: test.info().outputPath('table-player-desktop.png') });
	for (const page of [dm, player]) {
		await page.setViewportSize({ width: 390, height: 800 });
		await page.reload();
		await expect(page.getByText('Connected')).toBeVisible({ timeout: 15000 });
	}
	await dm.screenshot({ path: test.info().outputPath('table-dm-phone.png') });
	await player.screenshot({ path: test.info().outputPath('table-player-phone.png') });
	await playerContext.close();
	await dmContext.close();
});
