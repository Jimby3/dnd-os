import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

// Task 469: start combat from the selection, server-rolled initiative, the turn strip.
const email = `task469-${randomUUID()}@example.invalid`;
const playerEmail = `task469-player-${randomUUID()}@example.invalid`;
const password = 'Task469-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
// The backend origin. The isolated stack serves it on its own port.
const api = process.env.DNDOS_API_URL ?? testOrigin.origin;
// Set TASK469_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK469_SHOTS;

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
			input: `DELETE FROM character_sheets WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');\n`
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

async function at(page: Page, name: string) {
	const text = await page
		.getByLabel('Visible tokens')
		.getByText(new RegExp(`^\\s*${name} at`))
		.textContent();
	const [, x, y] = text!.match(/at (-?\d+), (-?\d+)/)!;
	return { x: Number(x), y: Number(y) };
}

// Screen point of a map point while the 1400x900 map is fitted to the canvas.
async function screen(page: Page, p: { x: number; y: number }) {
	const box = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const scale = Math.min(box.width / 1400, box.height / 900) * 0.96;
	return {
		x: box.x + (box.width - 1400 * scale) / 2 + p.x * scale,
		y: box.y + (box.height - 900 * scale) / 2 + p.y * scale
	};
}

async function shoot(page: Page, name: string) {
	if (shots) await page.screenshot({ path: `${shots}/${name}.png` });
}

const init = async (page: Page, name: string) =>
	Number(await page.getByLabel(`Initiative for ${name}`).inputValue());

