import { expect, test } from '@playwright/test';
import { api, available, choose, seed, signInNewUser } from './helpers';

// Journey 4: skipping cover leaves the category red; a draft without a suggestion
// needs an explicit category; dismissing posts nothing.

test('leave it red, and dismiss without posting @phone', async ({ page }) => {
	await signInNewUser(page, 'red');
	const { accounts } = await seed(page, {
		accounts: [{ name: 'Wallet', type: 'cash', currency: 'BOB', starting: 50000 }],
		categories: [
			{ name: 'Dining', currency: 'BOB', assign: 2000 },
			{ name: 'Rent', currency: 'BOB', assign: 30000 }
		]
	});
	const { token } = await api(page).post<{ token: string }>('/v1/tokens', { name: 'agent' });
	for (const text of ['dining salteñas 35 bs', 'taxi 15 bs']) {
		const res = await page.request.post('/v1/notes', { data: { text }, headers: { Authorization: `Bearer ${token}` } });
		expect(res.status()).toBe(201);
	}

	await page.goto('/inbox');
	await page.getByRole('link', { name: /dining salteñas/ }).click();
	await expect(page.getByLabel('Category')).toHaveText('Dining');
	await page.getByRole('button', { name: 'Confirm' }).click();
	await expect(page.getByRole('region', { name: /Dining is overspent by 15.00 BOB/ })).toBeVisible();
	await page.getByRole('button', { name: 'Keep it overspent' }).click();
	await expect(page).toHaveURL(/\/inbox$/);

	await page.getByRole('link', { name: /taxi 15 bs/ }).click();
	// Jev had no match for taxi, so nothing is preselected and Confirm waits for a choice.
	await expect(page.getByLabel('Category')).toHaveText('Choose category');
	await expect(page.getByRole('button', { name: 'Confirm' })).toBeDisabled();
	await choose(page, 'Category', 'Rent');
	await expect(page.getByRole('button', { name: 'Confirm' })).toBeEnabled();
	await page.getByRole('button', { name: 'Dismiss' }).click();
	await expect(page).toHaveURL(/\/inbox$/);
	await expect(page.getByText('No drafts.')).toBeVisible();

	await page.goto('/');
	await expect(available(page, 'Dining')).toHaveText('-15.00');
	await expect(available(page, 'Rent')).toHaveText('300.00');
	// Only the confirmed 35.00 left the wallet; the dismissed taxi did not post.
	const wallet = (await api(page).get<{ id: number; balance: number }[]>('/v1/accounts')).find((a) => a.id === accounts.Wallet);
	expect(wallet?.balance).toBe(50000 - 3500);
});
