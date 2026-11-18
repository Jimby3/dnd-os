import { expect, type Page } from '@playwright/test';

// Panel buttons toggle. Open a panel only when it is closed.
export async function openPanel(page: Page, name: string) {
	const button = page.getByRole('button', { name, exact: true });
	if ((await button.getAttribute('aria-pressed')) !== 'true') await button.click();
}

// 1×1 PNG for asset uploads.
export const png = Buffer.from(
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/pXcAAAAASUVORK5CYII=',
	'base64'
);

// Presses an Upload tile and picks a file. A non-PNG name sends an SVG.
export async function uploadFile(page: Page, button: string, name: string) {
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('button', { name: button }).click();
	await (
		await chooser
	).setFiles(
		name.endsWith('.png')
			? { name, mimeType: 'image/png', buffer: png }
			: { name, mimeType: 'image/svg+xml', buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg"/>') }
	);
}

// Uploads an image in the Props panel. The open tab sets the kind. The file name sets the name.
export async function uploadProp(page: Page, name: string, tab: 'Props' | 'Effects' = 'Props') {
	await openPanel(page, 'Props');
	await page.getByRole('tab', { name: tab }).click();
	await uploadFile(page, tab === 'Props' ? 'Upload prop' : 'Upload effect', `${name}.png`);
	await expect(page.getByRole('button', { name: `Place ${name}` })).toBeVisible();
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
