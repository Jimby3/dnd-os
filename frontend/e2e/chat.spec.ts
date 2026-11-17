import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { expect, test, type Page } from '@playwright/test';
import { openSide } from './panels';

const project = process.env.DNDOS_COMPOSE_PROJECT!;
const appBase = process.env.DNDOS_BASE_URL ?? 'http://127.0.0.1:3310';
const appURL = new URL(appBase);
const wsBase =
	process.env.DNDOS_WS_URL ?? `${appURL.protocol === 'https:' ? 'wss:' : 'ws:'}//${appURL.hostname}:3311/ws`;
const password = 'Task317-test-password';
const suffix = randomUUID();
const names = ['dm', 'a', 'b', 'c'] as const;
const emails = Object.fromEntries(
	names.map((name) => [name, `task317-${name}-${suffix}@example.invalid`])
) as Record<(typeof names)[number], string>;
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
	const id = output.match(/campaign .+ \(([0-9a-f-]{36})\)/)?.[1];
	expect(id).toBeTruthy();
	return id!;
}
function accountID(email: string) {
	return sql(`SELECT id FROM accounts WHERE email='${email}';`).trim();
}
async function login(page: Page, email: string) {
	await page.goto('/login', { waitUntil: 'networkidle' }); // hydrate before filling (task 399)
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}

test('group and private chat reaches only participants and persists', async ({ browser }) => {
	test.skip(!process.env.DNDOS_COMPOSE_PROJECT, 'set a disposable DNDOS_COMPOSE_PROJECT');
	const campaign = createOwner(emails.dm, `Task 317 ${suffix.slice(0, 8)}`);
	for (const name of ['a', 'b', 'c'] as const) createOwner(emails[name], `Task 317 seed ${name}`);
	const accounts = Object.fromEntries(names.map((name) => [name, accountID(emails[name])])) as Record<
		(typeof names)[number],
		string
	>;
	sql(
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES ('${campaign}','${accounts.a}','player'),('${campaign}','${accounts.b}','player'),('${campaign}','${accounts.c}','player');`
	);
	const contexts = await Promise.all(
		names.map(() =>
			browser.newContext({
				extraHTTPHeaders: {
					'x-forwarded-proto': appURL.protocol.slice(0, -1),
					'x-forwarded-host': appURL.host
				}
			})
		)
	);
	const pages = await Promise.all(contexts.map((context) => context.newPage()));
	for (let i = 0; i < names.length; i++) await login(pages[i], emails[names[i]]);
	for (const page of pages) {
		await page.goto(`/campaigns/${campaign}/table`);
		await expect(page.getByText('Connected')).toBeVisible();
		await openSide(page, 'Chat');
	}
	const [dm, a, b, c] = pages;
	await a.getByLabel('Message').fill('Group hello');
	await a.getByRole('button', { name: 'Send', exact: true }).click();
	for (const page of pages) await expect(page.getByText('Group hello')).toBeVisible();
	await a.getByRole('button', { name: /^Send to:/ }).click();
	await a.getByRole('menuitemcheckbox', { name: new RegExp(emails.b) }).press('Enter');
	await a.keyboard.press('Escape');
	await expect(a.getByRole('menu')).toHaveCount(0);
	await expect(a.getByRole('button', { name: `Send to: ${emails.b}` })).toBeFocused();
	await a.getByLabel('Message').fill('Private note');
	await a.getByRole('button', { name: 'Send', exact: true }).click();
	await expect(a.getByText('Private note')).toBeVisible();
	await expect(b.getByText('Private note')).toBeVisible();
	await expect(b.getByText(`to you`)).toBeVisible();
	await expect(a.locator('.to', { hasText: emails.b })).toBeVisible();
	await expect(c.getByText('Private note')).toHaveCount(0);
	await expect(dm.getByText('Private note')).toHaveCount(0);
	// Reply goes to the sender only. The DM and C do not see it.
	await b.getByRole('button', { name: /^Reply privately/ }).click();
	await b.getByLabel('Message').fill('Private reply');
	await b.keyboard.press('Enter');
	await expect(a.getByText('Private reply')).toBeVisible();
	await expect(c.getByText('Private reply')).toHaveCount(0);
	// /w from the DM reaches only A.
	await dm.getByLabel('Message').fill(`/w ${emails.a.slice(0, 12)} psst`);
	await dm.keyboard.press('Enter');
	await expect(a.getByText('psst')).toBeVisible();
	await expect(b.getByText('psst')).toHaveCount(0);
	await b.reload();
	await expect(b.getByText('Connected')).toBeVisible();
	await openSide(b, 'Chat');
	await expect(b.getByText('Private note')).toBeVisible();

	const aTab = await contexts[1].newPage();
	await aTab.goto(`/campaigns/${campaign}/table`);
	await expect(aTab.getByText('Connected')).toBeVisible();
	await openSide(aTab, 'Chat');
	await expect(aTab.getByText('Private note')).toBeVisible();
	await dm.goto(`/campaigns/${campaign}/settings`);
	await dm.locator('summary', { hasText: emails.a }).click();
	await dm
		.getByRole('radiogroup', { name: `Private messages for ${emails.a}` })
		.locator('label', { hasText: /Deny/ })
		.click();
	await expect(dm.getByRole('status').getByText('Saved')).toBeVisible();
	await a.reload();
	await expect(a.getByText('Connected')).toBeVisible();
	await openSide(a, 'Chat');
	await a.getByRole('button', { name: /^Send to:/ }).click();
	await expect(a.getByRole('menuitemcheckbox')).toHaveCount(0);
	const denied = await a.evaluate(
		async ({ campaignId, recipientId, wsBase }) => {
			const url = new URL(wsBase);
			url.searchParams.set('campaign', campaignId);
			return await new Promise<string>((resolve, reject) => {
				const socket = new WebSocket(url);
				socket.onmessage = (event) => {
					const data = JSON.parse(event.data);
					if (data.type === 'snapshot')
						socket.send(
							JSON.stringify({ type: 'chat.send', payload: { text: 'blocked', to: [recipientId] } })
						);
					else if (data.type === 'error') {
						socket.close();
						resolve(data.error);
					}
				};
				socket.onerror = () => reject(new Error('WebSocket failed'));
			});
		},
		{ campaignId: campaign, recipientId: accounts.b, wsBase }
	);
	expect(denied).toBe('permission denied: chat.private');
	for (const context of contexts) await context.close();
});
