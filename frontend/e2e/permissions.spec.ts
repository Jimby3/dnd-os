import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { openSide } from './panels';

const project = process.env.DNDOS_COMPOSE_PROJECT!;
const appBase = process.env.DNDOS_BASE_URL ?? 'http://127.0.0.1:3310';
const appURL = new URL(appBase);
const wsBase =
	process.env.DNDOS_WS_URL ?? `${appURL.protocol === 'https:' ? 'wss:' : 'ws:'}//${appURL.hostname}:3311/ws`;
const password = 'Task362-test-password';
const suffix = randomUUID();
const dmEmail = `task362-dm-${suffix}@example.invalid`;
const playerEmail = `task362-a-${suffix}@example.invalid`;
let campaign = '';

// The app trusts the forwarded origin (see chat.spec.ts).
test.use({
	extraHTTPHeaders: { 'x-forwarded-proto': appURL.protocol.slice(0, -1), 'x-forwarded-host': appURL.host }
});

function docker(args: string[], input?: string) {
	return execFileSync('docker', ['compose', '-p', project, ...args], { input, encoding: 'utf8' });
}
function sql(input: string) {
	return docker(
		['exec', '-T', 'db', 'sh', '-c', 'psql -At -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		input
	);
}
function createOwner(email: string, campaignName: string) {
	const output = docker(
		[
			'exec',
			'-T',
			'backend',
			'/backend',
			'create-owner',
			'--email',
			email,
			'--name',
			email,
			'--campaign',
			campaignName
		],
		`${password}\n`
	);
	return output.match(/campaign .+ \(([0-9a-f-]{36})\)/)![1];
}
async function login(page: Page, email: string) {
	await page.goto('/login', { waitUntil: 'networkidle' }); // hydrate before filling (task 399)
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}
const saved = (page: Page) => page.getByRole('status').getByText('Saved');
const row = (page: Page) => page.locator('summary', { hasText: playerEmail });
const choice = (page: Page, tool: string, label: string) =>
	page
		.getByRole('radiogroup', { name: `${tool} for ${playerEmail}` })
		.locator('label', { hasText: new RegExp(label) });

test.beforeAll(() => {
	test.skip(!process.env.DNDOS_COMPOSE_PROJECT, 'set a disposable DNDOS_COMPOSE_PROJECT');
	campaign = createOwner(dmEmail, `Task 362 ${suffix.slice(0, 8)}`);
	createOwner(playerEmail, `Task 362 seed ${suffix.slice(0, 8)}`);
	const account = sql(`SELECT id FROM accounts WHERE email='${playerEmail}';`).trim();
	sql(
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES ('${campaign}','${account}','player');`
	);
});

test('DM changes defaults and exceptions, and the table enforces them', async ({ browser }) => {
	const headers = { 'x-forwarded-proto': appURL.protocol.slice(0, -1), 'x-forwarded-host': appURL.host };
	const dmContext = await browser.newContext({ extraHTTPHeaders: headers });
	const playerContext = await browser.newContext({ extraHTTPHeaders: headers });
	const dm = await dmContext.newPage();
	const player = await playerContext.newPage();
	await login(dm, dmEmail);
	await login(player, playerEmail);

	await dm.goto(`/campaigns/${campaign}/settings`);
	await expect(row(dm)).toContainText('Follows defaults');
	// Defaults save at once and survive a reload. Chat keys were once dropped.
	for (const tool of ['Roll dice', 'Group chat']) {
		await dm.getByRole('switch', { name: tool }).click();
		await expect(saved(dm)).toBeVisible();
	}
	await dm.reload();
	await expect(dm.getByRole('switch', { name: 'Roll dice' })).toHaveAttribute('aria-checked', 'false');
	await expect(dm.getByRole('switch', { name: 'Group chat' })).toHaveAttribute('aria-checked', 'false');
	await dm.getByRole('switch', { name: 'Group chat' }).click();
	await expect(saved(dm)).toBeVisible();

	// A denied tool is blocked.
	await row(dm).click();
	await choice(dm, 'Group chat', 'Deny').click();
	await expect(saved(dm)).toBeVisible();
	await expect(row(dm)).toContainText('Deny: Group chat');
	await player.goto(`/campaigns/${campaign}/table`);
	await expect(player.getByText('Connected')).toBeVisible();
	const denied = await player.evaluate(
		async ({ campaignId, wsBase }) => {
			const url = new URL(wsBase);
			url.searchParams.set('campaign', campaignId);
			return await new Promise<string>((resolve, reject) => {
				const socket = new WebSocket(url);
				socket.onmessage = (event) => {
					const data = JSON.parse(event.data);
					if (data.type === 'snapshot')
						socket.send(JSON.stringify({ type: 'chat.send', payload: { text: 'blocked' } }));
					else if (data.type === 'error') {
						socket.close();
						resolve(data.error);
					}
				};
				socket.onerror = () => reject(new Error('WebSocket failed'));
			});
		},
		{ campaignId: campaign, wsBase }
	);
	expect(denied).toBe('permission denied: chat');

	// Back to Default: the summary resets and the tool works.
	await choice(dm, 'Group chat', 'Default').click();
	await expect(saved(dm)).toBeVisible();
	await expect(row(dm)).toContainText('Follows defaults');
	await player.reload();
	await expect(player.getByText('Connected')).toBeVisible();
	await openSide(player, 'Chat');
	await player.getByLabel('Message').fill('Allowed again');
	await player.getByRole('button', { name: 'Send', exact: true }).click();
	await expect(player.getByText('Allowed again')).toBeVisible();

	await dmContext.close();
	await playerContext.close();
});

test('a player cannot open Settings and sees no Settings tab', async ({ page }) => {
	await login(page, playerEmail);
	await page.goto(`/campaigns/${campaign}`);
	await expect(page.getByRole('link', { name: 'Overview' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Settings' })).toHaveCount(0);
	const response = await page.goto(`/campaigns/${campaign}/settings`);
	expect(response?.status()).toBe(403);
	await expect(page.getByRole('heading', { name: 'You cannot open settings' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Back to overview' })).toBeVisible();
});

test('a second change stays pending until its own save finishes', async ({ page }) => {
	await login(page, dmEmail);
	await page.goto(`/campaigns/${campaign}/settings`);
	const rollBefore = await page.getByRole('switch', { name: 'Roll dice' }).getAttribute('aria-checked');
	const chatBefore = await page.getByRole('switch', { name: 'Group chat' }).getAttribute('aria-checked');
	let releaseFirst!: () => void;
	let sawFirst!: () => void;
	const held = new Promise<void>((resolve) => (releaseFirst = resolve));
	const intercepted = new Promise<void>((resolve) => (sawFirst = resolve));
	let first = true;
	await page.route(/\/settings\?\/save$/, async (route) => {
		if (first) {
			first = false;
			sawFirst();
			await held;
		}
		await route.continue();
	});
	await page.getByRole('switch', { name: 'Roll dice' }).click();
	await intercepted;
	await page.getByRole('switch', { name: 'Group chat' }).click();
	releaseFirst();
	await page.waitForResponse(/\/settings\?\/save$/);
	await page.waitForTimeout(100);
	await expect(page.getByRole('status')).toContainText('Saving…');
	await expect(saved(page)).toBeVisible();
	await page.reload();
	await expect(page.getByRole('switch', { name: 'Roll dice' })).toHaveAttribute(
		'aria-checked',
		rollBefore === 'true' ? 'false' : 'true'
	);
	await expect(page.getByRole('switch', { name: 'Group chat' })).toHaveAttribute(
		'aria-checked',
		chatBefore === 'true' ? 'false' : 'true'
	);
});

test('a failed save keeps the error and Retry saves every pending change', async ({ page }) => {
	await login(page, dmEmail);
	await page.goto(`/campaigns/${campaign}/settings`);
	const rollBefore = await page.getByRole('switch', { name: 'Roll dice' }).getAttribute('aria-checked');
	const chatBefore = await page.getByRole('switch', { name: 'Group chat' }).getAttribute('aria-checked');
	let failFirst!: () => void;
	let sawFirst!: () => void;
	const held = new Promise<void>((resolve) => (failFirst = resolve));
	const intercepted = new Promise<void>((resolve) => (sawFirst = resolve));
	let first = true;
	await page.route(/\/settings\?\/save$/, async (route) => {
		if (!first) return route.continue();
		first = false;
		sawFirst();
		await held;
		await route.fulfill({ status: 500, body: '' });
	});
	await page.getByRole('switch', { name: 'Roll dice' }).click();
	await intercepted;
	await page.getByRole('switch', { name: 'Group chat' }).click();
	failFirst();
	await expect(page.getByRole('status')).toContainText("Couldn't save");
	// The second change's timer must not send the old state and hide the error.
	await page.waitForTimeout(600);
	await expect(page.getByRole('status')).toContainText("Couldn't save");
	await page.getByRole('button', { name: 'Retry' }).click();
	await expect(saved(page)).toBeVisible();
	await page.reload();
	await expect(page.getByRole('switch', { name: 'Roll dice' })).toHaveAttribute(
		'aria-checked',
		rollBefore === 'true' ? 'false' : 'true'
	);
	await expect(page.getByRole('switch', { name: 'Group chat' })).toHaveAttribute(
		'aria-checked',
		chatBefore === 'true' ? 'false' : 'true'
	);
});

test('Settings has no serious accessibility violations with a row expanded', async ({ page }, testInfo) => {
	await login(page, dmEmail);
	await page.goto(`/campaigns/${campaign}/settings`);
	await row(page).click();
	await expect(choice(page, 'Roll dice', 'Allow')).toBeVisible();
	await page.setViewportSize({ width: 1400, height: 860 });
	await page.screenshot({ path: testInfo.outputPath('settings-1400.png'), fullPage: true });
	await page.setViewportSize({ width: 390, height: 800 });
	await page.screenshot({ path: testInfo.outputPath('settings-390.png'), fullPage: true });
	const result = await new AxeBuilder({ page }).analyze();
	expect(result.violations.filter((item) => item.impact === 'critical' || item.impact === 'serious')).toEqual(
		[]
	);
});
