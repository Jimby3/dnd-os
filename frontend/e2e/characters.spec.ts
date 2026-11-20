import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import AxeBuilder from '@axe-core/playwright';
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

	const otherEmail = `task310-other-${suffix}@example.invalid`;
	createOwner(otherEmail, 'Other seed campaign');
	const sql = (query: string) =>
		execFileSync('docker', ['exec', db!, 'psql', '-U', 'dndos', '-d', 'dndos', '-Atc', query], {
			encoding: 'utf8'
		}).trim();
	sql(
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) SELECT '${campaign}',id,'player' FROM accounts WHERE email='${otherEmail}'`
	);

	const playerContext = await browser.newContext();
	const dmContext = await browser.newContext();
	const otherContext = await browser.newContext();
	const player = await playerContext.newPage();
	const dm = await dmContext.newPage();
	const other = await otherContext.newPage();
	await login(player, playerEmail);
	await login(dm, dmEmail);
	await login(other, otherEmail);
	const saved = (page: Page) => expect(page.getByText('Saved', { exact: true })).toBeVisible();
	const skill = (page: Page, name: string) =>
		page.getByRole('listitem').filter({ has: page.getByRole('button', { name: new RegExp(`^${name}, `) }) });
	const noViolations = async (page: Page) =>
		expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	// Create from the dialog.
	await player.goto('/characters');
	await player.waitForLoadState('networkidle');
	await noViolations(player);
	// The dialog focuses its first field. Escape closes it and focus returns to the opener.
	const opener = player.getByRole('button', { name: 'New character' }).first();
	await opener.click();
	await expect(player.getByLabel('Name', { exact: true })).toBeFocused();
	await player.keyboard.press('Escape');
	await expect(player.getByRole('dialog')).toBeHidden();
	await expect(opener).toBeFocused();
	await opener.click();
	await noViolations(player);
	await player.getByLabel('Name', { exact: true }).fill('Player Hero');
	await player.getByRole('button', { name: 'Create character' }).click();
	const name = player.getByRole('textbox', { name: 'Character name' });
	await expect(name).toHaveValue('Player Hero');
	const sheetURL = player.url().replace(/#.*/, '');
	await expect(player.getByText('Revision')).toHaveCount(0);
	await expect(player.locator('textarea:visible')).toHaveCount(0);

	// Dexterity 16 gives Stealth +3. Proficiency gives +5. Both survive a reload.
	await player.getByLabel('Dexterity score').fill('16');
	await expect(skill(player, 'Stealth')).toContainText('+3');
	await skill(player, 'Stealth').getByRole('button').click();
	await expect(skill(player, 'Stealth')).toContainText('+5');
	await saved(player);
	await player.reload();
	await expect(player.getByLabel('Dexterity score')).toHaveValue('16');
	await expect(skill(player, 'Stealth')).toContainText('+5');
	await expect(player.getByRole('button', { name: 'Stealth, proficient' })).toBeVisible();
	await noViolations(player);

	// An attack, then bad damage dice that stay out of the save.
	await player.getByRole('tab', { name: 'Actions' }).click();
	await player.getByRole('button', { name: 'Add attack' }).click();
	await player.getByLabel('Name', { exact: true }).fill('Longsword');
	await player.getByLabel('To hit').fill('5');
	await player.getByLabel('Damage').fill('1d7');
	await expect(player.getByLabel('Damage')).toHaveAttribute('aria-invalid', 'true');
	await expect(player.getByText('Fix the damage dice')).toBeVisible();
	await player.getByLabel('Damage').fill('1d8+3');
	await expect(player.getByText('Fix the damage dice')).toBeHidden();
	await saved(player);
	await noViolations(player);
	for (const tab of ['Inventory', 'Features', 'Notes']) {
		await player.getByRole('tab', { name: tab }).click();
		await noViolations(player);
	}
	await player.reload();
	await expect(player.getByRole('tab', { name: 'Notes', selected: true })).toBeVisible();
	await player.getByRole('tab', { name: 'Actions' }).click();
	await expect(player.getByRole('button', { name: /^Longsword/ })).toContainText('1d8+3');

	// Assign to the campaign from the header menu.
	await player.getByRole('button', { name: 'Character actions' }).click();
	await player.getByRole('menuitem', { name: 'Move to Task 310 campaign' }).click();
	await expect(player.getByText('Task 310 campaign', { exact: true })).toBeVisible();

	// The DM edits the assigned sheet.
	await dm.goto(sheetURL);
	await dm.waitForLoadState('networkidle');
	await dm.getByRole('textbox', { name: 'Character name' }).fill('DM Edited Hero');
	await saved(dm);
	await player.reload();
	await expect(name).toHaveValue('DM Edited Hero');

	// The party roster lists the sheet. A player with no character is offered one.
	await dm.goto(`/campaigns/${campaign}`);
	await expect(dm.getByRole('link', { name: /DM Edited Hero/ })).toBeVisible();
	await other.goto(`/campaigns/${campaign}`);
	await expect(other.getByRole('link', { name: /Add your character/ })).toBeVisible();

	// A second tab saves first. The first tab sees the conflict and loads the latest version.
	const second = await playerContext.newPage();
	await second.goto(sheetURL);
	await second.getByRole('textbox', { name: 'Character name' }).fill('Second Tab Hero');
	await saved(second);
	await name.fill('First Tab Hero');
	await expect(player.getByText('This sheet changed somewhere else')).toBeVisible();
	await player.getByRole('button', { name: 'Load latest' }).click();
	await expect(name).toHaveValue('Second Tab Hero');
	await second.close();

	// Unassign from the header menu.
	await player.getByRole('button', { name: 'Character actions' }).click();
	await player.getByRole('menuitem', { name: 'Remove from campaign' }).click();
	await expect(player.getByText('Not in a campaign', { exact: true })).toBeVisible();

	// Archive, then restore.
	await player.getByRole('button', { name: 'Character actions' }).click();
	await player.getByRole('menuitem', { name: 'Archive character' }).click();
	await expect(player.getByText('This character is archived.')).toBeVisible();
	await expect(player.getByRole('textbox', { name: 'Character name' })).toHaveCount(0);
	await player.getByRole('button', { name: 'Restore' }).click();
	await expect(player.getByText('This character is archived.')).toBeHidden();

	// The DM creates a character for the player. A second one for the same player is refused.
	await dm.goto(`/characters?campaign=${campaign}`);
	await dm.waitForLoadState('networkidle');
	await dm.getByLabel('Played by').selectOption(playerID);
	await dm.getByLabel('Name', { exact: true }).fill('DM Created Hero');
	await dm.getByRole('button', { name: 'Create character' }).click();
	await expect(dm.getByRole('textbox', { name: 'Character name' })).toHaveValue('DM Created Hero');
	const createdURL = dm.url().replace(/#.*/, '');
	await dm.goto(`/characters?campaign=${campaign}`);
	await dm.waitForLoadState('networkidle');
	await dm.getByLabel('Played by').selectOption(playerID);
	await dm.getByLabel('Name', { exact: true }).fill('Second DM Hero');
	await dm.getByRole('button', { name: 'Create character' }).click();
	await expect(dm.getByText('This player already has a character in that campaign.')).toBeVisible();

	// Another player reads that sheet as text.
	await other.goto(createdURL);
	await other.waitForLoadState('networkidle');
	await expect(other.getByRole('heading', { name: 'DM Created Hero' })).toBeVisible();
	await expect(other.getByRole('textbox')).toHaveCount(0);
	await expect(other.getByRole('button', { name: 'Character actions' })).toHaveCount(0);

	// Import the synthetic PDF. The draft shows warnings and saves when created.
	await player.goto('/characters');
	await player.waitForLoadState('networkidle');
	await player.getByRole('button', { name: 'Import PDF' }).first().click();
	await noViolations(player);
	await player.getByLabel('Character PDF').setInputFiles({
		name: 'synthetic-character.pdf',
		mimeType: 'application/pdf',
		buffer: readFileSync('../backend/testdata/synthetic-character.pdf')
	});
	await player.getByRole('button', { name: 'Read PDF' }).click();
	await expect(player.getByText(/Imported \d+ fields/)).toBeVisible();
	await expect(player.getByRole('textbox', { name: 'Character name' })).toHaveValue('Test Hero');
	await player.getByRole('button', { name: 'Create character' }).click();
	await expect(player.getByRole('textbox', { name: 'Character name' })).toHaveValue('Test Hero');
	await expect(player).toHaveURL(/\/characters\/[0-9a-f-]{36}/);
	await playerContext.close();
	await dmContext.close();
	await otherContext.close();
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
	await expect(page.getByRole('button', { name: 'Arcana, expertise' })).toBeVisible();
	await page.getByRole('tab', { name: 'Inventory' }).click();
	await expect(page.getByLabel('Gems')).toHaveValue('2');
	// The sheet shows slot levels 1-9. The pact key has no field, so the unchanged data check covers it.
	// Typing the same value is an edit. The sheet saves and comes back unchanged.
	await page.getByRole('textbox', { name: 'Character name' }).fill('Legacy Hero');
	await expect(page.getByText('Saved', { exact: true })).toBeVisible();
	const after = await (await context.request.get(`${api}/api/characters/${id}`, { headers })).json();
	expect(after.revision).toBe(before.revision + 1);
	expect(after.data).toEqual(before.data);
	await context.close();
});
