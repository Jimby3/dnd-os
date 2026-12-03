import { expect, type Page } from '@playwright/test';

// Logs in through the form. Waits for hydration first: a fill before hydration is lost (task 399).
export async function login(page: Page, email: string, password: string) {
	for (let attempt = 0; ; attempt++) {
		try {
			await page.goto('/login', { waitUntil: 'networkidle' });
			break;
		} catch (error) {
			if (!String(error).includes('ERR_NETWORK_CHANGED') || attempt === 2) throw error;
			await page.waitForTimeout(250);
		}
	}
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await expect(page.getByLabel('Email')).toHaveValue(email);
	await page.getByRole('button', { name: 'Log in' }).click();
	await page.waitForURL((url) => url.pathname === '/', { timeout: 10000 });
}
