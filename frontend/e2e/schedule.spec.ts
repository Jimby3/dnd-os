import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const project = process.env.DNDOS_COMPOSE_PROJECT;
const baseURL = process.env.DNDOS_BASE_URL;
const backendURL = process.env.DNDOS_API_BASE_URL;
if (!project || !baseURL || !backendURL) {
	throw new Error('Set DNDOS_COMPOSE_PROJECT, DNDOS_BASE_URL, and DNDOS_API_BASE_URL for the test stack.');
}
const origin = new URL(baseURL);
const password = 'Task 363 Schedule-Test-Password!';
const dmEmail = `task363-dm-${randomUUID()}@example.invalid`;
const playerEmail = `task363-player-${randomUUID()}@example.invalid`;
const campaignName = 'The Ashen Road';
const title = 'Through the Black Gate';
const dmZone = 'America/Denver';
const playerZone = 'Europe/London';

function docker(args: string[], input: string) {
	return execFileSync('docker', ['compose', '-p', project!, 'exec', '-T', ...args], {
		input,
		encoding: 'utf8'
	});
}

test.afterAll(() => {
	docker(
		['db', 'sh', '-c', 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		`DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));
DELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');`
	);
});

async function post(path: string, body: object, token?: string) {
	const response = await fetch(`${backendURL}${path}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
		body: JSON.stringify(body)
	});
	expect(response.ok, `${path} returned ${response.status}`).toBe(true);
	return response.json();
}

function localFields(date: Date) {
	return {
		date: new Intl.DateTimeFormat('sv-SE', {
			timeZone: dmZone,
			year: 'numeric',
			month: '2-digit',
			day: '2-digit'
		}).format(date),
		clock: new Intl.DateTimeFormat('en-US', {
			timeZone: dmZone,
			hour: '2-digit',
			minute: '2-digit',
			hourCycle: 'h23'
		}).format(date)
	};
}

function clockLabel(date: Date, timeZone: string) {
	return new Intl.DateTimeFormat('en-US', {
		timeZone,
		hour: 'numeric',
		minute: '2-digit',
		hour12: true,
		timeZoneName: 'short'
	})
		.format(date)
		.replaceAll('\u202f', ' ')
		.replace(/\b[AP]M\b/g, (period) => period.toLowerCase());
}

async function screenshots(page: Page, name: string) {
	for (const [width, height] of [
		[1400, 860],
		[390, 800]
	]) {
		await page.setViewportSize({ width, height });
		await expect
			.poll(() => page.evaluate(() => document.documentElement.scrollWidth))
			.toBeLessThanOrEqual(width);
		await page.screenshot({ path: test.info().outputPath(`${name}-${width}.png`) });
	}
	await page.setViewportSize({ width: 1400, height: 860 });
}

async function axe(page: Page, include: string) {
	const result = await new AxeBuilder({ page }).include(include).analyze();
	expect(
		result.violations.map(({ id, nodes }) => `${id}: ${nodes.map((node) => node.target).join(', ')}`)
	).toEqual([]);
}

test('DM schedules sessions and a player responds in their own time zone', async ({ browser }) => {
	test.setTimeout(120000);
	const output = docker(
		[
			'backend',
			'/backend',
			'create-owner',
			'--email',
			dmEmail,
			'--name',
			'Dungeon Master',
			'--campaign',
			campaignName
		],
		`${password}\n`
	);
	const campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1];
	expect(campaignId).toBeTruthy();
	const campaign = `/campaigns/${campaignId}`;
	const { token: dmToken } = await post('/api/login', { email: dmEmail, password });
	const { token: inviteToken } = await post(`/api${campaign}/invites`, { role: 'player' }, dmToken);
	const { token: playerToken } = await post(`/api/invites/${inviteToken}/register`, {
		email: playerEmail,
		name: 'Rowan',
		password
	});
	const context = async (timezoneId: string, token: string) => {
		const ctx = await browser.newContext({
			timezoneId,
			viewport: { width: 1400, height: 860 },
			extraHTTPHeaders: { 'x-forwarded-host': origin.host, 'x-forwarded-proto': origin.protocol.slice(0, -1) }
		});
		await ctx.addCookies([
			{ name: 'session', value: token, url: origin.origin, httpOnly: true, sameSite: 'Lax' }
		]);
		return ctx.newPage();
	};
	const dm = await context(dmZone, dmToken);
	const player = await context(playerZone, playerToken);

	const start = new Date();
	start.setUTCDate(start.getUTCDate() + 4);
	start.setUTCHours(1, 0, 0, 0);
	const moved = new Date(start.getTime() + 3600000);
	const past = new Date(start.getTime() - 14 * 86400000);
	await post(
		`/api${campaign}/game-sessions`,
		{ title: 'The bridge at dusk', starts_at: past.toISOString() },
		dmToken
	);

	await dm.goto(campaign);
	await expect(dm.getByText('No session scheduled. Pick a date so your players can plan.')).toBeVisible();
	await dm.getByRole('link', { name: 'Schedule' }).click();
	await expect(dm.getByRole('heading', { name: 'Sessions', exact: true })).toBeVisible();
	await expect(dm.locator('details.past')).not.toHaveAttribute('open');
	const schedule = dm.getByRole('button', { name: 'Schedule session' });
	await schedule.press('Enter');
	const dialog = dm.getByRole('dialog');
	const date = dialog.getByLabel('Date', { exact: true });
	const clock = dialog.getByLabel('Start time');
	const save = dialog.getByRole('button', { name: 'Save', exact: true });
	await expect(date).toBeFocused();
	await date.fill(localFields(past).date);
	await clock.fill(localFields(past).clock);
	await save.click();
	await expect(dialog.getByText('Pick a date in the future.')).toBeVisible();
	await expect(date).toBeFocused();

	await date.fill(localFields(start).date);
	await clock.fill(localFields(start).clock);
	await expect(dialog.getByText('Pick a date in the future.')).toHaveCount(0);
	await dialog.getByLabel('Title').fill(title);
	await dialog.getByLabel('Note (optional)').fill('Bring the map from the watchtower.');
	await axe(dm, 'dialog');
	await screenshots(dm, 'dialog');
	await save.click();
	const copy = dialog.getByRole('button', { name: 'Schedule the next one a week later' });
	await expect(copy).toBeFocused();
	await copy.click();
	const followingWeek = new Date(start.getTime() + 7 * 86400000);
	await expect(date).toHaveValue(localFields(followingWeek).date);
	await expect(clock).toHaveValue(localFields(start).clock);
	await expect(dialog.getByLabel('Title')).toHaveValue('');
	await dm.keyboard.press('Escape');
	await expect(dialog).not.toBeVisible();
	await expect(schedule).toBeFocused();

	const dmRow = dm.locator('li.session-row').filter({ hasText: title });
	await expect(dmRow.locator('time')).toContainText(clockLabel(start, dmZone));
	await expect(dmRow).toContainText('3 hours');
	await expect(dm.getByText('Session forms')).toHaveCount(0);
	await dm.getByText('Past sessions (1)').click();
	await expect(dm.getByText('The bridge at dusk')).toBeVisible();
	await expect(
		dm.locator('li.session-row').filter({ hasText: 'The bridge at dusk' }).getByRole('radio')
	).toHaveCount(0);
	await axe(dm, 'main');
	await screenshots(dm, 'schedule');

	await player.goto(`${campaign}/schedule`);
	await expect(player.getByRole('button', { name: 'Schedule session' })).toHaveCount(0);
	await expect(player.getByRole('button', { name: `Actions for ${title}` })).toHaveCount(0);
	const playerRow = player.locator('li.session-row').filter({ hasText: title });
	await expect(playerRow.locator('time')).toContainText(clockLabel(start, playerZone));
	const going = playerRow.getByRole('radio', { name: 'Going' });
	await going.press('Space');
	await expect(playerRow.getByText('1 going · 1 not answered')).toBeVisible();

	await dm.getByRole('link', { name: 'Overview' }).click();
	const next = dm.getByRole('region', { name: 'Next session' });
	await expect(next).toContainText(title);
	await expect(next).toContainText(clockLabel(start, dmZone));
	await expect(next.getByText('1 going · 1 not answered')).toBeVisible();
	await expect(next.getByText('Rowan')).toBeVisible();
	await screenshots(dm, 'overview');

	await dm.goto('/');
	const card = dm.getByRole('listitem').filter({ has: dm.getByRole('link', { name: campaignName }) });
	await expect(card).toContainText('Next session:');
	await expect(card).toContainText(clockLabel(start, dmZone));
	await dm.goto(campaign);
	await next.getByRole('button', { name: 'Edit' }).click();
	await clock.fill(localFields(moved).clock);
	await dialog.getByLabel('No end time').check();
	await save.click();
	await expect(dialog).not.toBeVisible();
	await expect(next).not.toContainText('3 hours');
	await expect(next).toContainText(clockLabel(moved, dmZone));

	await player.reload();
	await expect(playerRow.locator('time')).toContainText(clockLabel(moved, playerZone));
	await expect(playerRow).not.toContainText('3 hours');
	await player.getByRole('link', { name: 'Overview' }).click();
	const playerNext = player.getByRole('region', { name: 'Next session' });
	await playerNext.getByRole('button', { name: 'Clear RSVP' }).click();
	await expect(playerNext.getByText('2 not answered')).toBeVisible();
	await expect(playerNext.getByRole('radio', { name: 'Going' })).not.toBeChecked();

	await dm.getByRole('link', { name: 'Schedule' }).click();
	const actions = dmRow.getByRole('button', { name: `Actions for ${title}` });
	await actions.press('ArrowDown');
	await dm.getByRole('menuitem', { name: 'Cancel session' }).click();
	await expect(dialog).toContainText('Players see it as cancelled.');
	await dialog.getByRole('button', { name: 'Cancel session' }).click();
	await expect(dmRow.getByText('Cancelled', { exact: true })).toBeVisible();

	await dm.goto('/');
	await expect(card).not.toContainText('Next session:');
	await dm.goto(`${campaign}/schedule`);
	await actions.click();
	await dm.getByRole('menuitem', { name: 'Restore' }).click();
	await expect(dmRow.getByText('Cancelled', { exact: true })).toHaveCount(0);
	await actions.click();
	await dm.getByRole('menuitem', { name: 'Delete session' }).click();
	await dialog.getByRole('button', { name: 'Keep it' }).click();
	await expect(dmRow).toBeVisible();
	await actions.click();
	await dm.getByRole('menuitem', { name: 'Delete session' }).click();
	await dialog.getByRole('button', { name: 'Delete session' }).click();
	await expect(dmRow).toHaveCount(0);
	await expect(dm.getByText('No upcoming sessions.')).toBeVisible();
});
