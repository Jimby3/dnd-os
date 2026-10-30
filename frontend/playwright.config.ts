import { defineConfig } from '@playwright/test';
export default defineConfig({ testDir: './e2e', timeout: 60000, use: { baseURL: process.env.DNDOS_BASE_URL ?? 'http://127.0.0.1:3110', headless: true }, workers: 1 });
