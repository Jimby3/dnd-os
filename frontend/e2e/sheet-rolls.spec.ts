import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type BrowserContext, type Page } from '@playwright/test';
import * as devalue from 'devalue';

// Task 351: roll from saved sheet fields and see the result on the board.
const email = `task351-dm-${randomUUID()}@example.invalid`;
const playerEmail = `task351-player-${randomUUID()}@example.invalid`;
const password = 'Task351-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
const api = process.env.DNDOS_API_URL ?? 'http://127.0.0.1:13512';
// Set TASK351_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK351_SHOTS;

type Roll = {
	id: string;
	total: number;
	dice: number[];
	hidden?: boolean;
	sheet_details?: { label: string; health?: { outcome?: string } };
};
type Frame = { type: string; roll?: Roll; roller_name?: string };

function composeExec(args: string[], input: string) {
	return execFileSync('docker', ['compose', ...composeArgs, '-p', project, 'exec', '-T', ...args], {
		input,
		encoding: 'utf8'
	});
}

function sql(input: string) {
	return composeExec(
		['db', 'sh', '-c', 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		input
	);
}

// Use the character tests' create-owner and membership setup with the disposable database.
function createOwner(address: string, name: string, campaign: string) {
	const output = composeExec(
		['backend', '/backend', 'create-owner', '--email', address, '--name', name, '--campaign', campaign],
		`${password}\n`
	);
	return output.match(/\(([0-9a-f-]{36})\)\s*$/m)![1];
}

test.afterAll(() => {
	const who = `(SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'))`;
	sql(`DELETE FROM character_sheets WHERE owner_account_id IN ${who};
		DELETE FROM campaigns WHERE owner_account_id IN ${who};
		DELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');`);
});

async function login(page: Page, address: string) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(address);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
}

async function shoot(page: Page, name: string) {
	if (shots) await page.screenshot({ path: `${shots}/${name}.png`, fullPage: true });
}

// Collects the dice events a page receives from its room.
function diceFrames(page: Page) {
	const frames: Frame[] = [];
	page.on('websocket', (ws) =>
		ws.on('framereceived', (f) => {
			try {
				const m = JSON.parse(String(f.payload));
				if (m.type === 'dice.roll' || m.type === 'dice.secret') frames.push(m);
			} catch {
				// Not JSON.
			}
		})
	);
	return frames;
}

// A sheet page that rolls by field name. Fixed faces replace the physics result in the browser request.
async function sheetRoller(page: Page) {
	let fixed: number[] | null = null;
	await page.route(
		(url) => url.search === '?/roll',
		async (route) => {
			const body = route.request().postData()!;
			if (!fixed) return route.continue();
			const json = body.match(/\r\n\r\n(\{[\s\S]*\})\r\n--/)![1];
			const request = JSON.parse(json);
			request.faces = fixed;
			delete request.throws;
			fixed = null;
			await route.continue({ postData: body.replace(json, () => JSON.stringify(request)) });
		}
	);
	return async (button: string, faces?: number[], click?: () => Promise<void>) => {
		fixed = faces ?? null;
		const response = page.waitForResponse((r) => r.url().endsWith('?/roll'));
		if (click) await click();
		else await page.getByRole('button', { name: new RegExp(`^${button}`) }).click();
		const body = await (await response).json();
		expect(body.type, JSON.stringify(body)).toBe('success');
		const roll = devalue.parse(body.data).rolled.roll as Roll;
		await expect(result(page)).toContainText(roll.sheet_details!.label);
		await expect(result(page)).toContainText(`= ${roll.total}`);
		return roll;
	};
}

// The live result line under the sheet roll controls.
const result = (page: Page) => page.getByRole('region', { name: 'Roll from sheet' }).getByRole('status');

async function openHistory(page: Page) {
	await page.getByRole('button', { name: 'Dice', exact: true }).click();
	await page.getByRole('button', { name: 'Roll history' }).click();
	return page.locator('#dice-history');
}

async function newContext(browser: import('@playwright/test').Browser) {
	return browser.newContext({ extraHTTPHeaders: forwardedHeaders, viewport: { width: 1400, height: 860 } });
}

