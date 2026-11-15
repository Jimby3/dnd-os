import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const dmEmail = `task468-${randomUUID()}@example.invalid`;
const password = `Task468-${randomUUID()}!`;
let campaignId = '';
const origin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
test.use({
	viewport: { width: 1400, height: 860 },
	// The app reads its origin from forwarded headers, as behind the tunnel.
	extraHTTPHeaders: { 'x-forwarded-host': origin.host, 'x-forwarded-proto': origin.protocol.slice(0, -1) }
});

test.afterAll(() => {
	if (!campaignId) return;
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
			input: `DELETE FROM campaigns WHERE id='${campaignId}';\nDELETE FROM accounts WHERE email='${dmEmail}';\n`
		}
	);
});

// Screen point of a map point while the frost cavern (1400x900) is fitted to the canvas.
async function mapPoint(page: Page, x: number, y: number) {
	const box = (await page.locator('canvas:not(.dice-canvas)').boundingBox())!;
	const scale = Math.min(box.width / 1400, box.height / 900) * 0.96;
	return {
		x: box.x + (box.width - 1400 * scale) / 2 + x * scale,
		y: box.y + (box.height - 900 * scale) / 2 + y * scale,
		scale
	};
}

async function dragTile(page: Page, name: string, to: { x: number; y: number }) {
	const tile = page.getByRole('list', { name: 'Token presets' }).getByRole('button', { name, exact: true });
	await tile.scrollIntoViewIfNeeded();
	const box = (await tile.boundingBox())!;
	await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
	await page.mouse.down();
	await page.mouse.move(to.x, to.y, { steps: 10 });
	await page.mouse.up();
}

async function positions(page: Page) {
	const rows = await page.locator('[data-token-id]').allTextContents();
	return Object.fromEntries(
		rows.map((row) => {
			const [, name, x, y] = row.trim().match(/^(.*) at (-?\d+), (-?\d+)$/)!;
			return [name, `${x},${y}`];
		})
	);
}

test('DM drags tokens onto cells, presses add without stacking, gets numbered names, and pans with the middle mouse', async ({
	page
}) => {
	test.setTimeout(120000);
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
			'Task 468 DM',
			'--campaign',
			'Task 468 tokens'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(dmEmail);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
	await page.goto(`/campaigns/${campaignId}/table`);
	await expect(page.getByText('Connected')).toBeVisible();
	await openPanel(page, 'Map');
	await (await mapURL(page)).fill('/maps/frost-cavern.svg');
	await page.getByLabel('Grid size').fill('70');
	await page.getByRole('button', { name: 'Apply map' }).click();
	await expect(page.getByText('Map rendered')).toBeAttached();
	await openPanel(page, 'Tokens');

	// A drag lands on the cell under the pointer.
	await dragTile(page, 'Goblin', await mapPoint(page, 470, 330));
	await expect.poll(() => positions(page)).toEqual({ Goblin: '455,315' });

	// A press adds near the view center (700,450 snaps to 735,455), never on another token.
	const tiles = page.getByRole('list', { name: 'Token presets' });
	await tiles.getByRole('button', { name: 'Goblin', exact: true }).click();
	await tiles.getByRole('button', { name: 'Goblin', exact: true }).press('Enter');
	await dragTile(page, 'Fighter', await mapPoint(page, 740, 460));
	await expect
		.poll(() => positions(page))
		.toEqual({
			Goblin: '455,315',
			'Goblin 2': '735,455',
			'Goblin 3': '665,455',
			Fighter: '735,455'
		});
	await page.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Orc' }).click();
	const all = Object.entries(await positions(page)).filter(([name]) => name !== 'Fighter');
	expect(new Set(all.map(([, at]) => at)).size).toBe(all.length);

	// The optional name field names the next token, and duplicates get a number.
	await page.getByLabel('Name (optional)').fill('Bandit');
	await tiles.getByRole('button', { name: 'Wizard', exact: true }).click();
	await page.getByLabel('Name (optional)').fill('Bandit');
	await tiles.getByRole('button', { name: 'Wizard', exact: true }).click();
	await expect
		.poll(async () => Object.keys(await positions(page)).filter((n) => n.startsWith('Bandit')))
		.toEqual(['Bandit', 'Bandit 2']);
	await expect(page.getByLabel('Name (optional)')).toHaveValue('');

	// A drop outside the map adds nothing.
	const before = Object.keys(await positions(page)).length;
	const outside = await mapPoint(page, 1440, 450);
	await dragTile(page, 'Skeleton', outside);
	await page.waitForTimeout(500);
	expect(Object.keys(await positions(page)).length).toBe(before);

	// Middle-mouse drag pans in the Move tool, even when it starts on a token.
	const goblin = await mapPoint(page, 455, 315);
	await page.mouse.move(goblin.x, goblin.y);
	await page.mouse.down({ button: 'middle' });
	await page.mouse.move(goblin.x + 140 * goblin.scale, goblin.y, { steps: 6 });
	await page.mouse.up({ button: 'middle' });
	await page.waitForTimeout(300);
	expect((await positions(page)).Goblin).toBe('455,315');
	// The middle-mouse press on the map closed the panel.
	await openPanel(page, 'Tokens');
	// The view moved two cells right, so a drop at the old screen point of (1015,595) lands two cells left.
	await dragTile(page, 'Skeleton', await mapPoint(page, 1015, 595));
	await expect.poll(async () => (await positions(page)).Skeleton).toBe('875,595');

	// Space and drag pans too, also in the Draw tool.
	await page.keyboard.press('d');
	const start = await mapPoint(page, 700, 700);
	await page.mouse.move(start.x, start.y);
	await page.keyboard.down('Space');
	await page.mouse.down();
	await page.mouse.move(start.x, start.y - 140 * start.scale, { steps: 6 });
	await page.mouse.up();
	await page.keyboard.up('Space');
	await page.keyboard.press('v');
	await openPanel(page, 'Tokens');
	await expect(page.getByText(/^Stroke \d/)).toHaveCount(0);
	await dragTile(page, 'Ranger', await mapPoint(page, 1015, 595));
	await expect.poll(async () => (await positions(page)).Ranger).toBe('875,735');
});
