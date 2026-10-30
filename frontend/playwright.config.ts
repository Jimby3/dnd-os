import { defineConfig } from '@playwright/test';
export default defineConfig({ testDir: './e2e', timeout: 60000, use: { baseURL: process.env.DNDOS_BASE_URL ?? 'https://dnd.jimmyohara.com', headless: true }, workers: 1, outputDir: 'test-results' });
