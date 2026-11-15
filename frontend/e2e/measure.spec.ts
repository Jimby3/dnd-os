import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const dmEmail = `task316-${randomUUID()}@example.invalid`;
const playerEmail = `task316-player-${randomUUID()}@example.invalid`;
const password = `Task316-${randomUUID()}!`;
let campaignId = '';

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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
}

// Map point to page point for the 1400x900 test map after Fit.
async function mapPoint(page: Page) {
	const box = await page.locator('canvas:not(.dice-canvas)').boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	return (x: number, y: number) => [originX + x * scale, originY + y * scale] as const;
}

async function measure(page: Page, mode: 'Line' | 'Range', owner: Page, kind: 'line' | 'range') {
	await page.getByRole('button', { name: 'Measure', exact: true }).click();
	await page
		.getByRole('group', { name: 'Measure options' })
		.getByRole('button', { name: mode, exact: true })
		.click();
	const at = await mapPoint(page);
	await page.mouse.move(...at(800, 650));
	await page.mouse.down();
	await page.mouse.move(...at(940, 650), { steps: 8 });
	await expect(owner.getByLabel('Active measurements')).toContainText(`measures ${kind}: 20 ft · 2 sq`);
	await page.mouse.up();
	// Keep is off: the measurement ends with the drag.
	await expect(page.getByLabel('Active measurements')).toBeEmpty();
	await expect(owner.getByLabel('Active measurements')).toBeEmpty();
	await page.getByRole('button', { name: 'Move', exact: true }).click();
}

// Keep on: click A, click a waypoint B, double-click C. The line stays until its owner clears it.
async function keptLine(page: Page, other: Page, owner: string) {
	await page.getByRole('button', { name: 'Measure', exact: true }).click();
	const options = page.getByRole('group', { name: 'Measure options' });
	await options.getByRole('button', { name: 'Line', exact: true }).click();
	await options.getByRole('button', { name: 'Keep', exact: true }).click();
	await expect(options.getByRole('button', { name: 'Keep', exact: true })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	const at = await mapPoint(page);
	await page.mouse.click(...at(800, 650));
	await page.mouse.move(...at(940, 650), { steps: 4 });
	await page.mouse.click(...at(940, 650));
	await page.mouse.move(...at(940, 790), { steps: 4 });
	await page.mouse.dblclick(...at(940, 790));
	await expect(other.getByLabel('Active measurements')).toContainText(`${owner} measures line: 40 ft · 4 sq`);
	// The pointer moves on. The kept line does not change.
	await page.mouse.move(...at(500, 300), { steps: 4 });
	await page.getByRole('button', { name: 'Move', exact: true }).click();
	await expect(other.getByLabel('Active measurements')).toContainText(`${owner} measures line: 40 ft · 4 sq`);
	await page.getByRole('button', { name: 'Measure', exact: true }).click();
	await options.getByRole('button', { name: 'Clear', exact: true }).click();
	await expect(other.getByLabel('Active measurements')).toBeEmpty();
	// A kept drag clears with Escape too.
	await page.mouse.move(...at(800, 650));
	await page.mouse.down();
	await page.mouse.move(...at(940, 650), { steps: 8 });
	await page.mouse.up();
	await expect(other.getByLabel('Active measurements')).toContainText(`${owner} measures line: 20 ft · 2 sq`);
	await page.keyboard.press('Escape');
	await expect(other.getByLabel('Active measurements')).toBeEmpty();
	await options.getByRole('button', { name: 'Keep', exact: true }).click();
	await page.getByRole('button', { name: 'Move', exact: true }).click();
}

test('DM and player share line and range measurements with map scale and permission checks', async ({
	browser
}) => {
	test.setTimeout(120000);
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
			dmEmail,
			'--name',
			'Task 316 DM',
			'--campaign',
			'Task 316 measure smoke'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext();
	const dm = await dmContext.newPage();
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const playerContext = await browser.newContext();
	const player = await playerContext.newPage();
	await player.goto(invite);
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 316 Player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');
	await dm.goto(`/campaigns/${campaignId}/table`);
	await player.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/frost-cavern.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByLabel('Feet per grid square').fill('10');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await measure(dm, 'Line', player, 'line');
	await measure(player, 'Range', dm, 'range');
	await keptLine(dm, player, 'Task 316 DM');
	const session = (await dmContext.cookies()).find((cookie) => cookie.name === 'session')?.value;
	expect(session).toBeTruthy();
	const backend = execFileSync('docker', ['compose', '-p', project, 'port', 'backend', '8080'], {
		encoding: 'utf8'
	}).trim();
	const api = process.env.DNDOS_API_URL ?? `http://${backend}`;
	const permission = await fetch(`${api}/api/campaigns/${campaignId}/permissions`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${session}` },
		body: JSON.stringify({ defaults: { 'map.measure': false }, overrides: {} })
	});
	expect(permission.status).toBe(200);
	await expect(player.getByRole('button', { name: 'Measure', exact: true })).toHaveAttribute(
		'aria-disabled',
		'true'
	);
	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/ashen-keep.svg');
	await expect(dm.getByLabel('Feet per grid square')).toHaveValue('10');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await dmContext.close();
	await playerContext.close();
});
