import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from './test';
import { login } from './auth';
import { openPanel, mapURL } from './panels';

const email = `task311-${randomUUID()}@example.invalid`;
const playerEmail = `task311-player-${randomUUID()}@example.invalid`;
const password = 'Task311-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
// Set TASK311_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK311_SHOTS;

// Runs SQL in the test stack's database and returns its output.
function sql(query: string, args: string[] = []) {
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
			`psql -v ON_ERROR_STOP=1 ${args.join(' ')} -U "$POSTGRES_USER" -d "$POSTGRES_DB"`
		],
		{ input: query, encoding: 'utf8' }
	);
}

test.afterAll(() => {
	sql(
		`DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');\n`
	);
});

// The saved token, read from the room state in the database.
function stored(
	campaign: string,
	name: string
): { lightRadius: number; visionRadius: number; auras: { radius: number; color: string }[] } {
	const out = sql(
		`SELECT t.value::text FROM room_state r, jsonb_each(r.state->'tokens') t WHERE r.campaign_id='${campaign}' AND t.value->>'name'='${name}';\n`,
		['-At']
	).trim();
	return out ? JSON.parse(out) : { lightRadius: -1, visionRadius: -1, auras: [] };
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

test('DM sets vision, light, and an aura from the item menu and a canvas handle', async ({ browser }) => {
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
			'Task 311 DM',
			'--campaign',
			'Task 311 light'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	const campaignId = result.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext({
		viewport: { width: 1400, height: 860 }
	});
	const dm = await dmContext.newPage();
	await login(dm, email, password);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext({
		viewport: { width: 1400, height: 860 }
	});
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 311 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	await player.goto(`/campaigns/${campaignId}/table`);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();
	await dm.getByRole('button', { name: 'Move', exact: true }).click();
	await openPanel(dm, 'Tokens');
	for (const name of ['Hero', 'Rock']) {
		await dm.getByLabel('Name (optional)').fill(name);
		await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
		await expect(dm.getByLabel('Visible tokens')).toContainText(`${name} at`);
	}
	await dm.getByRole('button', { name: 'Hero', exact: true }).click();
	await dm.getByRole('button', { name: 'Edit Hero' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 311 player' });
	// The panel's light, vision, and aura number inputs are gone.
	await expect(dm.getByLabel('Light radius (squares)')).toHaveCount(0);
	await expect(dm.getByLabel('Vision radius (squares)')).toHaveCount(0);
	await expect(dm.getByRole('button', { name: 'Add aura' })).toHaveCount(0);
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');
	await dm.getByRole('button', { name: 'Fit map' }).click();

	// Move Hero 8 squares left of Rock. The owner sees only Hero without light or vision.
	const rock = await at(dm, 'Rock'),
		hero0 = await at(dm, 'Hero'),
		h0 = await screen(dm, hero0);
	await dm.mouse.move(h0.x, h0.y);
	await dm.mouse.down();
	await dm.mouse.move(h0.x - 560 * h0.scale, h0.y, { steps: 8 });
	await dm.mouse.up();
	await expect.poll(async () => (await at(dm, 'Rock')).x).toBe(rock.x);
	// Right-clicks read Hero's listed position. Wait until the list shows the move.
	await expect.poll(async () => (await at(dm, 'Hero')).x).toBeLessThan(hero0.x);
	await dm.keyboard.press('Escape');
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Rock at');
	await expect.poll(() => stored(campaignId, 'Hero')).toMatchObject({ lightRadius: 0, visionRadius: 0 });
	await player.getByRole('button', { name: 'Fit map' }).click();
	await rightClick(player, 'Hero');
	await player.getByRole('menuitem', { name: 'Light', exact: true }).click();
	await player.getByRole('menuitemradio', { name: /^Torch/ }).click();
	await expect.poll(() => stored(campaignId, 'Hero').lightRadius).toBe(4);
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');
	await rightClick(player, 'Hero');
	await player.getByRole('menuitem', { name: 'Light', exact: true }).click();
	await player.getByRole('menuitemradio', { name: 'Off', exact: true }).click();
	await expect.poll(() => stored(campaignId, 'Hero').lightRadius).toBe(0);
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Rock at');

	await player.reload();
	await expect(player.getByText('Connected')).toBeVisible();
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero at');
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Rock at');
	await player.getByRole('button', { name: 'Fit map' }).click();
	await rightClick(player, 'Hero');
	await expect.poll(() => stored(campaignId, 'Hero')).toMatchObject({ lightRadius: 0, visionRadius: 0 });
	await expect(player.getByRole('menu', { name: 'Hero' })).toBeVisible();
	if (shots) {
		await player.screenshot({ path: `${shots}/owned-token-desktop.png` });
		await player.keyboard.press('Escape');
		await player.setViewportSize({ width: 390, height: 800 });
		await player.getByRole('button', { name: 'Fit map' }).click();
		await rightClick(player, 'Hero');
		await expect(player.getByRole('menu', { name: 'Hero' })).toBeVisible();
		await player.screenshot({ path: `${shots}/owned-token-phone.png` });
	}
	await player.keyboard.press('Escape');
	await player.setViewportSize({ width: 1400, height: 860 });
	await player.getByRole('button', { name: 'Fit map' }).click();

	// Vision 60 ft from the context menu. The player's view grows to cover Rock.
	await rightClick(dm, 'Hero');
	const menu = dm.getByRole('menu', { name: 'Hero' });
	await menu.getByRole('menuitem', { name: 'Light' }).click();
	const light = dm.getByRole('menu', { name: 'Light' });
	await expect(light.getByRole('menuitemradio', { name: 'Off' })).toHaveAttribute('aria-checked', 'true');
	if (shots) await dm.screenshot({ path: `${shots}/menu-light-desktop.png` });
	await light.getByRole('menuitem', { name: 'Light' }).click();
	await menu.getByRole('menuitem', { name: 'Vision' }).click();
	const vision = dm.getByRole('menu', { name: 'Vision' });
	await expect(vision.getByRole('menuitemradio', { name: 'Normal' })).toHaveAttribute('aria-checked', 'true');
	await vision.getByRole('menuitemradio', { name: 'Darkvision 60 ft' }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText('Rock at');
	await rightClick(dm, 'Hero');
	await dm.getByRole('menuitem', { name: 'Vision' }).click();
	await expect(dm.getByRole('menuitemradio', { name: 'Darkvision 60 ft' })).toHaveAttribute(
		'aria-checked',
		'true'
	);
	await dm.keyboard.press('Escape');
	await dm.keyboard.press('Escape');

	// Custom light: drag the handle from 4 squares to 5 squares (25 ft).
	await rightClick(dm, 'Hero');
	await dm.getByRole('menuitem', { name: 'Light' }).click();
	await dm.getByRole('menuitemradio', { name: 'Custom…' }).click();
	await expect(dm.getByRole('menu')).toHaveCount(0);
	const hero = await screen(dm, await at(dm, 'Hero'));
	const grab = { x: hero.x + 4 * 70 * hero.scale, y: hero.y };
	await dm.mouse.move(grab.x, grab.y);
	await dm.mouse.down();
	await dm.mouse.move(hero.x + 5 * 70 * hero.scale + 10, hero.y, { steps: 6 });
	if (shots) await dm.screenshot({ path: `${shots}/handle-drag-desktop.png` });
	await dm.mouse.up();
	await expect.poll(() => stored(campaignId, 'Hero').lightRadius, { timeout: 20000 }).toBe(5);
	await dm.keyboard.press('Escape');

	// The player lights nothing new but adds a 10 ft aura to their own token. No Vision item shows.
	const spot = { x: hero.x + 175 * hero.scale, y: hero.y };
	const clip = { x: spot.x - 12, y: spot.y - 12, width: 24, height: 24 };
	const before = await dm.screenshot({ clip });
	await rightClick(player, 'Hero');
	const pmenu = player.getByRole('menu', { name: 'Hero' });
	await expect(pmenu.getByRole('menuitem', { name: 'Vision' })).toHaveCount(0);
	await pmenu.getByRole('menuitem', { name: 'Aura' }).click();
	if (shots) await player.screenshot({ path: `${shots}/menu-aura-player-desktop.png` });
	await player.getByRole('menuitem', { name: 'Add 10 ft aura' }).click();
	await expect
		.poll(() => stored(campaignId, 'Hero').auras, { timeout: 20000 })
		.toEqual([{ radius: 2, color: '#ffcc66' }]);
	// The DM sees the ring: 2 squares from the token edge is 175 px from its centre.
	await expect.poll(async () => !(await dm.screenshot({ clip })).equals(before)).toBe(true);

	if (shots) {
		for (const page of [dm, player]) await page.setViewportSize({ width: 390, height: 800 });
		await dm.getByRole('button', { name: 'Fit map' }).click();
		await rightClick(dm, 'Hero');
		await dm.getByRole('menuitem', { name: 'Light' }).click();
		await dm.screenshot({ path: `${shots}/menu-light-phone.png` });
		await dm.getByRole('menuitemradio', { name: 'Custom…' }).click();
		await dm.screenshot({ path: `${shots}/handle-phone.png` });
	}
});
