import type { Page } from '@playwright/test';

// Panel buttons toggle. Open a panel only when it is closed.
export async function openPanel(page: Page, name: string) {
	const button = page.getByRole('button', { name, exact: true });
	if ((await button.getAttribute('aria-pressed')) !== 'true') await button.click();
}
