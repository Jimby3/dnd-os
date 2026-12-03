import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { defineConfig } from '@playwright/test';

// Specs run docker compose against DNDOS_COMPOSE_PROJECT and delete rows in that stack's DB.
// Require a test stack and its URL, so a run never falls back to the live stack.
const project = process.env.DNDOS_COMPOSE_PROJECT;
const baseURL = process.env.DNDOS_BASE_URL;
const apiURL = process.env.DNDOS_API_BASE_URL;
const live = /dnd\.jimmyohara\.com|:311[01]\b/;
if (!project) {
	throw new Error(
		'Set DNDOS_COMPOSE_PROJECT to the disposable test stack project. Never use the live stack.'
	);
}
if (!baseURL || live.test(baseURL)) {
	throw new Error(
		'Set DNDOS_BASE_URL to the test stack URL, such as http://127.0.0.1:<FRONTEND_PORT>. Never use the live site.'
	);
}
if (!apiURL || live.test(apiURL)) {
	throw new Error(
		'Set DNDOS_API_BASE_URL to the test stack backend URL, such as http://127.0.0.1:<PUBLIC_WS_PORT>. Never use the live backend.'
	);
}
// Fails when the resolved Compose config can reach the live volumes, images, or ports.
execFileSync(fileURLToPath(new URL('../scripts/test-stack.sh', import.meta.url)), [project, 'check'], {
	stdio: 'inherit'
});

export default defineConfig({
	testDir: './e2e',
	timeout: 60000,
	use: { baseURL, headless: true },
	workers: 1,
	outputDir: 'test-results'
});