async function createSheet(context: BrowserContext, campaignId: string | null, name: string) {
	const token = (await context.cookies()).find((cookie) => cookie.name === 'session')!.value;
	const response = await context.request.post(`${api}/api/characters`, {
		headers: { Authorization: `Bearer ${token}` },
		data: {
			rules_version: 2024,
			campaign_id: campaignId,
			data: {
				version: 1,
				name,
				level: 1,
				abilities: {
					strength: 10,
					dexterity: 16,
					constitution: 14,
					intelligence: 10,
					wisdom: 12,
					charisma: 8
				},
				save_proficiencies: { dexterity: true },
				skill_proficiencies: { stealth: 1, perception: 2 },
				hit_point_maximum: 20,
				hit_points: 10,
				hit_dice: '1d8 + 1d10',
				attacks: [{ name: 'Longsword', dice: '1d8+3', modifier: 5 }],
				spells: [{ name: 'Fire bolt', dice: '2d10', modifier: 4 }],
				equipment: [{ name: 'Dagger', dice: '1d4' }],
				features: [{ name: 'Second wind', dice: '1d10+1' }],
				proficiencies: [{ name: 'Tools', dice: '1d6' }],
				resources: [{ name: 'Luck', dice: '1d4' }]
			}
		}
	});
	expect(response.ok(), await response.text()).toBe(true);
	return (await response.json()).id as string;
}

