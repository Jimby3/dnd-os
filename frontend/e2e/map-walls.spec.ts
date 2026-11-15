import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { expect, test, type Page } from '@playwright/test';
import { openPanel } from './panels';

// Task 382: a .dd2vtt upload brings its walls, and walls fog each room for players.
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const appURL = new URL(process.env.DNDOS_BASE_URL ?? 'http://127.0.0.1:3310');
const wsBase =
	process.env.DNDOS_WS_URL ?? `${appURL.protocol === 'https:' ? 'wss:' : 'ws:'}//${appURL.hostname}:3311/ws`;
const password = 'Task382-test-password';
const suffix = randomUUID();
const dmEmail = `task382-dm-${suffix}@example.invalid`;
const playerEmail = `task382-player-${suffix}@example.invalid`;

function docker(args: string[], input?: string) {
	return execFileSync('docker', ['compose', '-p', project, ...args], { input, encoding: 'utf8' });
}
function sql(input: string) {
	return docker(
		['exec', '-T', 'db', 'sh', '-c', 'psql -At -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		input
	);
}
function createOwner(email: string) {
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
			'Task 382'
		],
		`${password}\n`
	);
	return output.match(/campaign .+ \(([0-9a-f-]{36})\)/)![1];
}
async function login(page: Page, email: string) {
	await page.goto('/login', { waitUntil: 'networkidle' });
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/');
}
// Opens a socket as the page's account, sends the messages after the snapshot, then returns the next snapshot.
function socket(page: Page, campaign: string, messages: unknown[]) {
	return page.evaluate(
		({ campaign, messages, wsBase }) => {
			const url = new URL(wsBase);
			url.searchParams.set('campaign', campaign);
			return new Promise<{ walls: unknown[]; visibility?: { x: number; y: number }[] }>((resolve, reject) => {
				const ws = new WebSocket(url);
				let sent = false;
				ws.onmessage = (event) => {
					const data = JSON.parse(event.data);
					if (data.type !== 'snapshot') return;
					if (sent) {
						ws.close();
						resolve(data.state);
						return;
					}
					sent = true;
					for (const m of messages) ws.send(JSON.stringify(m));
					ws.send(JSON.stringify({ type: 'sync', payload: {} }));
				};
				ws.onerror = () => reject(new Error('WebSocket failed'));
			});
		},
		{ campaign, messages, wsBase }
	);
}

test.afterAll(() => {
	sql(
		`DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');`
	);
});

test('a .dd2vtt map loads its walls and a player sees only their own room', async ({ browser }) => {
	test.setTimeout(120000);
	const campaign = createOwner(dmEmail);
	createOwner(playerEmail);
	const player = sql(`SELECT id FROM accounts WHERE email='${playerEmail}';`).trim();
	sql(
		`INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES ('${campaign}','${player}','player');`
	);
	const headers = { 'x-forwarded-proto': appURL.protocol.slice(0, -1), 'x-forwarded-host': appURL.host };
	const [dmContext, playerContext] = await Promise.all([
		browser.newContext({ extraHTTPHeaders: headers }),
		browser.newContext({ extraHTTPHeaders: headers })
	]);
	const dm = await dmContext.newPage();
	const pl = await playerContext.newPage();
	await login(dm, dmEmail);
	await login(pl, playerEmail);
	await dm.goto(`/campaigns/${campaign}/table`);
	await pl.goto(`/campaigns/${campaign}/table`);
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(pl.getByText('Connected')).toBeVisible();

	// Two 4x4 rooms of 50 px squares: an outer box and a wall at x = 4 squares.
	const image = await dm.evaluate(() => {
		const canvas = document.createElement('canvas');
		canvas.width = 400;
		canvas.height = 200;
		return canvas.toDataURL('image/png').split(',')[1];
	});
	const p = (x: number, y: number) => ({ x, y });
	const file = {
		format: 0.3,
		resolution: { map_origin: p(0, 0), map_size: p(8, 4), pixels_per_grid: 50 },
		line_of_sight: [
			[p(0, 0), p(8, 0), p(8, 4), p(0, 4), p(0, 0)],
			[p(4, 0), p(4, 4)]
		],
		portals: [],
		image
	};
	await openPanel(dm, 'Map');
	await dm.getByLabel('Map image file').setInputFiles({
		name: 'two-rooms.dd2vtt',
		mimeType: 'application/octet-stream',
		buffer: Buffer.from(JSON.stringify(file))
	});
	const tile = dm.getByRole('button', { name: 'Choose two-rooms' });
	await expect(tile).toContainText('5 walls');
	await expect(tile).toHaveAttribute('aria-pressed', 'true');
	await expect(dm.getByLabel('Grid size')).toHaveValue('50');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map set with 5 walls')).toBeVisible();

	const state = await socket(dm, campaign, [
		{
			type: 'token.add',
			payload: { id: 'scout', name: 'Scout', x: 75, y: 75, ownerAccountId: player, visionRadius: 10 }
		},
		{ type: 'token.add', payload: { id: 'lurker', name: 'Lurker', x: 325, y: 125 } }
	]);
	expect(state.walls).toHaveLength(5);
	await expect(pl.getByLabel('Visible tokens').getByText(/Scout at/)).toBeAttached();
	await expect(pl.getByLabel('Visible tokens').getByText(/Lurker at/)).toHaveCount(0);
	// The player sees cells of room A only. Vision cells are 20 px, so room B starts at cell 10.
	const view = await socket(pl, campaign, []);
	expect(view.walls).toHaveLength(0);
	expect(view.visibility!.length).toBeGreaterThan(0);
	expect(Math.max(...view.visibility!.map((c) => c.x))).toBeLessThan(10);

	// Builtin maps carry walls from changeset 013. The tile menu loads a map without them.
	await dm.getByRole('button', { name: "Choose Lich's Tomb" }).click();
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await dm.getByRole('button', { name: 'Change map' }).click();
	await expect(dm.getByText('Map set with 173 walls')).toBeVisible();
	expect((await socket(dm, campaign, [])).walls).toHaveLength(173);
	await dm.getByRole('button', { name: 'More for Roadside Inn' }).click();
	await dm.getByRole('menuitem', { name: 'Load without walls' }).click();
	await dm.getByRole('button', { name: 'Change map' }).click();
	await expect(dm.getByText('Map set', { exact: true })).toBeVisible();
	expect((await socket(dm, campaign, [])).walls).toHaveLength(0);
	await dmContext.close();
	await playerContext.close();
});
