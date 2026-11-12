import { defineConfig } from '@playwright/test';

// Specs run docker compose against DNDOS_COMPOSE_PROJECT, which defaults to the live stack.
// A test stack on another URL must name its own project, or setup and cleanup hit the live DB.
if (process.env.DNDOS_BASE_URL && !process.env.DNDOS_COMPOSE_PROJECT) {
	throw new Error('DNDOS_BASE_URL is set: also set DNDOS_COMPOSE_PROJECT to the test stack project.');
}

export default defineConfig({
	testDir: './e2e',
	timeout: 60000,
	use: { baseURL: process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com', headless: true },
	workers: 1,
	outputDir: 'test-results'
});