test('players and DMs roll from saved sheets and see results on the board', async ({ browser }) => {
	test.setTimeout(300000);
	const campaignId = createOwner(email, 'Task 351 DM', 'Task 351 rolls');
	createOwner(playerEmail, 'Pip', 'Player seed campaign');
	sql(`INSERT INTO campaign_memberships(campaign_id,account_id,role)
		SELECT '${campaignId}', id, 'player' FROM accounts WHERE email='${playerEmail}';`);
	const dmContext = await newContext(browser);
	const playerContext = await newContext(browser);
	const dm = await dmContext.newPage();
	const board = await playerContext.newPage();
	await login(dm, email);
	await login(board, playerEmail);
	const sheetId = await createSheet(playerContext, campaignId, 'Hero');

	const dmFrames = diceFrames(dm);
	const playerFrames = diceFrames(board);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await board.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeAttached();
	await expect(board.getByText('Connected')).toBeAttached();

	// The player follows My sheet into a new tab. The board stays open.
	const [sheet] = await Promise.all([
		playerContext.waitForEvent('page'),
		board.getByRole('link', { name: /My sheet/ }).click()
	]);
	await sheet.waitForLoadState('networkidle');
	expect(new URL(sheet.url()).pathname).toBe(`/characters/${sheetId}`);
	await sheet.getByRole('tab', { name: 'Rolls' }).click();
	const roll = await sheetRoller(sheet);

	// One real physics roll. The sheet and both boards show the same roll ID.
	const stealth = await roll('Stealth');
	expect(stealth.dice).toHaveLength(1);
	expect(stealth.total).toBe(stealth.dice[0] + 5);
	await expect.poll(() => dmFrames.at(-1)?.roll?.id).toBe(stealth.id);
	await expect.poll(() => playerFrames.at(-1)?.roll?.id).toBe(stealth.id);
	expect(dmFrames.at(-1)!.roll!.sheet_details!.label).toBe('Stealth');
	await expect(dm.locator('.dice-canvas')).toHaveCSS('opacity', '1', { timeout: 20000 });
	await shoot(sheet, 'sheet-desktop');

	// Every action family, with fixed faces for exact totals.
	const cases: [string, number[], number, string?][] = [
		['Strength check', [11], 11],
		['Perception', [10], 15, '+4 Expertise'],
		['Initiative', [9], 12],
		['Longsword attack', [13], 18],
		['Longsword damage', [6], 9, '+3 Bonus'],
		['Fire bolt attack', [8], 12],
		['Fire bolt roll', [3, 9], 12],
		['Dagger roll', [2], 2],
		['Second wind roll', [7], 8],
		['Tools roll', [4], 4],
		['Luck roll', [3], 3]
	];
	for (const [button, faces, total, shown] of cases) {
		const rolled = await roll(button, faces);
		expect(rolled.total, button).toBe(total);
		if (shown) await expect(result(sheet)).toContainText(shown);
		await expect.poll(() => dmFrames.at(-1)?.roll?.id).toBe(rolled.id);
	}
	// Advantage keeps the higher die and shows both.
	await sheet.getByText('Advantage', { exact: true }).click();
	const save = await roll('Dexterity save', [4, 15]);
	expect(save.total).toBe(20);
	await expect(result(sheet)).toContainText('Advantage: kept 15.');
	await sheet.getByText('Normal', { exact: true }).first().click();

	// A DM private roll reaches only DMs. The player gets the secret notice.
	const dmSheet = await dmContext.newPage();
	await dmSheet.goto(`/characters/${sheetId}#rolls`);
	await dmSheet.waitForLoadState('networkidle');
	const dmRoll = await sheetRoller(dmSheet);
	await dmSheet.getByRole('switch', { name: 'Private roll' }).click();
	const secret = await dmRoll('Wisdom check', [12]);
	expect(secret.hidden).toBe(true);
	await expect.poll(() => dmFrames.at(-1)?.roll?.id).toBe(secret.id);
	await expect.poll(() => playerFrames.at(-1)?.type).toBe('dice.secret');
	expect(playerFrames.at(-1)!.roll).toBeUndefined();
	await expect(board.getByText('Task 351 DM rolled in secret.')).toBeVisible();

	// History after reload keeps sheet details and filters the private roll.
	await dm.reload();
	await board.reload();
	const dmHistory = await openHistory(dm);
	await expect(dmHistory).toContainText('Stealth');
	await expect(dmHistory).toContainText('Wisdom check');
	await expect(dmHistory).toContainText('(private)');
	await shoot(dm, 'board-history-desktop');
	const playerHistory = await openHistory(board);
	await expect(playerHistory).toContainText('Stealth');
	await expect(playerHistory).not.toContainText('Wisdom check');
	await expect(playerHistory.getByRole('button', { name: /Roll again/ })).toHaveCount(0);

	// Autosave moves the revision. The page loads the new catalog, so the next roll succeeds without a 409.
	await sheet.getByRole('tab', { name: 'Actions' }).click();
	await sheet.getByRole('button', { name: 'Remove Longsword' }).click();
	await expect(sheet.getByText('Saved', { exact: true })).toBeVisible();
	await sheet.getByRole('tab', { name: 'Rolls' }).click();
	await expect(sheet.getByRole('button', { name: /^Longsword attack/ })).toHaveCount(0);
	const afterSave = await roll('Strength check', [11]);
	expect(afterSave.total).toBe(11);

	// An unsaved edit blocks rolls. Bad damage dice keep the edit unsaved.
	const spells = sheet.getByRole('region', { name: 'Spells' });
	await sheet.getByRole('tab', { name: 'Actions' }).click();
	await spells.getByRole('button', { name: /^Fire bolt/ }).click();
	await spells.getByLabel('Damage').fill('1d7');
	await sheet.getByRole('tab', { name: 'Rolls' }).click();
	await expect(sheet.getByText('Rolls wait until the sheet is saved.')).toBeVisible();
	await expect(sheet.getByRole('button', { name: /^Strength check/ })).toBeDisabled();
	await sheet.getByRole('tab', { name: 'Actions' }).click();
	await spells.getByRole('button', { name: /^Fire bolt/ }).click();
	await spells.getByLabel('Damage').fill('2d10');
	await expect(sheet.getByText('Saved', { exact: true })).toBeVisible();
	await sheet.getByRole('tab', { name: 'Rolls' }).click();
	await expect(sheet.getByRole('button', { name: /^Strength check/ })).toBeEnabled();

	// Mixed Hit Dice heal once and spend the dice.
	await sheet.getByLabel(/^d8/).fill('1');
	await sheet.getByLabel(/^d10/).fill('1');
	const pendingRoll = Promise.withResolvers<void>();
	await sheet.route(
		(url) => url.search === '?/roll',
		async (route) => {
			await pendingRoll.promise;
			await route.fallback();
		},
		{ times: 1 }
	);
	const addAttack = sheet.getByRole('button', { name: 'Add attack' });
	const heal = await roll('Spend Hit Dice', [5, 7], async () => {
		try {
			await sheet.getByRole('button', { name: 'Spend Hit Dice' }).click();
			await expect(result(sheet)).toContainText('Rolling…');
			await sheet.getByRole('tab', { name: 'Actions' }).click();
			await expect(addAttack).toHaveCount(0);
		} finally {
			pendingRoll.resolve();
		}
		await expect(addAttack).toBeVisible();
		await sheet.getByRole('tab', { name: 'Rolls' }).click();
	});
	expect(heal.total).toBe(16);
	await expect(result(sheet)).toContainText('Healing per die: 7 + 9 = 16 HP.');
	await expect(result(sheet)).toContainText('Healed 10 HP, 10 to 20. Hit Dice left: none.');
	await expect(sheet.getByRole('button', { name: '20 / 20 hit points. Edit' })).toBeVisible();
	await expect(sheet.getByText('No Hit Dice remain.')).toBeVisible();

	const healLine = playerHistory.getByText('Healing per die: 7 + 9 = 16 HP.');
	await expect(healLine).toBeVisible();
	if (shots) {
		await expect(board.locator('.banner')).toBeHidden({ timeout: 15000 });
		for (const [size, viewport] of [
			['desktop', { width: 1400, height: 860 }],
			['phone', { width: 390, height: 800 }]
		] as const) {
			await sheet.setViewportSize(viewport);
			await board.setViewportSize(viewport);
			await result(sheet).scrollIntoViewIfNeeded();
			await sheet.screenshot({ path: `${shots}/healing-sheet-${size}.png` });
			await healLine.scrollIntoViewIfNeeded();
			await board.screenshot({ path: `${shots}/healing-board-${size}.png` });
		}
		await sheet.setViewportSize({ width: 1400, height: 860 });
	}

	// The DM still has the old pool. A stale spend refreshes it without another roll.
	await dmSheet.getByLabel(/^d8/).fill('1');
	await dmSheet.getByRole('button', { name: 'Spend Hit Dice' }).click();
	await expect(dmSheet.getByRole('alert')).toContainText('This sheet changed');
	await expect(dmSheet.getByText('No Hit Dice remain.')).toBeVisible();
	expect(dmFrames.at(-1)?.roll?.id).toBe(heal.id);

	// At 0 HP, death saves run until Dead.
	await sheet.getByRole('button', { name: /hit points\. Edit$/ }).click();
	await sheet.getByLabel('Current hit points', { exact: true }).fill('0');
	await sheet.keyboard.press('Escape');
	await expect(sheet.getByText('Saved', { exact: true })).toBeVisible();
	await expect(sheet.getByRole('button', { name: /^Death save/ })).toBeEnabled();
	await roll('Death save', [12]);
	await expect(result(sheet)).toContainText('Success. 1 success, 0 failures.');
	await roll('Death save', [1]);
	await expect(result(sheet)).toContainText('Failure. 1 success, 2 failures.');
	const dead = await roll('Death save', [5]);
	expect(dead.sheet_details!.health!.outcome).toBe('dead');
	await expect(sheet.getByRole('button', { name: /^Death save/ })).toBeDisabled();
	await expect(sheet.getByText('The character is dead.').first()).toBeVisible();
	await sheet.getByRole('button', { name: /hit points\. Edit$/ }).click();
	await expect(sheet.getByLabel('Death saves failed', { exact: true })).toHaveValue('3');
	await sheet.keyboard.press('Escape');

	// An unassigned sheet rolls privately: no room event and no campaign history.
	const before = dmFrames.length;
	const localId = await createSheet(playerContext, null, 'Wanderer');
	await sheet.goto(`/characters/${localId}#rolls`);
	await sheet.waitForLoadState('networkidle');
	await expect(sheet.getByText('This sheet has no campaign. Only you see its rolls.')).toBeVisible();
	await expect(sheet.getByRole('switch', { name: 'Private roll' })).toHaveCount(0);
	const local = await roll('Strength check', [14]);
	expect(local.id ?? '').toBe('');
	await sheet.waitForTimeout(500);
	expect(dmFrames.length).toBe(before);

	// Phone width: no horizontal scroll on the sheet or the board.
	for (const page of [sheet, board]) {
		await page.setViewportSize({ width: 390, height: 800 });
		await page.reload();
		await page.waitForLoadState('networkidle');
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	}
	await expect(board.getByRole('link', { name: /My sheet/ })).toBeVisible();
	await shoot(sheet, 'sheet-phone');
	await shoot(board, 'board-phone');

	await sheet.getByRole('button', { name: 'Character actions' }).click();
	await sheet.getByRole('menuitem', { name: 'Archive character' }).click();
	await expect(sheet.getByRole('tab', { name: 'Rolls' })).toHaveCount(0);
	await expect(sheet.getByRole('tab', { name: 'Core', selected: true })).toBeVisible();

	await playerContext.close();
	await dmContext.close();
});
