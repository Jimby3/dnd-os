import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { deflateSync } from 'node:zlib';
import { test, expect, type Page } from '@playwright/test';

const email = `task395-${randomUUID()}@example.invalid`;
const playerEmail = `task395-player-${randomUUID()}@example.invalid`;
const password = 'Task395-Test-Password-1!';
const project = process.env.DNDOS_COMPOSE_PROJECT!;
const composeArgs = process.env.COMPOSE_FILE ? ['-f', process.env.COMPOSE_FILE] : [];
const testOrigin = new URL(process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com');
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};
const wsBase =
	testOrigin.protocol === 'https:'
		? `wss://${testOrigin.host}/ws`
		: (process.env.DNDOS_WS_URL ?? `ws://${testOrigin.hostname}:3311/ws`);
let campaignId = '';

type Snapshot = {
	map: { grid: number; gridOffsetX?: number; gridOffsetY?: number } | null;
	fog: { id: string }[];
};
// Opens a socket as the page's account. Sends the messages after the first snapshot. Returns the next snapshot.
function socket(page: Page, messages: unknown[] = []) {
	return page.evaluate(
		({ campaign, messages, wsBase }) => {
			const url = new URL(wsBase);
			url.searchParams.set('campaign', campaign);
			return new Promise<Snapshot>((resolve, reject) => {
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
		{ campaign: campaignId, messages, wsBase }
	);
}

function compose(service: string, args: string[], input: string) {
	return execFileSync('docker', ['compose', ...composeArgs, '-p', project, 'exec', '-T', service, ...args], {
		input,
		encoding: 'utf8'
	});
}

// Builds a width x height PNG of a printed 40 px grid, so the preview has cells to align.
function gridPng(width: number, height: number) {
	const crcTable = Array.from({ length: 256 }, (_, n) => {
		let c = n;
		for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
		return c >>> 0;
	});
	const crc = (buf: Buffer) => {
		let c = 0xffffffff;
		for (const byte of buf) c = crcTable[(c ^ byte) & 0xff] ^ (c >>> 8);
		return (c ^ 0xffffffff) >>> 0;
	};
	const chunk = (type: string, data: Buffer) => {
		const body = Buffer.concat([Buffer.from(type), data]);
		const head = Buffer.alloc(4);
		head.writeUInt32BE(data.length);
		const tail = Buffer.alloc(4);
		tail.writeUInt32BE(crc(body));
		return Buffer.concat([head, body, tail]);
	};
	const header = Buffer.alloc(13);
	header.writeUInt32BE(width, 0);
	header.writeUInt32BE(height, 4);
	header[8] = 8;
	header[9] = 2;
	const rows = Buffer.alloc((width * 3 + 1) * height);
	for (let y = 0; y < height; y++) {
		for (let x = 0; x < width; x++) {
			const line = (x - 15) % 40 === 0 || (y - 10) % 40 === 0;
			const at = y * (width * 3 + 1) + 1 + x * 3;
			rows.fill(line ? 230 : 70, at, at + 3);
		}
	}
	return Buffer.concat([
		Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
		chunk('IHDR', header),
		chunk('IDAT', deflateSync(rows)),
		chunk('IEND', Buffer.alloc(0))
	]);
}

test.afterAll(() => {
	compose(
		'db',
		['sh', '-c', 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
		`DELETE FROM campaigns WHERE owner_account_id IN (SELECT id FROM accounts WHERE email IN ('${email}','${playerEmail}'));\nDELETE FROM accounts WHERE email IN ('${email}','${playerEmail}');\n`
	);
});

test('scenes keep their own tokens, and the DM uploads and aligns a map', async ({ browser }) => {
	test.setTimeout(90000);
	const created = compose(
		'backend',
		['/backend', 'create-owner', '--email', email, '--name', 'Task 395 DM', '--campaign', 'Task 395 scenes'],
		`${password}\n`
	);
	campaignId = created.match(/\(([0-9a-f-]{36})\)\s*$/m)?.[1] ?? '';
	expect(campaignId).toMatch(/^[0-9a-f-]{36}$/);

	const dm = await (await browser.newContext({ extraHTTPHeaders: forwardedHeaders })).newPage();
	await dm.goto('/login');
	await dm.waitForLoadState('networkidle');
	await dm.getByLabel('Email').fill(email);
	await dm.getByLabel('Password', { exact: true }).fill(password);
	await dm.getByRole('button', { name: 'Log in' }).click();
	await dm.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
	await dm.goto(`/campaigns/${campaignId}`);
	await dm.getByLabel('Invite role').selectOption('player');
	await dm.getByRole('button', { name: 'Create invite' }).click();
	const invite = await dm.getByLabel('Invite link').inputValue();
	const player = await (await browser.newContext({ extraHTTPHeaders: forwardedHeaders })).newPage();
	await player.goto(invite);
	await player.waitForLoadState('networkidle');
	await player.getByLabel('Email', { exact: true }).first().fill(playerEmail);
	await player.getByLabel('Display name').fill('Task 395 player');
	await player.getByLabel('Password', { exact: true }).first().fill(password);
	await player.getByRole('button', { name: 'Create account and join' }).click();
	await player
		.waitForURL((url) => url.pathname === '/', { timeout: 10000 })
		.catch(async (e) => {
			console.log('PLAYER', player.url(), await player.locator('body').innerText());
			throw e;
		});
	await player.goto(`/campaigns/${campaignId}/table`);
	await dm.goto(`/campaigns/${campaignId}/table`);
	await expect(dm.getByText('Connected')).toBeVisible({ timeout: 15000 });

	// Scene 1 holds a token. Scene 2 starts blank. The player follows each switch.
	await dm.getByRole('button', { name: 'Tokens', exact: true }).click();
	await dm.getByLabel('Name (optional)').fill('Hero');
	await dm.getByRole('list', { name: 'Token presets' }).getByRole('button', { name: 'Fighter' }).click();
	await expect(dm.getByRole('button', { name: 'Hero', exact: true })).toBeVisible();
	await dm.getByRole('button', { name: 'Scenes', exact: true }).click();
	const scenes = dm.getByRole('region', { name: 'Scenes' });
	await scenes.getByLabel('New scene name').fill('Cellar');
	await scenes.getByRole('button', { name: 'New scene' }).click();
	await expect(scenes.getByRole('button', { name: /Cellar/ })).toBeDisabled();
	await expect(player.getByLabel('Visible tokens')).not.toContainText('Hero');
	await scenes.getByRole('button', { name: /Current table/ }).click();
	await expect(player.getByLabel('Visible tokens')).toContainText('Hero', { timeout: 15000 });
	for (const [width, height] of [
		[1400, 860],
		[390, 800]
	]) {
		await dm.setViewportSize({ width, height });
		await dm.screenshot({ path: test.info().outputPath(`scenes-drawer-${width}.png`) });
		const current = scenes.getByRole('button', { name: /Current table/ });
		await current.scrollIntoViewIfNeeded();
		await expect(current).toBeInViewport();
	}
	await dm.setViewportSize({ width: 1400, height: 860 });

	// Upload a map, align the grid, apply it.
	await dm.getByRole('button', { name: 'Map', exact: true }).click();
	await dm
		.locator('input[type=file][accept*="image"]')
		.first()
		.setInputFiles({
			name: 'cellar-map.png',
			mimeType: 'image/png',
			buffer: gridPng(840, 560)
		});
	const dialog = dm.getByRole('dialog', { name: 'Align grid' });
	await expect(dialog).toBeVisible({ timeout: 15000 });
	await dialog.getByLabel('Spacing (px)').fill('40');
	await dialog.getByLabel('Offset X (px)').fill('15');
	await dialog.getByLabel('Offset Y (px)').fill('10');
	for (const [width, height] of [
		[1400, 860],
		[390, 800]
	]) {
		await dm.setViewportSize({ width, height });
		await dm.screenshot({ path: test.info().outputPath(`align-dialog-${width}.png`) });
	}
	await dm.setViewportSize({ width: 1400, height: 860 });
	await dialog.getByRole('button', { name: /Apply|Use/ }).click();
	await expect(dialog).toBeHidden();
	await dm.getByRole('button', { name: 'Apply map' }).click();
	await dm
		.getByRole('alertdialog', { name: 'Confirm map change' })
		.getByRole('button', { name: 'Change map' })
		.click();
	await expect(dm.getByText('Map set')).toBeVisible();
	await dm.getByRole('button', { name: 'Align grid' }).first().click();
	await expect(dialog.getByLabel('Spacing (px)')).toHaveValue('40');
	await expect(dialog.getByLabel('Offset X (px)')).toHaveValue('15');
	await expect(dialog.getByLabel('Offset Y (px)')).toHaveValue('10');
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();

	// The player receives the applied grid.
	const applied = await socket(player);
	expect(applied.map).toMatchObject({ grid: 40, gridOffsetX: 15, gridOffsetY: 10 });

	// Fog stays with its scene across a switch and back. A second DM tab follows each switch.
	const fogged = await socket(dm, [
		{
			type: 'fog.add',
			payload: {
				id: 'scene-fog',
				mode: 'reveal',
				shape: 'rect',
				points: [
					[40, 40],
					[200, 160]
				]
			}
		}
	]);
	expect(fogged.fog.map((f) => f.id)).toEqual(['scene-fog']);
	const dm2 = await dm.context().newPage();
	await dm2.goto(`/campaigns/${campaignId}/table`);
	await expect(dm2.getByText('Connected')).toBeVisible({ timeout: 15000 });
	await dm2.getByRole('button', { name: 'Scenes', exact: true }).click();
	const scenes2 = dm2.getByRole('region', { name: 'Scenes' });
	await expect(scenes2.getByRole('button', { name: /Current table/ })).toBeDisabled();
	await dm.getByRole('button', { name: 'Scenes', exact: true }).click();
	await scenes.getByRole('button', { name: /Cellar/ }).click();
	await expect(scenes2.getByRole('button', { name: /Cellar/ })).toBeDisabled();
	await expect(scenes2.getByRole('button', { name: /Current table/ })).toBeEnabled();
	// Players get no fog shapes (task 463), so read scene fog as the DM.
	expect((await socket(dm)).fog).toEqual([]);
	await scenes.getByRole('button', { name: /Current table/ }).click();
	await expect(scenes2.getByRole('button', { name: /Current table/ })).toBeDisabled();
	expect((await socket(dm)).fog.map((f) => f.id)).toEqual(['scene-fog']);
	const back = await socket(player);
	expect(back.map).toMatchObject({ grid: 40, gridOffsetX: 15, gridOffsetY: 10 });
});
