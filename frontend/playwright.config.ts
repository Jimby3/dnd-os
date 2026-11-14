import { defineConfig } from '@playwright/test';

// Specs run docker compose against DNDOS_COMPOSE_PROJECT and delete rows in that stack's DB.
// Require it, so a run never falls back to the live stack.
if (!process.env.DNDOS_COMPOSE_PROJECT) {
	throw new Error('Set DNDOS_COMPOSE_PROJECT to the disposable test stack project. Never use the live stack.');
}

export default defineConfig({
	testDir: './e2e',
	timeout: 60000,
	use: { baseURL: process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com', headless: true },
	workers: 1,
	outputDir: 'test-results'
});
