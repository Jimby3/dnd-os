import { execFileSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig } from '@playwright/test';

// Specs run docker compose against DNDOS_COMPOSE_PROJECT and delete rows in that stack's DB.
// Require a test stack and its URL, so a run never falls back to the live stack.
const project = process.env.DNDOS_COMPOSE_PROJECT;
const baseURL = process.env.DNDOS_BASE_URL;
const apiURL = process.env.DNDOS_API_BASE_URL;

function isTestURL(value: string | undefined, scheme = 'http'): value is string {
	if (!value || !URL.canParse(value)) return false;
	const { protocol, hostname, port } = new URL(value);
	return (
		(protocol === `${scheme}:` || protocol === `${scheme}s:`) &&
		hostname === '127.0.0.1' &&
		port !== '' &&
		port !== '3110' &&
		port !== '3111'
	);
}

if (!project) {
	throw new Error(
		'Set DNDOS_COMPOSE_PROJECT to the disposable test stack project. Never use the live stack.'
	);
}
if (!isTestURL(baseURL)) {
	throw new Error('Set DNDOS_BASE_URL to the test stack URL at http://127.0.0.1:<FRONTEND_PORT>.');
}
if (!isTestURL(apiURL)) {
	throw new Error(
		'Set DNDOS_API_BASE_URL to the test stack backend URL at http://127.0.0.1:<PUBLIC_WS_PORT>.'
	);
}

const specApiURL = process.env.DNDOS_API_URL ?? apiURL;
const defaultWSURL = new URL('/ws', apiURL);
defaultWSURL.protocol = defaultWSURL.protocol === 'https:' ? 'wss:' : 'ws:';
const wsURL = process.env.DNDOS_WS_URL ?? defaultWSURL.href;
if (!isTestURL(specApiURL)) {
	throw new Error('Set DNDOS_API_URL to the test stack backend URL.');
}
if (!isTestURL(wsURL, 'ws')) {
	throw new Error('Set DNDOS_WS_URL to the test stack WebSocket URL.');
}
process.env.DNDOS_API_URL = specApiURL;
process.env.DNDOS_WS_URL = wsURL;

// Give every spec the same Compose file. Some specs pass COMPOSE_FILE to -f.
const composeConfig = execFileSync(
	fileURLToPath(new URL('../scripts/test-stack.sh', import.meta.url)),
	[project, 'config', '--format', 'json'],
	{ stdio: ['ignore', 'pipe', 'inherit'] }
);
const configDir = mkdtempSync(join(tmpdir(), 'dndos-playwright-'));
process.once('exit', () => rmSync(configDir, { recursive: true, force: true }));
const configPath = join(configDir, 'compose.json');
writeFileSync(configPath, composeConfig, { mode: 0o600 });
process.env.COMPOSE_FILE = configPath;

// Kit 3 adapter-node assumes https without x-forwarded-proto, and then the CSRF check rejects
// http form posts with 403. Send the headers the tunnel sends in prod. Contexts inherit `use`.
const testOrigin = new URL(baseURL);
const forwardedHeaders = {
	'x-forwarded-host': testOrigin.host,
	'x-forwarded-proto': testOrigin.protocol.slice(0, -1)
};

export default defineConfig({
	testDir: './e2e',
	timeout: 60000,
	// Three browsers render the table at once. On a busy host a socket or panel can take more than 5 s.
	expect: { timeout: 15000 },
	use: { baseURL, headless: true, extraHTTPHeaders: forwardedHeaders },
	workers: 1,
	outputDir: 'test-results'
});
