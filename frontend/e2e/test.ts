import { test as base } from '@playwright/test';

export * from '@playwright/test';

// Playwright keeps contexts from browser.newContext() open across tests. Each table page left
// open keeps its socket and renders, so later specs slow down. Close them after each test.
export const test = base.extend<{ closeContexts: void }>({
	closeContexts: [
		async ({ browser }, use) => {
			await use();
			await Promise.all(browser.contexts().map((context) => context.close()));
		},
		{ auto: true }
	]
});
