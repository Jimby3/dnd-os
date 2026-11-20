import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test, expect, type Browser, type BrowserContext, type Page } from '@playwright/test';

// Task 365: roll from the character sheet at the table. The server builds each roll from the saved sheet.
const email = `task365-dm-${randomUUID()}@example.invalid`;
const playerEmail = `task365-player-${randomUUID()}@example.invalid`;
const watcherEmail = `task365-watcher-${randomUUID()}@example.invalid`;
const emails = `'${email}','${playerEmail}','${watcherEmail}'`;
const password = 'Task365-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
const api = process.env.DNDOS_API_URL ?? 'http://127.0.0.1:13512';
// Set TASK365_SHOTS to a folder to save review screenshots.
const shots = process.env.TASK365_SHOTS;

type Roll = {
	id: string;
	total: number;
	dice: number[];
	mode?: string;
	hidden?: boolean;
	sheet_details?: {
		label: string;
		modifiers: { label: string; value: number }[];
		health?: { outcome?: string };
	};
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

function createOwner(address: string, name: string, campaign: string) {
	const output = composeExec(
		['backend', '/backend', 'create-owner', '--email', address, '--name', name, '--campaign', campaign],
		`${password}\n`
	);
	return output.match(/\(([0-9a-f-]{36})\)\s*$/m)![1];
}

test.afterAll(() => {
	const who = `(SELECT id FROM accounts WHERE email IN (${emails}))`;
	sql(`DELETE FROM character_sheets WHERE owner_account_id IN ${who};
		DELETE FROM campaigns WHERE owner_account_id IN ${who};
		DELETE FROM accounts WHERE email IN (${emails});`);
});

async function login(page: Page, address: string) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(address);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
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

const isRollPost = (url: URL) => /^\/api\/characters\/[^/]+\/rolls$/.test(url.pathname);

// Rolls from the Character panel. Fixed faces replace the physics result in the browser request.
async function panelRoller(page: Page) {
	let fixed: number[] | null = null;
	await page.route(isRollPost, async (route) => {
		if (route.request().method() !== 'POST' || !fixed) return route.fallback();
		const request = JSON.parse(route.request().postData()!);
		request.faces = fixed;
		delete request.throws;
		fixed = null;
		await route.fallback({ postData: JSON.stringify(request) });
	});
	return async (click: () => Promise<void>, faces?: number[], status = 200) => {
		fixed = faces ?? null;
		const response = page.waitForResponse(
			(r) => isRollPost(new URL(r.url())) && r.request().method() === 'POST'
		);
		await click();
		const answer = await response;
		const body = await answer.json();
		expect(answer.status(), JSON.stringify(body)).toBe(status);
		return body.roll as Roll;
	};
}

const panel = (page: Page) => page.locator('#panel-character');
const rollButton = (page: Page, name: string) =>
	panel(page).getByRole('button', { name: new RegExp(`^${name}`) });
const view = (page: Page, name: 'Checks' | 'Actions' | 'Health') =>
	panel(page).locator('label').filter({ hasText: name }).click();

async function openCharacter(page: Page) {
	await page.locator('#open-character').click();
	await expect(panel(page).getByRole('link', { name: /Open sheet/ })).toBeVisible();
}

async function openHistory(page: Page) {
	await page.getByRole('button', { name: 'Dice', exact: true }).click();
	await page.getByRole('button', { name: 'Roll history' }).click();
	return page.locator('#dice-history');
}

async function newContext(browser: Browser) {
	return browser.newContext({ extraHTTPHeaders: forwardedHeaders, viewport: { width: 1400, height: 860 } });
}

const token = async (context: BrowserContext) =>
	(await context.cookies()).find((cookie) => cookie.name === 'session')!.value;

async function createSheet(context: BrowserContext, campaignId: string, name: string) {
	const response = await context.request.post(`${api}/api/characters`, {
		headers: { Authorization: `Bearer ${await token(context)}` },
		data: {
			rules_version: 2024,
			campaign_id: campaignId,
			data: {
				version: 1,
				name,
				level: 1,
				classes: 'Rogue',
				armor_class: 14,
				abilities: {
					strength: 10,
					dexterity: 16,
					constitution: 14,
					intelligence: 10,
					wisdom: 12,
					charisma: 8
				},
				save_proficiencies: { dexterity: true },
				skill_proficiencies: { stealth: 1, sleight_of_hand: 1, perception: 2 },
				hit_point_maximum: 20,
				hit_points: 10,
				hit_dice: '1d8 + 1d10',
				attacks: [{ name: 'Longsword', dice: '1d8+3', modifier: 5 }],
				spells: [{ name: 'Fire bolt', dice: '2d10', modifier: 4 }],
				equipment: [{ name: 'Dagger', dice: '1d4' }]
			}
		}
	});
	expect(response.ok(), await response.text()).toBe(true);
	return (await response.json()).id as string;
}

async function setHitPoints(context: BrowserContext, sheetId: string, hp: number) {
	const headers = { Authorization: `Bearer ${await token(context)}` };
	const sheet = await (await context.request.get(`${api}/api/characters/${sheetId}`, { headers })).json();
	const response = await context.request.put(`${api}/api/characters/${sheetId}`, {
		headers,
		data: {
			revision: sheet.revision,
			rules_version: sheet.rules_version,
			data: { ...sheet.data, hit_points: hp }
		}
	});
	expect(response.ok(), await response.text()).toBe(true);
}

async function setDicePermission(context: BrowserContext, campaignId: string, allowed: boolean) {
	const response = await context.request.put(`${api}/api/campaigns/${campaignId}/permissions`, {
		headers: { Authorization: `Bearer ${await token(context)}` },
		data: { defaults: { 'dice.roll': allowed }, overrides: {} }
	});
	expect(response.ok(), await response.text()).toBe(true);
}

test('players and DMs roll from the Character panel at the table', async ({ browser }) => {
	test.setTimeout(300000);
	const campaignId = createOwner(email, 'Task 365 DM', 'Task 365 rolls');
	createOwner(playerEmail, 'Pip', 'Player seed campaign');
	createOwner(watcherEmail, 'Wren', 'Watcher seed campaign');
	sql(`INSERT INTO campaign_memberships(campaign_id,account_id,role)
		SELECT '${campaignId}', id, 'player' FROM accounts WHERE email IN ('${playerEmail}','${watcherEmail}');`);
	const dmContext = await newContext(browser);
	const playerContext = await newContext(browser);
	const watcherContext = await newContext(browser);
	const dm = await dmContext.newPage();
	const board = await playerContext.newPage();
	const watcher = await watcherContext.newPage();
	await login(dm, email);
	await login(board, playerEmail);
	await login(watcher, watcherEmail);
	const sheetId = await createSheet(playerContext, campaignId, 'Mira');
	await createSheet(dmContext, campaignId, 'Bandit');

	const dmFrames = diceFrames(dm);
	const playerFrames = diceFrames(board);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await board.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeAttached();
	await expect(board.getByText('Connected')).toBeAttached();
	const roll = await panelRoller(board);
	const dmRoll = await panelRoller(dm);

	// 1. One real physics roll from the panel. Both boards get the same labelled roll and banner.
	await board.keyboard.press('s');
	await expect(panel(board).locator('.who .name')).toHaveText('Mira');
	await expect(panel(board)).toContainText('Lv 1 Rogue');
	await expect(panel(board)).toContainText('HP 10 / 20');
	await expect(panel(board)).toContainText('Sleight of Hand');
	await expect(panel(board)).not.toContainText('sleight_of_hand');
	const stealth = await roll(() => rollButton(board, 'Stealth').click());
	expect(stealth.dice).toHaveLength(1);
	expect(stealth.total).toBe(stealth.dice[0] + 5);
	await expect.poll(() => dmFrames.at(-1)?.roll?.id).toBe(stealth.id);
	expect(dmFrames.at(-1)!.roll!.sheet_details!.label).toBe('Stealth');
	for (const page of [board, dm]) {
		const banner = page.locator('.banner');
		await expect(banner).toContainText('Stealth · Mira', { timeout: 20000 });
		await expect(banner).toContainText('+3 Dexterity');
		await expect(banner).toContainText('+2 Proficiency');
		await expect(banner).toContainText(String(stealth.total));
	}

	// 2. Advantage by toggle, then by Shift-click. The toggle returns to Normal.
	await panel(board).getByText('Advantage', { exact: true }).click();
	const save = await roll(() => rollButton(board, 'Dexterity save').click(), [4, 15]);
	expect(save.mode).toBe('adv');
	expect(save.total).toBe(20);
	await expect.poll(() => playerFrames.at(-1)?.roll?.dice).toEqual([4, 15]);
	await expect(panel(board).getByRole('radio', { name: 'Normal' })).toBeChecked();
	const shifted = await roll(
		() => rollButton(board, 'Strength check').click({ modifiers: ['Shift'] }),
		[3, 18]
	);
	expect(shifted.mode).toBe('adv');
	expect(shifted.total).toBe(18);
	const alted = await roll(() => rollButton(board, 'Strength check').click({ modifiers: ['Alt'] }), [3, 18]);
	expect(alted.mode).toBe('dis');
	expect(alted.total).toBe(3);

	// 3. Attack, then damage, from the Actions view.
	await view(board, 'Actions');
	const attack = await roll(() => rollButton(board, 'Longsword attack').click(), [13]);
	expect(attack.total).toBe(18);
	const damage = await roll(() => rollButton(board, 'Longsword damage').click(), [6]);
	expect(damage.total).toBe(9);
	await expect(board.locator('.banner')).toContainText('+3 Bonus', { timeout: 20000 });
	await expect(rollButton(board, 'Fire bolt roll')).toContainText('2d10');

	// 4. The DM picks a sheet and rolls privately. The player gets only the secret note.
	await openCharacter(dm);
	await dm.getByLabel('Rolling for').selectOption({ label: 'Mira' });
	await expect(panel(dm).locator('.who .name')).toHaveText('Mira');
	await panel(dm).getByRole('switch', { name: 'Private roll' }).click();
	const secret = await dmRoll(() => rollButton(dm, 'Wisdom check').click(), [12]);
	expect(secret.hidden).toBe(true);
	await expect.poll(() => dmFrames.at(-1)?.roll?.id).toBe(secret.id);
	await expect.poll(() => playerFrames.at(-1)?.type).toBe('dice.secret');
	expect(playerFrames.at(-1)!.roll).toBeUndefined();
	await expect(board.getByText('Task 365 DM rolled in secret.')).toBeVisible();
	await panel(dm).getByRole('switch', { name: 'Private roll' }).click();

	// 5. Hit Dice heal, and the header HP updates.
	await view(board, 'Health');
	await panel(board).getByRole('button', { name: 'Increase d8 Hit Dice to spend' }).click();
	await panel(board).getByRole('button', { name: 'Increase d10 Hit Dice to spend' }).click();
	const heal = await roll(() => panel(board).getByRole('button', { name: 'Spend Hit Dice' }).click(), [5, 7]);
	expect(heal.total).toBe(16);
	await expect(board.locator('.banner')).toContainText('Healed 10 HP, 10 to 20. Hit Dice left: none.', {
		timeout: 20000
	});
	await expect(panel(board)).toContainText('HP 20 / 20');
	await expect(panel(board)).toContainText('No Hit Dice remain.');
	const history = await openHistory(board);
	await expect(history.getByText('Healing per die: 7 + 9 = 16 HP.')).toBeVisible();
	await board.keyboard.press('Escape');

	// A 409: the DM panel still has the old revision. The roll fails with a toast and the panel reloads.
	await dmRoll(() => rollButton(dm, 'Wisdom check').click(), [12], 409);
	await expect(dm.getByText('The sheet changed. Try again.')).toBeVisible();
	await expect(panel(dm)).toContainText('HP 20 / 20');
	await dmRoll(() => rollButton(dm, 'Wisdom check').click(), [12]);

	// A death save at 0 HP shows its outcome.
	await setHitPoints(playerContext, sheetId, 0);
	await board.locator('#open-character').click();
	await openCharacter(board);
	await view(board, 'Health');
	await roll(() => panel(board).getByRole('button', { name: 'Roll death save' }).click(), [12]);
	await expect(board.locator('.banner')).toContainText('Success. 1 success, 0 failures.', { timeout: 20000 });

	// 6. The DM denies dice for players. The player's click shows a toast.
	await setDicePermission(dmContext, campaignId, false);
	await view(board, 'Checks');
	await roll(() => rollButton(board, 'Stealth').click(), [10], 403);
	await expect(board.getByText('You cannot roll right now.')).toBeVisible();
	await setDicePermission(dmContext, campaignId, true);

	// 7. A player with no assigned sheet has no Character button, and S opens nothing.
	await watcher.goto(`/campaigns/${campaignId}/table`);
	await expect(watcher.getByText('Connected')).toBeAttached();
	await expect(watcher.locator('#open-chat')).toBeVisible();
	await expect(watcher.locator('#open-character')).toHaveCount(0);
	await watcher.keyboard.press('s');
	await expect(watcher.locator('#panel-character')).toHaveCount(0);

	// 8. Phone: the bottom bar opens the panel as a sheet. No horizontal scroll.
	await board.setViewportSize({ width: 390, height: 800 });
	await board.reload();
	await expect(board.getByText('Connected')).toBeAttached();
	await board.locator('#bar-character').click();
	await expect(panel(board).locator('.who .name')).toHaveText('Mira');
	expect(await board.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	await board.locator('#bar-character').click();
	await expect(panel(board)).toHaveCount(0);

	// Review screenshots: each view and a result banner, at desktop and phone size.
	if (shots) {
		await setHitPoints(playerContext, sheetId, 12);
		for (const [size, viewport] of [
			['desktop', { width: 1400, height: 860 }],
			['phone', { width: 390, height: 800 }]
		] as const) {
			await board.setViewportSize(viewport);
			await board.reload();
			await expect(board.getByText('Connected')).toBeAttached();
			await expect(board.locator('.banner')).toBeHidden({ timeout: 15000 });
			await board.locator(size === 'phone' ? '#bar-character' : '#open-character').click();
			await expect(panel(board).locator('.who .name')).toHaveText('Mira');
			for (const name of ['Checks', 'Actions', 'Health'] as const) {
				await view(board, name);
				await board.screenshot({
					path: `${shots}/${name.toLowerCase()}-${size}.png`,
					animations: 'disabled'
				});
			}
			await view(board, 'Checks');
			await roll(() => rollButton(board, 'Sleight of Hand').click(), [14]);
			await expect(board.locator('.banner')).toContainText('Sleight of Hand', { timeout: 20000 });
			await board.screenshot({ path: `${shots}/banner-${size}.png`, animations: 'disabled' });
		}
	}

	await watcherContext.close();
	await playerContext.close();
	await dmContext.close();
});
