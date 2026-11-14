import type { Page } from '@playwright/test';

// Panel buttons toggle. Open a panel only when it is closed.
export async function openPanel(page: Page, name: string) {
	const button = page.getByRole('button', { name, exact: true });
	if ((await button.getAttribute('aria-pressed')) !== 'true') await button.click();
}

// Initiative and chat open from icon buttons at the top right. The chat label adds the unread count.
export async function openSide(page: Page, name: 'Initiative' | 'Chat') {
	const button = page.getByRole('button', { name: new RegExp(`^${name}`) });
	if ((await button.getAttribute('aria-expanded')) !== 'true') await button.click();
}