test('DM starts combat from the selection, rolls, and runs turns', async ({ browser }) => {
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
			'Task 469 DM',
			'--campaign',
			'Task 469 combat'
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
	await player.getByLabel('Display name').fill('Task 469 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	// The player's sheet in this campaign gives Hero a +15 initiative bonus.
	const abilities = {
		strength: 10,
		dexterity: 10,
		constitution: 10,
		intelligence: 10,
		wisdom: 10,
		charisma: 10
	};
	const token = (await playerContext.cookies()).find((cookie) => cookie.name === 'session')!.value;
	const sheet = await player.request.post(`${api}/api/characters`, {
		headers: { Authorization: `Bearer ${token}` },
		data: {
			rules_version: 2024,
			campaign_id: campaignId,
			data: { version: 1, name: 'Hero', level: 1, abilities, initiative_bonus: 15 }
		}
	});
	expect(sheet.ok()).toBe(true);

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
	await dm.getByRole('button', { name: 'Fit map' }).click();
	await dm.getByRole('button', { name: 'Fog', exact: true }).click();
	await dm.getByRole('button', { name: 'Reveal', exact: true }).click();
	const tl = await screen(dm, { x: 300, y: 150 }),
		br = await screen(dm, { x: 1395, y: 895 });
	await dm.mouse.move(tl.x, tl.y);
	await dm.mouse.down();
	await dm.mouse.move(br.x, br.y, { steps: 3 });
	await dm.mouse.up();
	await dm.getByRole('button', { name: 'Move', exact: true }).click();
	await openPanel(dm, 'Tokens');
	for (const name of ['Ash', 'Birch', 'Hero', 'Orc']) {
		await dm.getByLabel('Name (optional)').fill(name);
		await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
		await expect(player.getByLabel('Visible tokens')).toContainText(`${name} at`);
	}
	await dm.getByRole('button', { name: 'Hero', exact: true }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 469 player' });
	for (let i = 0; i < 3; i++) await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();

	// No combat: the DM sees only Start combat. The player sees no initiative chrome.
	const start = dm.getByRole('button', { name: 'Start combat' });
	await expect(start).toBeVisible();
	await expect(dm.locator('#open-initiative')).toHaveCount(0);
	await expect(player.getByRole('button', { name: /^Initiative|Start combat/ })).toHaveCount(0);
	await player.keyboard.press('i');
	await expect(player.locator('#panel-initiative')).toBeHidden();
	await shoot(dm, 'no-combat-dm-desktop');
	await shoot(player, 'no-combat-player-desktop');

	// Select Ash, Birch, and Hero. The bar starts combat with them.
	await dm.keyboard.press('Control+a');
	const orc = await screen(dm, await at(dm, 'Orc'));
	await dm.keyboard.down('Shift');
	await dm.mouse.click(orc.x, orc.y);
	await dm.keyboard.up('Shift');
	const bar = dm.getByRole('toolbar', { name: 'Selected tokens' });
	await expect(bar).toContainText('3 selected');
	await shoot(dm, 'setup-dm-desktop');
	await bar.getByRole('button', { name: 'Start combat' }).click();

	const strip = dm.getByRole('group', { name: 'Combat turn' });
	await expect(strip).toContainText('Round 1');
	await expect(strip.getByRole('list', { name: 'Turn order' }).getByRole('listitem')).toHaveCount(3);
	await expect(start).toHaveCount(0);
	await dm.keyboard.press('Escape');
	await shoot(dm, 'strip-dm-desktop');
	await strip.getByRole('button', { name: /^Initiative/ }).click();
	const panel = dm.locator('#panel-initiative');
	await expect(panel.getByRole('listitem')).toHaveCount(3);
	for (const name of ['Ash', 'Birch']) {
		const value = await init(dm, name);
		expect(value).toBeGreaterThanOrEqual(1);
		expect(value).toBeLessThanOrEqual(20);
	}
	const hero = await init(dm, 'Hero');
	expect(hero).toBeGreaterThanOrEqual(16);
	expect(hero).toBeLessThanOrEqual(35);
	await shoot(dm, 'rolled-dm-desktop');

	// The player sees the strip with no Prev or Next, and gets their turn.
	const playerStrip = player.getByRole('group', { name: 'Combat turn' });
	await expect(playerStrip).toContainText('Round 1');
	await expect(playerStrip.getByRole('button', { name: 'Next turn' })).toHaveCount(0);
	const endTurn = playerStrip.getByRole('button', { name: 'End turn' });
	for (let i = 0; i < 3 && !(await endTurn.isVisible()); i++) {
		await panel.getByRole('button', { name: 'Next turn' }).click();
		await player.waitForTimeout(300);
	}
	await expect(playerStrip).toContainText('Your turn');
	// The map marks the active token. Task 498.
	await expect(player.getByLabel('Visible tokens')).toContainText(/Hero at \d+, \d+, current turn/);
	await expect(dm.getByLabel('Visible tokens').getByText(/current turn/)).toHaveCount(1);
	await shoot(player, 'turn-player-desktop');
	await player.setViewportSize({ width: 390, height: 800 });
	await shoot(player, 'turn-player-phone');
	await player.setViewportSize({ width: 1400, height: 860 });
	await endTurn.click();
	await expect(playerStrip).not.toContainText('Your turn');
	await expect(player.getByLabel('Visible tokens').getByText(/Hero at \d+, \d+, current turn/)).toHaveCount(
		0
	);

	// Next turns wrap into round 2.
	for (let i = 0; i < 4 && !(await panel.getByText(/Round 2/).isVisible()); i++) {
		await panel.getByRole('button', { name: 'Next turn' }).click();
		await dm.waitForTimeout(300);
	}
	await expect(panel.getByText(/Round 2/)).toBeVisible();

	// A timed condition on an entry.
	const ashRow = panel.locator('li').filter({ has: dm.getByLabel('Initiative for Ash') });
	await ashRow.getByRole('button', { name: 'Ash', exact: true }).click();
	await ashRow.getByLabel('Condition rounds for Ash').fill('2');
	await ashRow.getByRole('button', { name: 'Poisoned' }).click();
	await expect(ashRow.getByText('Poisoned · 2')).toBeVisible();
	await ashRow.getByRole('button', { name: 'Ash', exact: true }).click();
	await expect(ashRow.getByText('Poisoned · 2')).toBeVisible();
	await shoot(dm, 'conditions-dm-desktop');

	// In combat, the bar adds a token that is not in the order.
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const orcNow = await screen(dm, await at(dm, 'Orc'));
	await dm.mouse.click(orcNow.x, orcNow.y);
	await bar.getByRole('button', { name: 'Add to combat' }).click();
	await expect(strip.getByRole('list', { name: 'Turn order' }).getByRole('listitem')).toHaveCount(4);
	await dm.keyboard.press('Escape');
	await shoot(dm, 'strip-four-dm-desktop');
	await dm.setViewportSize({ width: 390, height: 800 });
	await shoot(dm, 'strip-dm-phone');
	await player.setViewportSize({ width: 390, height: 800 });
	await shoot(player, 'strip-player-phone');
	await player.setViewportSize({ width: 1400, height: 860 });
	await dm.setViewportSize({ width: 1400, height: 860 });
	await shoot(player, 'strip-player-desktop');

	// End combat. The chrome goes away again.
	await strip.getByRole('button', { name: /^Initiative/ }).click();
	await panel.getByRole('button', { name: 'End combat' }).click();
	await panel.getByRole('button', { name: 'Confirm' }).click();
	await expect(strip).toHaveCount(0);
	await expect(playerStrip).toHaveCount(0);
	await dm.keyboard.press('Escape');
	await expect(start).toBeVisible();
	await dm.setViewportSize({ width: 390, height: 800 });
	await shoot(dm, 'no-combat-dm-phone');
	await player.setViewportSize({ width: 390, height: 800 });
	await shoot(player, 'no-combat-player-phone');
	await playerContext.close();
	await dmContext.close();
});
