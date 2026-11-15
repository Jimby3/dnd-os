import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { expect, test, type Page } from '@playwright/test';

const backend = process.env.DNDOS_TASK310_BACKEND;
const db = process.env.DNDOS_TASK310_DB;
const api = process.env.DNDOS_TASK310_API;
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
	return output.match(/\(([0-9a-f-]{36})\)\s*$/m)![1];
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
	await expect(player.getByText('Revision')).toHaveCount(0);
	await expect(player.locator('textarea[name="attacks"], textarea[name="skills"]')).toHaveCount(0);
	await player.getByLabel('Stealth').selectOption('Proficient');
	await player.getByRole('button', { name: 'Add attack' }).click();
	await expect(player.getByLabel('Name', { exact: true }).first()).toBeFocused();
	await player.getByLabel('Name', { exact: true }).first().fill('Longsword');
	await player.getByLabel('To hit').first().fill('5');
	await player.getByLabel('Damage').first().fill('1d7');
	await player.getByLabel('Gold').click();
	await expect(player.getByText('Use dice like 1d8+3')).toBeVisible();
	await player.getByRole('button', { name: 'Save sheet' }).click();
	await expect(player.getByText('Sheet saved.')).toHaveCount(0);
	await player.getByLabel('Damage').first().fill('1d8+3');
	await expect(player.getByText('Use dice like 1d8+3')).toBeHidden();
	await player.getByLabel('Gold').fill('15');
	await player.getByLabel('Level 1', { exact: true }).fill('3');
	await player.getByRole('button', { name: 'Add item' }).click();
	await player.getByLabel('Name', { exact: true }).nth(1).fill('Rope');
	await player.getByRole('button', { name: 'Remove Rope' }).click();
	await player.getByRole('button', { name: 'Save sheet' }).click();
	await expect(player.getByText('Sheet saved.')).toBeVisible();
	await player.reload();
	await expect(player.getByLabel('Stealth')).toHaveValue('1');
	await expect(player.getByLabel('Name', { exact: true }).first()).toHaveValue('Longsword');
	await expect(player.getByLabel('To hit').first()).toHaveValue('5');
	await expect(player.getByLabel('Damage').first()).toHaveValue('1d8+3');
	await expect(player.getByLabel('Gold')).toHaveValue('15');
	await expect(player.getByLabel('Level 1', { exact: true })).toHaveValue('3');
	await expect(player.getByText('No equipment yet.')).toBeVisible();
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

test('a sheet saved with the old JSON fields loads and saves unchanged', async ({ browser }) => {
	test.skip(!backend || !db || !api, 'set disposable backend, database, and API URL');
	const email = `task353-legacy-${suffix}@example.invalid`;
	createOwner(email, 'Legacy campaign');
	const context = await browser.newContext();
	const page = await context.newPage();
	await login(page, email);
	const token = (await context.cookies()).find((cookie) => cookie.name === 'session')!.value;
	const headers = { Authorization: `Bearer ${token}` };
	// The shape the task 310 form posted after it parsed its JSON textareas.
	const legacy = {
		version: 1,
		name: 'Legacy Hero',
		species: 'Elf',
		background: 'Sage',
		classes: 'Wizard',
		level: 5,
		experience: 6500,
		alignment: 'Neutral good',
		abilities: { strength: 8, dexterity: 14, constitution: 12, intelligence: 18, wisdom: 12, charisma: 10 },
		save_proficiencies: {
			strength: false,
			dexterity: false,
			constitution: false,
			intelligence: true,
			wisdom: true,
			charisma: false
		},
		skill_proficiencies: { arcana: 2, history: 1, stealth: 0 },
		armor_class: 12,
		initiative_bonus: 2,
		speed: 30,
		hit_point_maximum: 27,
		hit_points: 20,
		temporary_hit_points: 3,
		hit_dice: '5d6',
		death_save_successes: 1,
		death_save_failures: 0,
		attacks: [{ name: 'Quarterstaff', detail: 'Versatile', dice: '1d6-1', modifier: 1 }],
		spells: [{ name: 'Fire bolt', dice: '2d10', modifier: 7 }, { name: 'Shield' }],
		spell_slots: { '1': 4, '2': 3, '3': 2, pact: 1 },
		equipment: [
			{ name: 'Spellbook', detail: 'Leather' },
			{ name: 'Dagger', dice: '1d4' }
		],
		features: [{ name: 'Arcane recovery', detail: 'Once a day' }],
		proficiencies: [{ name: 'Languages', detail: 'Common, Elvish' }],
		resources: [{ name: 'Arcane recovery', modifier: 3 }],
		currency: { cp: 0, sp: 12, gp: 40, gems: 2 },
		notes: 'Line one\nLine two'
	};
	const created = await context.request.post(`${api}/api/characters`, {
		headers,
		data: { rules_version: 2024, campaign_id: null, data: legacy }
	});
	expect(created.ok()).toBe(true);
	const { id } = await created.json();
	const before = await (await context.request.get(`${api}/api/characters/${id}`, { headers })).json();
	await page.goto(`/characters/${id}`);
	await page.waitForLoadState('networkidle');
	await expect(page.getByLabel('Arcana')).toHaveValue('2');
	await expect(page.getByLabel('Gems')).toHaveValue('2');
	await expect(page.getByLabel('Pact')).toHaveValue('1');
	await page.getByRole('button', { name: 'Save sheet' }).click();
	await expect(page.getByText('Sheet saved.')).toBeVisible();
	const after = await (await context.request.get(`${api}/api/characters/${id}`, { headers })).json();
	expect(after.revision).toBe(before.revision + 1);
	// A rank of 0 means not proficient, so the form drops it.
	delete before.data.skill_proficiencies.stealth;
	expect(after.data).toEqual(before.data);
	await context.close();
});
