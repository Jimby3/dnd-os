import type { Page } from '@playwright/test';

// Panel buttons toggle. Open a panel only when it is closed.
export async function openPanel(page: Page, name: string) {
	const button = page.getByRole('button', { name, exact: true });
	if ((await button.getAttribute('aria-pressed')) !== 'true') await button.click();
}

// Side panels open from icon buttons at the top right. The chat label adds the unread count.
export async function openSide(page: Page, name: string) {
	const button = page.getByRole('button', { name: new RegExp(`^${name}`) });
	if ((await button.getAttribute('aria-expanded')) !== 'true') await button.click();
}

// The Map URL field opens from the "Link" button in the Map panel footer.
export async function mapURL(page: Page) {
	const field = page.getByLabel('Map URL');
	if (!(await field.isVisible())) await page.getByRole('button', { name: 'Link', exact: true }).click();
	return field;
}
