import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { expect, test, type Page } from '@playwright/test';

const backend = process.env.DNDOS_TASK310_BACKEND;
const db = process.env.DNDOS_TASK310_DB;
const password = 'Task310-test-password';
const suffix = randomUUID();
const dmEmail = `task310-dm-${suffix}@example.invalid`;
const playerEmail = `task310-player-${suffix}@example.invalid`;

function createOwner(email: string, campaign: string) {
	const output = execFileSync(
		'docker',
		[
			'exec',
			'-i',
			backend!,
			'/backend',
			'create-owner',
			'--email',
			email,
			'--name',
			email,
			'--campaign',
			campaign
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	return output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1]!;
}
async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}

test('player and DM exercise sheet actions', async ({ browser }) => {
	test.skip(!backend || !db, 'set disposable backend and database containers');
	const campaign = createOwner(dmEmail, 'Task 310 campaign');
	createOwner(playerEmail, 'Player seed campaign');
	const playerID = execFileSync(
		'docker',
		[
			'exec',
			db!,
			'psql',
			'-U',
			'dndos',
			'-d',
			'dndos',
			'-Atc',
			`SELECT id FROM accounts WHERE email='${playerEmail}'`
		],
		{ encoding: 'utf8' }
	).trim();
	execFileSync('docker', [
		'exec',
		db!,
		'psql',
		'-U',
		'dndos',
		'-d',
		'dndos',
		'-c',
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES('${campaign}','${playerID}','player')`
	]);

	const playerContext = await browser.newContext();
	const dmContext = await browser.newContext();
	const player = await playerContext.newPage();
	const dm = await dmContext.newPage();
	await login(player, playerEmail);
	await login(dm, dmEmail);

	await player.goto('/characters');
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Character name').fill('Player Hero');
	await player.getByRole('button', { name: 'Create sheet' }).click();
	await expect(player.getByRole('heading', { name: 'Player Hero' })).toBeVisible();
	const sheetURL = player.url();
	await player.getByLabel('Assign to campaign').selectOption(campaign);
	await player.getByRole('button', { name: 'Save assignment' }).click();
	await expect(player.getByText('Assignment saved.')).toBeVisible();

	await dm.goto(sheetURL);
	await dm.waitForLoadState('networkidle');
	await expect(dm.getByRole('heading', { name: 'Player Hero' })).toBeVisible();
	await dm.getByLabel('Character name').fill('DM Edited Hero');
	await dm.getByRole('button', { name: 'Save sheet' }).click();
	await expect(dm.getByText('Sheet saved.')).toBeVisible();
	await player.reload();
	await expect(player.getByRole('heading', { name: 'DM Edited Hero' })).toBeVisible();

	await player.getByRole('button', { name: 'Archive sheet' }).click();
	await expect(player.getByText('Sheet archived.')).toBeVisible();
	await player.getByRole('button', { name: 'Restore sheet' }).click();
	await expect(player.getByText('Sheet restored.')).toBeVisible();

	await dm.goto(`/characters?campaign=${campaign}`);
	await dm.waitForLoadState('networkidle');
	await dm.getByLabel('Sheet owner').selectOption(playerID);
	await dm.getByLabel('Character name').fill('DM Created Hero');
	await dm.getByRole('button', { name: 'Create sheet' }).click();
	await expect(dm.getByRole('heading', { name: 'DM Created Hero' })).toBeVisible();

	await player.goto('/characters');
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Character PDF, 10 MB maximum').setInputFiles({
		name: 'synthetic-character.pdf',
		mimeType: 'application/pdf',
		buffer: readFileSync('../backend/testdata/synthetic-character.pdf')
	});
	await player.getByRole('button', { name: 'Preview PDF' }).click();
	await expect(player.getByText(/Mapped \d+ PDF fields/)).toBeVisible();
	await expect(player.getByLabel('Character name')).toHaveValue('Test Hero');
	await playerContext.close();
	await dmContext.close();
});
