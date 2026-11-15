import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { test, expect, type Browser, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

// Task 471: the phone bottom bar opens one sheet at a time.
const email = `task471-${randomUUID()}@example.invalid`;
const playerEmail = `task471-player-${randomUUID()}@example.invalid`;
const password = 'Task471-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
const viewports = [
	{ width: 360, height: 780 },
	{ width: 390, height: 800 },
	{ width: 430, height: 932 }
];
let campaignId = '';

test.describe.configure({ mode: 'serial' });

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

// One page per role at a phone size, with touch input.
async function phonePage(browser: Browser, address: string, viewport: { width: number; height: number }) {
	const context = await browser.newContext({
		extraHTTPHeaders: forwardedHeaders,
		viewport,
		hasTouch: true,
		isMobile: true
	});
	const page = await context.newPage();
	await login(page, address);
	await page.goto(`/campaigns/${campaignId}/table`);
	await expect(page.getByText('Connected')).toBeVisible();
	await expect(page.getByText('Map rendered')).toBeAttached({ timeout: 20000 });
	return page;
}

const bar = (page: Page) => page.getByRole('toolbar', { name: 'Table controls' });
const barButton = (page: Page, name: string) =>
	bar(page).getByRole('button', { name: new RegExp(`^${name}`) });

// Each visible element of the locator lies inside the viewport.
// Content of a sheet scrolls, so it is checked across only.
async function inViewport(page: Page, selector: string, across = false) {
	const { width, height } = page.viewportSize()!;
	const boxes = await page.locator(selector).evaluateAll((els) =>
		els
			.map((el) => el.getBoundingClientRect())
			.filter((r) => r.width && r.height)
			.map((r) => ({ left: r.left, top: r.top, right: r.right, bottom: r.bottom }))
	);
	expect(boxes.length).toBeGreaterThan(0);
	for (const b of boxes) {
		expect(b.left).toBeGreaterThanOrEqual(0);
		expect(b.right).toBeLessThanOrEqual(width + 0.5);
		if (across) continue;
		expect(b.top).toBeGreaterThanOrEqual(0);
		expect(b.bottom).toBeLessThanOrEqual(height + 0.5);
	}
	return boxes;
}

test('DM sets up a map, a revealed board, and a token the player owns', async ({ browser }) => {
	test.setTimeout(180000);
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
			'Task 471 DM',
			'--campaign',
			'Task 471 phone'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = result.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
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
	const playerContext = await browser.newContext({ extraHTTPHeaders: forwardedHeaders });
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 471 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	await playerContext.close();

	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await expect(dm.getByLabel('Grid size')).toHaveValue('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	// Players see tokens only in revealed cells. Reveal the middle of the map.
	// The fog options bar covers the top left, so the drag starts lower.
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
	for (const name of ['Hero', 'Goblin']) {
		await dm.getByLabel('Name (optional)').fill(name);
		await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
		await expect(dm.getByLabel('Visible tokens')).toContainText(`${name} at`);
	}
	await dm.getByRole('list', { name: 'Tokens on the map' }).getByRole('button', { name: 'Hero' }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 471 player' });
	await expect(dm.getByLabel('Owner')).not.toHaveValue('');
	await dmContext.close();
});

for (const viewport of viewports) {
	test(`bar and sheets fit at ${viewport.width}x${viewport.height}`, async ({ browser }) => {
		test.setTimeout(180000);
		for (const [address, sheets] of [
			[playerEmail, ['Tools', 'Dice', 'Chat']],
			[email, ['Tools', 'Dice', 'Chat', 'DM']]
		] as const) {
			const page = await phonePage(browser, address, viewport);
			// The map fills the screen. No zoom buttons, one Fit button.
			const canvas = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
			expect(canvas.height).toBeGreaterThanOrEqual(viewport.height * 0.7);
			await expect(page.getByRole('button', { name: 'Zoom in' })).toBeHidden();
			await expect(page.getByRole('button', { name: 'Fit map' })).toBeVisible();
			// The bar Dice button is the only one. The floating dice button is gone.
			await expect(page.getByRole('button', { name: 'Dice', exact: true })).toHaveCount(1);

			// Bar buttons stay on screen and never overlap.
			const buttons = await inViewport(page, '[role="toolbar"][aria-label="Table controls"] button');
			expect(buttons).toHaveLength(sheets.length + (address === email ? 1 : 0));
			for (let i = 1; i < buttons.length; i++)
				expect(buttons[i].left).toBeGreaterThanOrEqual(buttons[i - 1].right);

			// Each button opens its sheet. The next button replaces it.
			let previous = '';
			for (const name of sheets) {
				const button = barButton(page, name);
				await button.click();
				await expect(button).toHaveAttribute('aria-expanded', 'true');
				const panel = page.locator(`#${await button.getAttribute('aria-controls')}`);
				await expect(panel).toBeVisible();
				const id = await panel.getAttribute('id');
				await inViewport(page, `#${id}`);
				await inViewport(page, `#${id} :is(button, input, textarea, select, h2)`, true);
				if (previous) {
					await expect(barButton(page, previous)).toHaveAttribute('aria-expanded', 'false');
					await expect(page.locator('.panel:visible')).toHaveCount(1);
				}
				previous = name;
			}
			// A second tap closes the open sheet.
			await barButton(page, previous).click();
			await expect(page.locator('.panel:visible')).toHaveCount(0);

			await barButton(page, 'Chat').click();
			const axe = await new AxeBuilder({ page })
				.include('[role="toolbar"][aria-label="Table controls"]')
				.include('#panel-chat')
				.analyze();
			expect(axe.violations).toEqual([]);
			// A tap on the map closes the sheet.
			const sheetTop = (await page.locator('#panel-chat').boundingBox())!.y;
			await page.touchscreen.tap(viewport.width / 2, sheetTop - 24);
			await expect(page.locator('#panel-chat')).toBeHidden();
			await expect(barButton(page, 'Chat')).toHaveAttribute('aria-expanded', 'false');
			await page.context().close();
		}
	});
}

test('player moves, rolls, chats, and follows the turn from the bar', async ({ browser }) => {
	test.setTimeout(180000);
	const viewport = { width: 390, height: 800 };
	const dm = await phonePage(browser, email, viewport);
	const player = await phonePage(browser, playerEmail, viewport);
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');
	const cdp = await player.context().newCDPSession(player);
	const touch = (type: string, points: { x: number; y: number }[]) =>
		cdp.send('Input.dispatchTouchEvent', { type, touchPoints: points });

	// One finger in Move drags the token one cell.
	const hero = await at(player, 'Hero');
	const from = await screen(player, hero),
		to = await screen(player, { x: hero.x + 70, y: hero.y });
	// The first step passes the 8px long-press slop, so a slow run never opens the menu.
	await touch('touchStart', [from]);
	for (const x of [from.x + 10, (from.x + to.x) / 2 + 5, to.x]) await touch('touchMove', [{ x, y: from.y }]);
	await touch('touchEnd', []);
	await expect(dm.getByLabel('Visible tokens')).toContainText(`Hero at ${hero.x + 70}, ${hero.y}`);

	// Two fingers pinch to zoom. Clear the selection first, so its bar is out of the way.
	await player.keyboard.press('Escape');
	await expect(player.getByRole('toolbar', { name: 'Selected tokens' })).toHaveCount(0);
	const canvas = player.locator('canvas:not(.dice-canvas)');
	const before = await canvas.screenshot();
	const c = { x: viewport.width / 2, y: viewport.height * 0.5 };
	await touch('touchStart', [
		{ x: c.x - 30, y: c.y },
		{ x: c.x + 30, y: c.y }
	]);
	for (let i = 1; i <= 5; i++)
		await touch('touchMove', [
			{ x: c.x - 30 - i * 15, y: c.y },
			{ x: c.x + 30 + i * 15, y: c.y }
		]);
	await touch('touchEnd', []);
	// The map zooms, not the page.
	expect(await player.evaluate(() => visualViewport!.scale)).toBe(1);
	expect(Buffer.compare(before, await canvas.screenshot())).not.toBe(0);
	await player.getByRole('button', { name: 'Fit map' }).click();

	// Dice: tap Dice, tap d20, tap Roll. Rolling closes the sheet.
	await barButton(player, 'Dice').click();
	await player.getByRole('button', { name: 'Add d20' }).click();
	await player.getByRole('button', { name: 'Roll', exact: true }).click();
	await expect(player.locator('#panel-dice')).toHaveCount(0);
	await expect(player.getByText(/Task 471 player.*rolled 1d20/).first()).toBeAttached({ timeout: 20000 });

	// Chat from the bar.
	await barButton(player, 'Chat').click();
	await player.getByRole('textbox', { name: /message/i }).fill('On my way');
	await player.getByRole('button', { name: 'Send', exact: true }).click();
	await expect(player.locator('#panel-chat')).toContainText('On my way');
	await expect(barButton(dm, 'Chat')).toHaveAccessibleName(/^Chat, \d+ unread/);

	// Combat: the DM starts it from the bar. The player opens the turn order there.
	await barButton(dm, 'Start combat').click();
	await expect(player.getByRole('group', { name: 'Combat turn' })).toBeVisible();
	await barButton(player, 'Turn').click();
	await expect(player.locator('#panel-initiative')).toBeVisible();
	await expect(player.locator('#panel-chat')).toBeHidden();
	await inViewport(player, '#panel-initiative');
	await inViewport(player, '#panel-initiative :is(button, input, h2)', true);
	const axe = await new AxeBuilder({ page: player })
		.include('[role="toolbar"][aria-label="Table controls"]')
		.include('#panel-initiative')
		.analyze();
	expect(axe.violations).toEqual([]);
	await barButton(dm, 'Initiative').click();
	await dm.locator('#panel-initiative').getByRole('button', { name: 'End combat' }).click();
	await dm.locator('#panel-initiative').getByRole('button', { name: 'Confirm' }).click();
	await expect(player.getByRole('group', { name: 'Combat turn' })).toHaveCount(0);
	await expect(barButton(player, 'Turn')).toHaveCount(0);
});
