import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Browser, type Page } from '@playwright/test';

const appURL = new URL(process.env.DNDOS_BASE_URL ?? 'http://127.0.0.1:3310');
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const password = 'Task373-test-password';
const suffix = randomUUID();
const ownerEmail = `task373-owner-${suffix}@example.invalid`;
const playerEmail = `task373-player-${suffix}@example.invalid`;
const secondEmail = `task373-second-${suffix}@example.invalid`;

function docker(args: string[], input?: string) {
	return execFileSync('docker', ['compose', '-p', project, ...args], { input, encoding: 'utf8' });
}
function sql(input: string) {
	return docker(
		['exec', '-T', 'db', 'sh', '-c', 'psql -At -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		input
	);
}
function createOwner(email: string, campaign: string, name: string) {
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
			name,
			'--campaign',
			campaign
		],
		`${password}\n`
	);
	const id = output.match(/campaign .+ \(([0-9a-f-]{36})\)/)?.[1];
	expect(id).toBeTruthy();
	return id!;
}
const accountID = (email: string) => sql(`SELECT id FROM accounts WHERE email='${email}';`).trim();
async function login(page: Page, email: string) {
	await page.goto('/login', { waitUntil: 'networkidle' }); // hydrate before filling (task 399)
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}
// The login form action checks the origin. Send the forwarded headers the proxy sends.
const newContext = (browser: Browser) =>
	browser.newContext({
		extraHTTPHeaders: { 'x-forwarded-proto': appURL.protocol.slice(0, -1), 'x-forwarded-host': appURL.host }
	});
