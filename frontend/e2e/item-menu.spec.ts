import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const email = `task394-${randomUUID()}@example.invalid`;
const playerEmail = `task394-player-${randomUUID()}@example.invalid`;
const password = 'Task394-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
// Set TASK394_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK394_SHOTS;
const names = ['Ash', 'Birch', 'Cedar', 'Dun', 'Elm'];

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

// The map point of a token, read from the screen-reader token list.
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
		y: box.y + (box.height - 900 * scale) / 2 + p.y * scale,
		scale
	};
}

async function rightClick(page: Page, name: string) {
	const s = await screen(page, await at(page, name));
	await page.mouse.click(s.x, s.y, { button: 'right' });
}

test('DM and player use the token item menu and multi-select', async ({ browser }) => {
	test.setTimeout(600000);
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
			'Task 394 DM',
			'--campaign',
			'Task 394 menu'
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
	await player.getByLabel('Display name').fill('Task 394 player');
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
	// Players see tokens only in revealed or lit cells. Reveal the whole map.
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
	for (const name of [...names, 'Hero']) {
		await dm.getByLabel('Name (optional)').fill(name);
		await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
		await expect(player.getByLabel('Visible tokens')).toContainText(`${name} at`);
	}
	await dm.getByRole('button', { name: 'Hero', exact: true }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 394 player' });
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const bar = dm.getByRole('toolbar', { name: 'Selected tokens' });
	await expect(bar).toHaveCount(0);

	// Ctrl+A selects all six. A drag over the five trees selects them; Hero is outside.
	await dm.keyboard.press('Control+a');
	await expect(bar).toContainText('6 selected');
	await dm.keyboard.press('Escape');
	// Move Hero away from the trees.
	const start = await at(dm, 'Hero'),
		h0 = await screen(dm, start);
	await dm.mouse.move(h0.x, h0.y);
	await dm.mouse.down();
	await dm.mouse.move(h0.x, h0.y + 280 * h0.scale, { steps: 5 });
	await dm.mouse.up();
	await expect.poll(async () => (await at(player, 'Hero')).y).toBe(start.y + 280);
	await dm.keyboard.press('Escape');
	const pos = await Promise.all(names.map((n) => at(dm, n)));
	const hero = await at(dm, 'Hero');
	const xs = pos.map((p) => p.x),
		ys = pos.map((p) => p.y);
	const inside = (p: { x: number; y: number }) =>
		p.x >= Math.min(...xs) - 30 &&
		p.x <= Math.max(...xs) + 30 &&
		p.y >= Math.min(...ys) - 30 &&
		p.y <= Math.max(...ys) + 30;
	expect(inside(hero)).toBe(false);
	await expect(bar).toHaveCount(0);
	// Start the box in an empty cell next to the group.
	const a = await screen(dm, { x: Math.min(...xs) - 34, y: Math.min(...ys) - 34 });
	const b = await screen(dm, { x: Math.max(...xs) + 30, y: Math.max(...ys) + 30 });
	await dm.mouse.move(a.x, a.y);
	await dm.mouse.down();
	await dm.mouse.move((a.x + b.x) / 2, (a.y + b.y) / 2, { steps: 4 });
	await dm.mouse.move(b.x, b.y, { steps: 4 });
	if (shots) await dm.screenshot({ path: `${shots}/drag-box-desktop.png` });
	await dm.mouse.up();
	await expect(bar).toContainText('5 selected');
	if (shots) await dm.screenshot({ path: `${shots}/multi-select-bar-desktop.png` });

	// A drag of one moves the group. The player sees every token land.
	const from = await screen(dm, pos[0]);
	await dm.mouse.move(from.x, from.y);
	await dm.mouse.down();
	await dm.mouse.move(from.x + 140 * from.scale, from.y, { steps: 10 });
	await dm.mouse.up();
	for (const [i, n] of names.entries())
		await expect(player.getByLabel('Visible tokens')).toContainText(
			`${n} at ${pos[i].x + 140}, ${pos[i].y}`,
			{
				timeout: 15000
			}
		);

	// Conditions on all five at once.
	await rightClick(dm, 'Ash');
	const menu = dm.getByRole('menu', { name: '5 tokens' });
	await expect(menu).toBeVisible();
	if (shots) await dm.screenshot({ path: `${shots}/menu-dm-multi-desktop.png` });
	await menu.getByRole('menuitem', { name: 'Conditions' }).click();
	const conds = dm.getByRole('menu', { name: 'Conditions' });
	await conds.getByRole('menuitemcheckbox', { name: 'Prone' }).click();
	await expect(conds.getByRole('menuitemcheckbox', { name: 'Prone' })).toHaveAttribute(
		'aria-checked',
		'true'
	);
	if (shots) await dm.screenshot({ path: `${shots}/menu-conditions-desktop.png` });
	for (const n of names)
		await expect(player.getByLabel('Visible tokens')).toContainText(new RegExp(`${n} at .*prone`));
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await expect(conds).toHaveCount(0);

	// One token: right-click selects only it.
	await dm.keyboard.press('Escape');
	await rightClick(dm, 'Ash');
	const one = dm.getByRole('menu', { name: 'Ash' });
	await expect(one).toBeVisible();
	if (shots) await dm.screenshot({ path: `${shots}/menu-dm-desktop.png` });
	await one.getByRole('menuitem', { name: 'Size' }).click();
	if (shots) await dm.screenshot({ path: `${shots}/menu-size-desktop.png` });
	await dm.getByRole('menuitemradio', { name: /Large/ }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText(/Ash at .*2×2/);
	await rightClick(dm, 'Ash');
	await dm.getByRole('menuitem', { name: 'Rename…' }).click();
	const rename = dm.getByRole('dialog', { name: 'Rename Ash' });
	await expect(rename.getByLabel('Name')).toBeFocused();
	if (shots) await dm.screenshot({ path: `${shots}/menu-rename-desktop.png` });
	await rename.getByLabel('Name').fill('Boss');
	await rename.getByLabel('Name').press('Enter');
	await expect(player.getByLabel('Visible tokens')).toContainText('Boss at');
	await rightClick(dm, 'Boss');
	await dm.getByRole('menuitem', { name: 'Hit points…' }).click();
	const hp = dm.getByRole('dialog', { name: 'Hit points for Boss' });
	await hp.getByLabel('Max').fill('30');
	await hp.getByLabel('Current').fill('12');
	if (shots) await dm.screenshot({ path: `${shots}/menu-hp-desktop.png` });
	await hp.getByRole('button', { name: 'Save' }).click();
	await rightClick(dm, 'Boss');
	await dm.getByRole('menuitem', { name: 'Edit details…' }).click();
	await expect(dm.getByLabel('Current HP')).toHaveValue('12');
	await expect(dm.getByLabel('Max HP')).toHaveValue('30');
	await dm.keyboard.press('Escape');

	// Lock: the player sees it, and a drag does not move it.
	await rightClick(dm, 'Boss');
	await dm.getByRole('menuitem', { name: 'Lock' }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText(/Boss at .*locked/);
	await expect(bar.getByRole('button', { name: 'Locked' })).toHaveAttribute('aria-pressed', 'true');
	const boss = await at(dm, 'Boss');
	const bs = await screen(dm, boss);
	await dm.mouse.move(bs.x, bs.y);
	await dm.mouse.down();
	await dm.mouse.move(bs.x + 140 * bs.scale, bs.y, { steps: 5 });
	await dm.mouse.up();
	await dm.waitForTimeout(500);
	expect(await at(player, 'Boss')).toEqual(boss);

	// Duplicate, then hide the copy from players.
	await bar.getByRole('button', { name: 'Duplicate selected' }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText('Boss 2 at');
	await rightClick(dm, 'Boss 2');
	await dm.getByRole('menuitem', { name: 'Hide from players' }).click();
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Boss 2 at');

	// Delete key removes the DM's selection. Ctrl+Z brings it back.
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await rightClick(dm, 'Birch');
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Delete');
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Birch at');
	// Undo skips an entry the DM client has not yet seen applied. Wait for it.
	await expect(dm.getByLabel('Visible tokens')).not.toContainText('Birch at');
	await dm.keyboard.press('Control+z');
	await expect(player.getByLabel('Visible tokens')).toContainText(/Birch at .*prone/);

	// Keyboard: Shift+F10 opens the menu on the selection; arrows move; Escape closes.
	await rightClick(dm, 'Cedar');
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Shift+F10');
	const keyMenu = dm.getByRole('menu', { name: 'Cedar' });
	await expect(keyMenu.getByRole('menuitem', { name: 'Rename…' })).toBeFocused();
	await dm.keyboard.press('ArrowDown');
	await expect(keyMenu.getByRole('menuitem', { name: 'Size' })).toBeFocused();
	await dm.keyboard.press('ArrowRight');
	await expect(dm.getByRole('menuitemradio', { name: /Medium/ })).toHaveAttribute('aria-checked', 'true');
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await expect(dm.getByRole('menu')).toHaveCount(0);

	// Player: own token only, and no DM actions.
	await rightClick(player, 'Dun');
	await expect(player.getByRole('menu')).toHaveCount(0);
	await expect(player.getByRole('toolbar', { name: 'Selected tokens' })).toHaveCount(0);
	await rightClick(player, 'Hero');
	const pmenu = player.getByRole('menu', { name: 'Hero' });
	await expect(pmenu).toBeVisible();
	if (shots) await player.screenshot({ path: `${shots}/menu-player-desktop.png` });
	for (const item of ['Hit points…', 'Lock', 'Hide from players', 'Edit details…'])
		await expect(pmenu.getByRole('menuitem', { name: item })).toHaveCount(0);
	await pmenu.getByRole('menuitem', { name: 'Conditions' }).click();
	await player.getByRole('menuitemcheckbox', { name: 'Blinded' }).click();
	await expect(dm.getByLabel('Visible tokens')).toContainText(/Hero at .*blinded/);
	await player.keyboard.press('Escape');
	await player.keyboard.press('Escape');
	await player.keyboard.press('Delete');
	const confirm = player.getByRole('dialog', { name: 'Delete Hero' });
	await expect(confirm).toBeVisible();
	if (shots) await player.screenshot({ path: `${shots}/menu-delete-player-desktop.png` });
	await confirm.getByRole('button', { name: 'Cancel' }).click();
	await player.keyboard.press('Escape');
	await expect(dm.getByLabel('Visible tokens')).toContainText('Hero at');

	if (shots) {
		for (const page of [dm, player]) await page.setViewportSize({ width: 390, height: 800 });
		await dm.getByRole('button', { name: 'Fit map' }).click();
		await dm.keyboard.press('Control+a');
		await expect(bar).toBeVisible();
		await dm.screenshot({ path: `${shots}/multi-select-bar-phone.png` });
		await bar.getByRole('button', { name: 'More actions' }).click();
		await dm.screenshot({ path: `${shots}/menu-dm-phone.png` });
		await dm.getByRole('menuitem', { name: 'Conditions' }).click();
		await dm.screenshot({ path: `${shots}/menu-conditions-phone.png` });
		await dm.keyboard.press('Escape');
		await dm.keyboard.press('Escape');
		await player.getByRole('button', { name: 'Fit map' }).click();
		await rightClick(player, 'Hero');
		await player.screenshot({ path: `${shots}/menu-player-phone.png` });
	}
	await dmContext.close();
	await playerContext.close();
});
