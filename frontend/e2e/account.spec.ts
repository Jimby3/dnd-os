import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const id = randomUUID();
const password = `Task369-${id}!`;
const ownerEmail = `task369-owner-${id}@example.invalid`;
const playerEmail = `task369-player-${id}@example.invalid`;
const otherEmail = `task369-other-${id}@example.invalid`;
const thirdEmail = `task369-third-${id}@example.invalid`;
const emptyEmail = `task369-empty-${id}@example.invalid`;
const campaignName = `Task 369 Campaign ${id.slice(0, 8)}`;
const thirdCampaignName = `Third Campaign ${id.slice(0, 8)}`;
const project = process.env.DNDOS_COMPOSE_PROJECT ?? 'dnd-os';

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

function createOwner(email: string, name: string, campaign: string) {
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
			name,
			'--campaign',
			campaign
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	const campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1];
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	return campaignId!;
}

function cleanupAccounts(emails: string[]) {
	const addresses = emails.map((email) => `'${email}'`).join(',');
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
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN (${addresses}));\nDELETE FROM accounts WHERE email IN (${addresses});\n`
		}
	);
}

test.afterAll(() => cleanupAccounts([ownerEmail, playerEmail, otherEmail, thirdEmail, emptyEmail]));

test('dark theme toggle persists the selected theme', async ({ page }) => {
	await page.emulateMedia({ colorScheme: 'light' });
	await navigate(page, '/login');
	await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
	await page.getByRole('button', { name: 'Switch to dark mode' }).click();
	await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
	await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(23, 25, 22)');
	await expect(page.locator('html')).toHaveCSS('background-color', 'rgb(23, 25, 22)');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.screenshot({ path: 'test-results/task-369-login-dark-desktop.png', fullPage: true });
	await page.setViewportSize({ width: 390, height: 844 });
	await expect(page.locator('body')).toHaveJSProperty('scrollWidth', 390);
	await page.screenshot({ path: 'test-results/task-369-login-dark-phone.png', fullPage: true });
	await page.reload();
	await expect(page.getByRole('button', { name: 'Switch to light mode' })).toBeVisible();
	await page.getByRole('button', { name: 'Switch to light mode' }).click();
	await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
	await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(242, 238, 229)');
});

async function login(page: Page, email: string) {
	await navigate(page, '/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}

async function visit(page: Page, url: string) {
	await navigate(page, url);
	await page.waitForLoadState('networkidle');
}

async function scan(page: Page) {
	const result = await new AxeBuilder({ page }).analyze();
	expect(result.violations.filter((item) => item.impact === 'critical' || item.impact === 'serious')).toEqual(
		[]
	);
}

async function capture(page: Page, name: string) {
	await page.screenshot({ path: `test-results/task-369-${name}-desktop.png`, fullPage: true });
	await page.setViewportSize({ width: 390, height: 844 });
	await expect(page.locator('body')).toHaveJSProperty('scrollWidth', 390);
	await page.screenshot({ path: `test-results/task-369-${name}-phone.png`, fullPage: true });
	await page.setViewportSize({ width: 1280, height: 900 });
}

test('account and campaign flows remain accessible at desktop and phone sizes', async ({ browser }) => {
	const campaignId = createOwner(ownerEmail, 'Task 369 DM', campaignName);
	const ownerContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	await ownerContext.grantPermissions(['clipboard-read', 'clipboard-write']);
	const owner = await ownerContext.newPage();
	await navigate(owner, '/login');
	await scan(owner);
	await capture(owner, 'login');
	await login(owner, ownerEmail);
	await expect(owner.getByRole('heading', { name: 'My campaigns' })).toBeVisible();
	await scan(owner);
	await capture(owner, 'home');
	await navigate(owner, `/campaigns/${campaignId}`);
	await expect(owner.getByRole('heading', { name: campaignName })).toBeVisible();
	await scan(owner);
	await capture(owner, 'campaign');

	await owner.getByLabel('Invite role').selectOption('player');
	await owner.getByRole('button', { name: 'Create invite' }).click();
	const invite = await owner.getByLabel('Invite link').inputValue();
	await owner.getByRole('button', { name: 'Copy link' }).click();
	const copied = owner.getByRole('button', { name: 'Copied' });
	const copyUnavailable = owner.getByText('Copy is unavailable. Select the link and copy it.');
	await expect(copied.or(copyUnavailable)).toBeVisible();
	if (await copied.isVisible())
		expect(await owner.evaluate(() => navigator.clipboard.readText())).toBe(invite);
	else await expect(owner.getByLabel('Invite link')).toHaveValue(invite);

	const playerContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const player = await playerContext.newPage();
	await visit(player, invite);
	await expect(player.getByRole('heading', { name: campaignName })).toBeVisible();
	await scan(player);
	await capture(player, 'invite-create');
	await player.getByRole('link', { name: 'Log in and join' }).click();
	await expect(player).toHaveURL(/mode=login/);
	await scan(player);
	await capture(player, 'invite-login');
	await player.getByRole('link', { name: 'Create an account' }).click();
	await expect(player).toHaveURL(/mode=create/);
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email').fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 369 Player');
	await player.getByLabel('Password', { exact: true }).fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player.waitForURL('**/');
	await expect(player.getByRole('link', { name: campaignName })).toBeVisible();

	const otherCampaign = createOwner(otherEmail, 'Task 369 Other DM', `Other Campaign ${id.slice(0, 8)}`);
	const otherContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const otherOwner = await otherContext.newPage();
	await login(otherOwner, otherEmail);
	await navigate(otherOwner, `/campaigns/${otherCampaign}`);
	await otherOwner.getByRole('button', { name: 'Create invite' }).click();
	const loginInvite = await otherOwner.getByLabel('Invite link').inputValue();
	await player.locator('summary').click();
	await player.getByRole('button', { name: 'Log out' }).click();
	await player.waitForURL('**/login');
	await visit(player, loginInvite);
	await player.getByRole('link', { name: 'Log in and join' }).click();
	await expect(player).toHaveURL(/mode=login/);
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email').fill(playerEmail);
	await player.getByLabel('Password', { exact: true }).fill(password);
	await player.getByRole('button', { name: 'Log in and join' }).click();
	await player.waitForURL('**/');

	const thirdCampaign = createOwner(thirdEmail, 'Task 369 Third DM', thirdCampaignName);
	const thirdContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const thirdOwner = await thirdContext.newPage();
	await login(thirdOwner, thirdEmail);
	await navigate(thirdOwner, `/campaigns/${thirdCampaign}`);
	await thirdOwner.getByRole('button', { name: 'Create invite' }).click();
	const loggedInInvite = await thirdOwner.getByLabel('Invite link').inputValue();
	await visit(player, `/campaigns/${thirdCampaign}`);
	await expect(player.getByRole('heading', { name: 'You are not a member of this campaign' })).toBeVisible();
	await scan(player);
	await visit(player, loggedInInvite);
	await expect(player.getByRole('heading', { name: `Join ${thirdCampaignName}` })).toBeVisible();
	await player.getByLabel('Password', { exact: true }).fill(password);
	await player.getByRole('button', { name: 'Join campaign' }).click();
	await player.waitForURL('**/');

	await visit(player, loginInvite);
	await expect(player.getByRole('heading', { name: 'Invite unavailable' })).toBeVisible();
	await scan(player);

	const emptyCampaign = createOwner(emptyEmail, 'Task 369 Empty', `Empty Campaign ${id.slice(0, 8)}`);
	await expect(emptyCampaign).toBeTruthy();
	const emptyContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const emptyPage = await emptyContext.newPage();
	await login(emptyPage, emptyEmail);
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
			input: `DELETE FROM campaign_memberships WHERE account_id=(SELECT id FROM accounts WHERE email='${emptyEmail}');\n`
		}
	);
	await emptyPage.reload();
	await expect(emptyPage.getByRole('heading', { name: 'No campaigns yet' })).toBeVisible();
	await scan(emptyPage);
	await capture(emptyPage, 'home-empty');

	await owner.close();
	await otherOwner.close();
	await thirdOwner.close();
	await player.close();
	await emptyPage.close();
	await ownerContext.close();
	await otherContext.close();
	await thirdContext.close();
	await playerContext.close();
	await emptyContext.close();
});
