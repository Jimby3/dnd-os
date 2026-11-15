import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const id = randomUUID();
const password = `Task470-${id}!`;
const emptyEmail = `task470-empty-${id}@example.invalid`;
const fullEmail = `task470-full-${id}@example.invalid`;
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const shots = process.env.SHOT_DIR;

function psql(sql: string) {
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
		{ input: sql }
	);
}

function createOwner(email: string, campaign: string) {
	execFileSync(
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
			'Task 470',
			'--campaign',
			campaign
		],
		{ input: `${password}\n` }
	);
}

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
	await page.waitForLoadState('networkidle');
}

async function shot(page: Page, name: string) {
	if (!shots) return;
	await page.screenshot({ path: `${shots}/${name}-desktop.png`, fullPage: true });
	await page.setViewportSize({ width: 390, height: 800 });
	await page.screenshot({ path: `${shots}/${name}-phone.png`, fullPage: true });
	await page.setViewportSize({ width: 1400, height: 860 });
}

async function scan(page: Page) {
	const result = await new AxeBuilder({ page }).analyze();
	expect(result.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([]);
}

test.use({ viewport: { width: 1400, height: 860 } });
test.afterAll(() => {
	const list = `'${emptyEmail}','${fullEmail}'`;
	psql(
		`DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN (${list}));\nDELETE FROM accounts WHERE email IN (${list});\n`
	);
});

test('an account with no campaigns creates one and lands on it as DM', async ({ page }) => {
	createOwner(emptyEmail, 'Seed');
	psql(
		`DELETE FROM campaigns WHERE owner_account_id=(SELECT id FROM accounts WHERE email='${emptyEmail}');\n`
	);
	await login(page, emptyEmail);
	await expect(page.getByRole('heading', { name: 'No campaigns yet' })).toBeVisible();
	await expect(page.getByLabel('Invite link')).toBeVisible();
	await scan(page);
	await shot(page, 'empty');

	await page.getByLabel('Invite link').fill('not a link');
	await page.getByRole('button', { name: 'Join campaign' }).click();
	await expect(page.getByText('That does not look like an invite link.')).toBeVisible();

	await page.getByLabel('Campaign name').fill('   ');
	await page.getByRole('button', { name: 'Create campaign' }).click();
	await expect(page.getByText('Campaign name must be 1 to 80 characters.')).toBeVisible();
	await expect(page.getByLabel('Campaign name')).toBeFocused();
	await shot(page, 'validation');

	await page.getByLabel('Campaign name').fill('Test keep');
	await page.getByRole('button', { name: 'Create campaign' }).click();
	await page.waitForURL(/\/campaigns\/[0-9a-f-]{36}$/);
	await expect(page.getByRole('heading', { name: 'Test keep' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Create invite' })).toBeVisible();

	await page.goto('/');
	await expect(page.getByRole('link', { name: 'Test keep' })).toBeVisible();
	await expect(page.getByText('DM', { exact: true })).toBeVisible();
	await shot(page, 'list');
});

test('the 11th campaign is refused with a clear message', async ({ page }) => {
	createOwner(fullEmail, 'Full 1');
	psql(
		`INSERT INTO campaigns(name,owner_account_id) SELECT 'Full '||g, id FROM accounts, generate_series(2,10) g WHERE email='${fullEmail}';\nINSERT INTO campaign_memberships(campaign_id,account_id,role) SELECT c.id,c.owner_account_id,'dm' FROM campaigns c JOIN accounts a ON a.id=c.owner_account_id WHERE a.email='${fullEmail}' AND NOT EXISTS (SELECT 1 FROM campaign_memberships m WHERE m.campaign_id=c.id);\n`
	);
	await login(page, fullEmail);
	await page.getByRole('button', { name: 'New campaign' }).click();
	await expect(page.getByLabel('Campaign name')).toBeFocused();
	await shot(page, 'form');
	await page.getByLabel('Campaign name').fill('One too many');
	await page.getByRole('button', { name: 'Create campaign' }).click();
	await expect(page.getByRole('alert').filter({ hasText: 'You own 10 campaigns' })).toBeVisible();
	await scan(page);
	await shot(page, 'limit');
});