async function axe(page: Page, include: string) {
	const result = await new AxeBuilder({ page }).include(include).analyze();
	expect(result.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
}
const shots = process.env.DNDOS_SHOTS;
async function shot(page: Page, name: string) {
	if (shots) await page.screenshot({ path: `${shots}/${name}.png` });
}

test('owner changes a role and removes a member while they are at the table', async ({ browser }) => {
	test.skip(!process.env.DNDOS_COMPOSE_PROJECT, 'set a disposable DNDOS_COMPOSE_PROJECT');
	const campaign = createOwner(ownerEmail, `Task 373 ${suffix.slice(0, 8)}`, 'Owner');
	createOwner(playerEmail, `Task 373 seed ${suffix.slice(0, 8)}`, 'Player');
	createOwner(secondEmail, `Task 373 seed2 ${suffix.slice(0, 8)}`, 'Second');
	const player = accountID(playerEmail);
	const second = accountID(secondEmail);
	sql(
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES ('${campaign}','${player}','player'),('${campaign}','${second}','player');`
	);
	const [ownerCtx, playerCtx, secondCtx] = await Promise.all([
		newContext(browser),
		newContext(browser),
		newContext(browser)
	]);
	const [owner, p, s] = await Promise.all([ownerCtx.newPage(), playerCtx.newPage(), secondCtx.newPage()]);
	await login(owner, ownerEmail);
	await login(p, playerEmail);
	await login(s, secondEmail);

	// Non-owner: no menus and no account ids. The email rule is in the Go test (display name equals email here).
	await s.goto(`/campaigns/${campaign}`);
	await expect(s.getByRole('heading', { name: 'Party' })).toBeVisible();
	await expect(s.getByRole('button', { name: /^Actions for/ })).toHaveCount(0);
	await expect(s.getByText(player)).toHaveCount(0);
	await expect(s.getByText(playerEmail)).toHaveCount(0);

	// A connected player shows as at the table now.
	await p.goto(`/campaigns/${campaign}/table`);
	await expect(p.getByText('Connected')).toBeVisible();
	await expect(
		p.getByRole('toolbar', { name: 'Table tools' }).getByRole('button', { name: 'Fog', exact: true })
	).toHaveCount(0);
	await owner.goto(`/campaigns/${campaign}`);
	const row = owner.getByRole('listitem').filter({ hasText: playerEmail });
	await expect(row.getByText('At the table now')).toBeVisible();
	await expect(owner.getByText(player)).toHaveCount(0);
	await expect(
		owner.getByRole('listitem').filter({ hasText: secondEmail }).getByText('Never joined the table')
	).toBeVisible();

	// Menu and dialog pass axe.
	await owner.setViewportSize({ width: 1400, height: 860 });
	await row.getByRole('button', { name: 'Actions for Player' }).click();
	await expect(owner.getByRole('menu')).toBeVisible();
	await axe(owner, '[role="menu"]');
	await shot(owner, `menu-${owner.viewportSize()?.width}`);
	await owner.setViewportSize({ width: 390, height: 800 });
	await shot(owner, `menu-${owner.viewportSize()?.width}`);
	await owner.setViewportSize({ width: 1400, height: 860 });

	// Make DM. The player's table shows DM tools after a toast.
	await owner.getByRole('menuitem', { name: 'Make DM' }).click();
	await expect(row.getByText('DM', { exact: true })).toBeVisible();
	await expect(p.getByText('Your role is now DM')).toBeVisible();
	await expect(
		p.getByRole('toolbar', { name: 'Table tools' }).getByRole('button', { name: 'Fog', exact: true })
	).toBeVisible();

	// Back to player. Then remove while at the table.
	await row.getByRole('button', { name: 'Actions for Player' }).click();
	await owner.getByRole('menuitem', { name: 'Make player' }).click();
	await expect(p.getByText('Your role is now player')).toBeVisible();
	await row.getByRole('button', { name: 'Actions for Player' }).click();
	await owner.getByRole('menuitem', { name: 'Remove from campaign' }).click();
	const dialog = owner.getByRole('dialog');
	await expect(dialog).toBeVisible();
	await axe(owner, 'dialog');
	await shot(owner, `dialog-${owner.viewportSize()?.width}`);
	await owner.setViewportSize({ width: 390, height: 800 });
	await shot(owner, `dialog-${owner.viewportSize()?.width}`);
	await owner.setViewportSize({ width: 1400, height: 860 });
	await dialog.getByRole('button', { name: 'Remove', exact: true }).click();
	await expect(owner.getByText('Player was removed.')).toBeVisible();
	await expect(owner.getByRole('listitem').filter({ hasText: playerEmail })).toHaveCount(0);
	await expect(p.getByText('You are no longer a member of')).toBeVisible();
	await expect(p.getByRole('link', { name: 'Back to my campaigns' })).toBeVisible();
	await p.goto(`/campaigns/${campaign}/table`);
	await expect(p.getByText('Connected')).toHaveCount(0);

	// The sole DM cannot be demoted or removed.
	await owner.getByRole('button', { name: 'Actions for Owner' }).click();
	await expect(owner.getByRole('menuitem', { name: 'Make player' })).toHaveAttribute('aria-disabled', 'true');
	await expect(owner.getByRole('menuitem', { name: 'Remove from campaign' })).toHaveCount(0);
	await owner.keyboard.press('Escape');

	// The owner can manage the campaign after stepping down, but the table must show player tools.
	await owner.getByRole('button', { name: 'Actions for Second' }).click();
	await owner.getByRole('menuitem', { name: 'Make DM' }).click();
	await owner.getByRole('button', { name: 'Actions for Owner' }).click();
	await owner.getByRole('menuitem', { name: 'Make player' }).click();
	await expect(
		owner.getByRole('listitem').filter({ hasText: ownerEmail }).getByText('Player', { exact: true })
	).toBeVisible();
	await owner.goto(`/campaigns/${campaign}/table`);
	await expect(owner.getByText('Connected')).toBeVisible();
	await expect(
		owner.getByRole('toolbar', { name: 'Table tools' }).getByRole('button', { name: 'Fog', exact: true })
	).toHaveCount(0);
});
