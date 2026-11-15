import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Page } from '@playwright/test';
import { openPanel } from './panels';

const dmEmail = `task401-${randomUUID()}@example.invalid`;
const playerEmail = `task401-player-${randomUUID()}@example.invalid`;
const password = `Task401-${randomUUID()}!`;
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

test('map toasts wait for the server, and a measurement in a partial edge cell works', async ({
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
			'Task 401 DM',
			'--campaign',
			'Task 401 map toasts'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const context = await browser.newContext();
	const dm = await context.newPage();
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await openPanel(dm, 'Map');
	await dm.getByRole('button', { name: 'Choose frost-cavern.svg' }).click();
	// 1400 is not a multiple of 80, so the right edge is a partial cell.
	await dm.getByLabel('Grid size').fill('80');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set')).toBeVisible();

	await dm.getByRole('button', { name: 'Measure', exact: true }).click();
	await dm
		.getByRole('group', { name: 'Measure options' })
		.getByRole('button', { name: 'Line', exact: true })
		.click();
	const box = await dm.locator('canvas:not(.dice-canvas)').boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await dm.mouse.move(originX + 900 * scale, originY + 400 * scale);
	await dm.mouse.down();
	await dm.mouse.move(originX + 1395 * scale, originY + 400 * scale, { steps: 8 });
	await expect(dm.getByLabel('Active measurements')).toContainText('measures line');
	await dm.mouse.up();
	await openPanel(dm, 'Map');
	await dm.getByLabel('Grid size').fill('-5');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('invalid map')).toBeVisible();
	await expect(dm.getByText('Map set')).toHaveCount(0);

	await context.close();
});
