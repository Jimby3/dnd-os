import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { expect, test, type Page } from '@playwright/test';
import { openPanel, mapURL } from './panels';

const suffix = randomUUID();
const dmEmail = `task463-dm-${suffix}@example.invalid`;
const playerEmail = `task463-player-${suffix}@example.invalid`;
const password = `Task463-${randomUUID()}!`;
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
let campaignId = '';

test.afterAll(() => {
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	execFileSync(
		'docker',
		[
			'compose',
			'-p',
			project,
			'exec',
			'-T',
			'db',
			'sh',
			'-c',
			'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
		],
		{
			input: `DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${dmEmail}','${playerEmail}');\n`
		}
	);
});

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL('**/');
}

async function joinPlayer(page: Page, invite: string, email: string, name: string) {
	await page.goto(invite);
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Email', { exact: true }).first().fill(email);
	await page.getByLabel('Display name').fill(name);
	await page.getByLabel('Password', { exact: true }).first().fill(password);
	await page.getByRole('button', { name: 'Create account and join' }).click();
	await page.waitForURL('**/');
}

test('player WebSocket frames hold no walls, fog shapes, or dark props', async ({ browser }) => {
	test.setTimeout(240000);
	const project = process.env.DNDOS_COMPOSE_PROJECT!;
	const output = execFileSync(
		'docker',
		[
			'compose',
			'-p',
			project,
			'exec',
			'-T',
			'backend',
			'/backend',
			'create-owner',
			'--email',
			dmEmail,
			'--name',
			'Task 463 DM',
			'--campaign',
			'Task 463 player view'
		],
		{ input: `${password}\n`, encoding: 'utf8' }
	);
	campaignId = output.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);
	const dmContext = await browser.newContext();
	const dm = await dmContext.newPage();
	await dm.setExtraHTTPHeaders(forwardedHeaders);
	await login(dm, dmEmail);
	await dm.goto(`/campaigns/${campaignId}`);
	const inviteFor = async () => {
		await dm.getByLabel('Invite role').selectOption('player');
		await dm.getByRole('button', { name: 'Create invite' }).click();
		const invite = await dm.getByLabel('Invite link').inputValue();
		expect(invite).toBeTruthy();
		return invite;
	};
	const player = await browser.newPage();
	await player.setExtraHTTPHeaders(forwardedHeaders);
	await joinPlayer(player, await inviteFor(), playerEmail, 'Task 463 Player');

	const frames: any[] = [];
	player.on('websocket', (ws) => ws.on('framereceived', (f) => frames.push(JSON.parse(String(f.payload)))));
	const dmSocket = dm.waitForEvent('websocket');
	await Promise.all([
		dm.goto(`/campaigns/${campaignId}/table`),
		player.goto(`/campaigns/${campaignId}/table`)
	]);
	const wsURL = (await dmSocket).url();
	await expect(dm.getByText('Connected')).toBeVisible();
	await expect(player.getByLabel('Visible tokens')).toBeVisible();

	await openPanel(dm, 'Map');
	await (await mapURL(dm)).fill('/maps/ashen-keep.svg');
	await dm.getByLabel('Grid size').fill('70');
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await expect(dm.getByText('Map rendered')).toBeAttached();
	await openPanel(dm, 'Tokens');
	await dm.getByLabel('Name (optional)').fill('Warden');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await dm.getByRole('button', { name: 'Fit map' }).click();
	const box = await dm.locator('canvas:not(.dice-canvas)').boundingBox();
	expect(box).toBeTruthy();
	const scale = Math.min(box!.width / 1400, box!.height / 900) * 0.96;
	const originX = box!.x + (box!.width - 1400 * scale) / 2;
	const originY = box!.y + (box!.height - 900 * scale) / 2;
	await dm.mouse.click(originX + 735 * scale, originY + 455 * scale);
	await dm.getByRole('button', { name: 'Edit Warden' }).click();
	await expect(dm.getByLabel('Owner')).toBeVisible();
	await dm.getByLabel('Owner').selectOption({ label: 'Task 463 Player' });
	await dm.getByLabel('Vision radius (squares)').fill('2');
	await dm.getByLabel('Vision radius (squares)').dispatchEvent('change');
	await expect(player.getByLabel('Visible tokens').getByText(/Warden at/)).toBeVisible();

	await openPanel(dm, 'Asset library');
	const propName = `Task 463 prop ${suffix}`;
	await dm.getByLabel('Name', { exact: true }).fill(propName);
	await dm.locator('section[aria-label="Asset library"] select').last().selectOption('prop');
	const png = Buffer.from(
		'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/pXcAAAAASUVORK5CYII=',
		'base64'
	);
	await dm
		.locator('input[type=file]')
		.setInputFiles({ name: 'prop.png', mimeType: 'image/png', buffer: png });
	await dm.getByRole('button', { name: 'Upload' }).click();
	await expect(dm.locator('.asset').filter({ hasText: propName })).toBeVisible();
	const asset = await dm.evaluate(
		async ([campaign, name]) => {
			const res = await fetch(`/api/campaigns/${campaign}/assets?kind=prop`);
			const body = await res.json();
			return body.assets.find((a: { name: string }) => a.name === name) as {
				id: string;
				image_url: string;
			};
		},
		[campaignId, propName]
	);
	expect(asset?.id).toBeTruthy();
	expect(asset?.image_url).toBeTruthy();

	const messages = [
		{ type: 'wall.add', payload: { id: 't463-wall', x1: 1300, y1: 0, x2: 1300, y2: 900 } },
		{
			type: 'fog.add',
			payload: {
				id: 't463-hide',
				mode: 'hide',
				shape: 'rect',
				points: [
					[0, 0],
					[300, 300]
				]
			}
		},
		{
			type: 'fog.add',
			payload: {
				id: 't463-reveal',
				mode: 'reveal',
				shape: 'rect',
				points: [
					[1000, 600],
					[1200, 800]
				]
			}
		},
		{
			type: 'asset.add',
			payload: {
				id: 't463-near',
				asset_id: asset.id,
				kind: 'prop',
				image: asset.image_url,
				x: 805,
				y: 455,
				size: 1
			}
		},
		{
			type: 'asset.add',
			payload: {
				id: 't463-far',
				asset_id: asset.id,
				kind: 'prop',
				image: asset.image_url,
				x: 105,
				y: 105,
				size: 1
			}
		}
	];
	await dm.evaluate(
		async ([url, list]) => {
			const ws = new WebSocket(url as string);
			await new Promise((resolve) => ws.addEventListener('open', resolve));
			for (const m of list as object[]) ws.send(JSON.stringify(m));
			await new Promise((resolve) => setTimeout(resolve, 1000));
			ws.close();
		},
		[wsURL, messages] as const
	);

	await expect
		.poll(() =>
			frames.some(
				(f) => f.type === 'event' && f.change?.type === 'view.set' && f.change.payload?.assets?.['t463-near']
			)
		)
		.toBe(true);

	await player.reload();
	await expect.poll(() => frames.filter((f) => f.type === 'snapshot').length).toBeGreaterThanOrEqual(2);
	const snapshots = frames.filter((f) => f.type === 'snapshot');
	expect(snapshots.at(-1).state.assets['t463-near']).toBeTruthy();

	for (const f of frames) {
		if (f.type === 'event') {
			expect(f.change?.type ?? '').not.toMatch(/^(wall|fog|asset)\./);
		}
		const view =
			f.type === 'snapshot'
				? f.state
				: f.type === 'event' && f.change?.type === 'view.set'
					? f.change.payload
					: undefined;
		if (!view) continue;
		expect(view.walls ?? []).toHaveLength(0);
		expect(view.fog ?? []).toHaveLength(0);
		expect(view.assets?.['t463-far']).toBeUndefined();
	}

	await player.setViewportSize({ width: 1400, height: 860 });
	await player.getByRole('button', { name: 'Fit map' }).click();
	await player.screenshot({ path: 'test-results/task463-player.png' });

	await dmContext.close();
	await player.context().close();
});
