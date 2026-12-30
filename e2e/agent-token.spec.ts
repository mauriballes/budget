import { expect, test } from '@playwright/test';
import { choose, signInNewUser } from './helpers';

test('create a notes token and a full access token in Settings @phone', async ({ page, playwright, baseURL }) => {
	await signInNewUser(page, 'token');
	await page.goto('/settings');
	const agent = await playwright.request.newContext({ baseURL });
	const plan = async () => {
		const token = await page.getByLabel('New token', { exact: true }).textContent();
		return (await agent.get('/v1/plan', { headers: { Authorization: `Bearer ${token}` } })).status();
	};
	const tokens = page.getByRole('list', { name: 'Agent tokens' }).getByRole('listitem');

	await page.getByLabel('Token name').fill('puck');
	await page.getByRole('button', { name: 'Create token' }).click();
	await expect(tokens.filter({ hasText: 'puck' })).toContainText('Notes only');
	expect(await plan()).toBe(403);

	await page.getByLabel('Token name').fill('operator');
	await choose(page, 'Permission', 'Full access');
	await page.getByRole('button', { name: 'Create token' }).click();
	await expect(tokens.filter({ hasText: 'operator' })).toContainText('Full access');
	expect(await plan()).toBe(200);
	await agent.dispose();
});
