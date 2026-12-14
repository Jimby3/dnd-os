import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { expect, test, type Page } from './test';
import { login } from './auth';
import { mapURL, openPanel, uploadProp } from './panels';

const suffix = randomUUID();
const dmEmail = `task314-dm-${suffix}@example.invalid`;
const playerEmail = `task314-player-${suffix}@example.invalid`;
const password = `Task314-${randomUUID()}!`;
const shots = process.env.DNDOS_SHOTS;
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

// Screen point of a map point while a 1400x900 map is fitted to the canvas.
async function mapPoint(page: Page, x: number, y: number, offset = { x: 0, y: 0 }) {
	const box = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const scale = Math.min(box.width / 1400, box.height / 900) * 0.96;
	return {
		x: box.x + (box.width - 1400 * scale) / 2 + x * scale + offset.x,
		y: box.y + (box.height - 900 * scale) / 2 + y * scale + offset.y
	};
}

test('DM finds a prop, drags it to a cell, the player sees it, and Delete removes it', async ({
	browser
}) => {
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
			'Task 314 DM',
			'--campaign',
			'Task 314 props'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);

	const dm = await (await browser.newContext({ viewport: { width: 1400, height: 860 } })).newPage();
	await login(dm, dmEmail, password);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();

	const player = await browser.newPage();
	await player.goto(invite);
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 314 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');

	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();

	// The player's token sees 60 ft (12 squares) around the cell at 735,455.
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Scout');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	const scout = await mapPoint(dm, 735, 455);
	await dm.mouse.click(scout.x, scout.y);
	await dm.getByRole('button', { name: 'Edit Scout' }).click();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 314 Player' });
	// Vision is set from the item menu. The panel has no vision input.
	await dm.mouse.click(scout.x, scout.y, { button: 'right' });
	await dm.getByRole('menuitem', { name: 'Vision' }).click();
	await dm.getByRole('menuitemradio', { name: 'Darkvision 60 ft' }).click();
	await expect(player.getByLabel('Visible tokens').getByText(/Scout at/)).toBeVisible();
	await dm.keyboard.press('Escape');

	// Upload goes into the open tab, and search finds it by part of its name.
	await uploadProp(dm, 'Barrel');
	await uploadProp(dm, 'Crate');
	await dm.getByPlaceholder('Search props').fill('bar');
	await expect(dm.getByRole('button', { name: 'Place Crate' })).toBeHidden();
	if (shots) await dm.screenshot({ path: `${shots}/props-1400.png` });

	// One drag places it on the cell under the pointer.
	const tile = (await dm.getByRole('button', { name: 'Place Barrel' }).boundingBox())!;
	const to = await mapPoint(dm, 810, 460);
	await dm.mouse.move(tile.x + tile.width / 2, tile.y + tile.height / 2);
	await dm.mouse.down();
	await dm.mouse.move(to.x, to.y, { steps: 10 });
	await dm.mouse.up();
	await expect(dm.getByLabel('Placed assets').getByText('prop asset at 805, 455')).toBeAttached();
	await expect(player.getByLabel('Placed assets').getByText('prop asset at 805, 455')).toBeAttached();

	// Select it on the canvas, then Delete removes it for everyone.
	await dm.mouse.click(to.x, to.y);
	await dm.keyboard.press('Delete');
	await expect(dm.getByLabel('Placed assets').locator('li')).toHaveCount(0);
	await expect(player.getByLabel('Placed assets').locator('li')).toHaveCount(0);
	await expect(dm.getByLabel('Visible tokens').getByText(/Scout at/)).toBeAttached();

	// Task 313: a builtin effect drops at 8 squares over the token, and a player click goes to the token.
	await openPanel(dm, 'Props');
	await expect(dm.getByPlaceholder('Search props')).toHaveValue('bar');
	await dm.getByRole('tab', { name: 'Props', exact: true }).click();
	await expect(dm.getByPlaceholder('Search props')).toHaveValue('bar');
	await dm.getByRole('tab', { name: 'Effects' }).click();
	await expect(dm.getByPlaceholder('Search effects')).toHaveValue('');
	await expect(dm.getByRole('button', { name: 'Place Fire' })).toBeVisible();
	await dm.getByPlaceholder('Search effects').fill('fire');
	await dm.getByRole('tab', { name: 'Props', exact: true }).click();
	await expect(dm.getByPlaceholder('Search props')).toHaveValue('');
	await expect(dm.getByRole('button', { name: 'Place Barrel' })).toBeVisible();
	await expect(dm.getByRole('button', { name: 'Place Crate' })).toBeVisible();
	await dm.getByPlaceholder('Search props').fill('bar');
	await dm.getByRole('tab', { name: 'Props', exact: true }).focus();
	await dm.keyboard.press('ArrowRight');
	await expect(dm.getByRole('tab', { name: 'Effects' })).toBeFocused();
	await expect(dm.getByPlaceholder('Search effects')).toHaveValue('');
	await dm.getByPlaceholder('Search effects').fill('fire');
	await dm.getByRole('tab', { name: 'Effects' }).focus();
	await dm.keyboard.press('ArrowLeft');
	await expect(dm.getByRole('tab', { name: 'Props', exact: true })).toBeFocused();
	await expect(dm.getByPlaceholder('Search props')).toHaveValue('');
	await dm.getByPlaceholder('Search props').fill('bar');
	await dm.getByRole('tab', { name: 'Effects' }).click();
	await expect(dm.getByPlaceholder('Search effects')).toHaveValue('');
	await expect(dm.getByRole('button', { name: 'Place Fire' })).toBeVisible();
	if (shots) await dm.screenshot({ path: `${shots}/search-effects-1400.png` });
	const fire = (await dm.getByRole('button', { name: 'Place Fire' }).boundingBox())!;
	await dm.mouse.move(fire.x + fire.width / 2, fire.y + fire.height / 2);
	await dm.mouse.down();
	await dm.mouse.move(to.x, to.y, { steps: 10 });
	await dm.mouse.up();
	await expect(dm.getByLabel('Placed assets').getByText('effect asset at 840, 490, 8×8')).toBeAttached();
	await expect(player.getByLabel('Placed assets').getByText('effect asset at 840, 490, 8×8')).toBeAttached();
	const under = await mapPoint(player, 735, 455);
	await player.mouse.click(under.x, under.y);
	await expect(player.getByRole('toolbar', { name: 'Selected tokens' })).toBeVisible();
	const offset = { x: 0, y: 0 };
	if (shots) {
		await dm.keyboard.press('Escape');
		await dm.screenshot({ path: `${shots}/effect-1400.png` });
		// Pan the eight-square handle one grid square above-left of the final corner.
		const body = await mapPoint(dm, 1000, 300, offset);
		await dm.mouse.click(body.x, body.y);
		const canvas = (await dm.locator('canvas:not(.dice-canvas)').boundingBox())!,
			controls = (await dm.getByRole('navigation', { name: 'Map view' }).boundingBox())!,
			corner = await mapPoint(dm, 1120, 770, offset),
			next = await mapPoint(dm, 1190, 840, offset),
			final = { x: canvas.x + canvas.width - 24, y: controls.y - 24 },
			delta = { x: final.x - next.x, y: final.y - next.y },
			center = { x: canvas.x + canvas.width / 2, y: canvas.y + canvas.height / 2 };
		await dm.mouse.move(center.x, center.y);
		await dm.mouse.down({ button: 'middle' });
		await dm.mouse.move(center.x + delta.x, center.y + delta.y, { steps: 5 });
		await dm.mouse.up({ button: 'middle' });
		offset.x += delta.x;
		offset.y += delta.y;
		corner.x += delta.x;
		corner.y += delta.y;
		await dm.mouse.move(corner.x, corner.y);
		await dm.mouse.down();
		await dm.evaluate(
			() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
		);
		await dm.screenshot({ path: `${shots}/resize-press-1400.png` });
		await dm.mouse.move(final.x, final.y, { steps: 5 });
		await dm.screenshot({ path: `${shots}/resize-grown-1400.png` });
		await dm.mouse.up();
		await expect(dm.getByLabel('Placed assets').getByText('effect asset at 875, 525, 9×9')).toBeAttached();
		await dm.evaluate(
			() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
		);
		await dm.screenshot({ path: `${shots}/resize-release-1400.png` });
		const grown = await mapPoint(dm, 1190, 840, offset);
		await dm.mouse.move(grown.x, grown.y);
		await dm.mouse.down();
		await dm.evaluate(
			() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
		);
		await dm.mouse.up();
		await expect(dm.getByLabel('Placed assets').getByText('effect asset at 875, 525, 9×9')).toBeAttached();
		await player.screenshot({ path: `${shots}/effect-player.png` });
	}

	if (shots) {
		await dm.setViewportSize({ width: 390, height: 800 });
		await dm.getByRole('button', { name: 'Fit map' }).click();
		offset.x = 0;
		offset.y = 0;
		await dm.screenshot({ path: `${shots}/effect-390.png` });
		await dm.keyboard.press('Escape');
		const body = await mapPoint(dm, 1000, 300, offset);
		await dm.mouse.click(body.x, body.y);
		const canvas = (await dm.locator('canvas:not(.dice-canvas)').boundingBox())!,
			controls = (await dm.getByRole('navigation', { name: 'Map view' }).boundingBox())!,
			corner = await mapPoint(dm, 1190, 840, offset),
			final = { x: canvas.x + canvas.width - 24, y: controls.y - 24 },
			delta = { x: final.x - corner.x, y: final.y - corner.y },
			center = { x: canvas.x + canvas.width / 2, y: canvas.y + canvas.height / 2 };
		await dm.mouse.move(center.x, center.y);
		await dm.mouse.down({ button: 'middle' });
		await dm.mouse.move(center.x + delta.x, center.y + delta.y, { steps: 5 });
		await dm.mouse.up({ button: 'middle' });
		offset.x += delta.x;
		offset.y += delta.y;
		const handle = await mapPoint(dm, 1190, 840, offset);
		await dm.mouse.move(handle.x, handle.y);
		await dm.mouse.down();
		await dm.evaluate(
			() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
		);
		await dm.screenshot({ path: `${shots}/resize-press-390.png` });
		await dm.mouse.up();
		await expect(dm.getByLabel('Placed assets').getByText('effect asset at 875, 525, 9×9')).toBeAttached();
		await dm.getByRole('button', { name: 'DM panels' }).click();
		await dm.getByRole('group', { name: 'DM panels' }).getByRole('button', { name: 'Props' }).click();
		await dm.screenshot({ path: `${shots}/props-390.png` });
		await dm.getByRole('tab', { name: 'Props', exact: true }).click();
		await dm.getByPlaceholder('Search props').fill('bar');
		await dm.getByRole('tab', { name: 'Effects' }).click();
		await expect(dm.getByPlaceholder('Search effects')).toHaveValue('');
		await expect(dm.getByRole('button', { name: 'Place Fire' })).toBeVisible();
		await dm.screenshot({ path: `${shots}/search-effects-390.png` });
	}
});
