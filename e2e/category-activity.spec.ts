import { expect, test } from '@playwright/test';
import { api, seed, signInNewUser, TODAY } from './helpers';

test('review a category activity from the plan @phone', async ({ page }) => {
	await signInNewUser(page, 'activity');
	const { accounts, categories } = await seed(page, {
		accounts: [
			{ name: 'Bank', currency: 'BOB', starting: 100000 },
			{ name: 'Wallet', type: 'cash', currency: 'BOB', starting: 20000 }
		],
		categories: [
			{ name: 'Groceries', currency: 'BOB' },
			{ name: 'Dining', currency: 'BOB' },
			{ name: 'Taxi', currency: 'BOB' }
		]
	});
	for (const [account, category, amount, payee] of [
		['Bank', 'Groceries', -4000, 'Hipermaxi'],
		['Wallet', 'Groceries', -1250, 'Mercado'],
		['Wallet', 'Dining', -3000, 'Pollos Copacabana']
	] as const) {
		await api(page).post('/v1/transactions', {
			account_id: accounts[account],
			category_id: categories[category],
			amount,
			date: TODAY,
			payee
		});
	}

	await page.goto('/');
	await page.getByRole('button', { name: 'Activity in Groceries: -52.50' }).click();
	const groceries = page.getByRole('dialog', { name: 'Groceries activity' });
	await expect(groceries).toContainText('-52.50 BOB');
	await expect(groceries.getByRole('listitem')).toHaveText([/Mercado.*Wallet.*-12\.50/s, /Hipermaxi.*Bank.*-40\.00/s]);
	await groceries.getByRole('button', { name: 'Close' }).click();
	await expect(groceries).toHaveCount(0);

	await page.getByRole('button', { name: 'Activity in Taxi: 0.00' }).click();
	await expect(page.getByRole('dialog', { name: 'Taxi activity' })).toContainText('No transactions this month.');
	await page.keyboard.press('Escape');

	await page.getByRole('button', { name: 'Activity in Dining: -30.00' }).click();
	const dining = page.getByRole('dialog', { name: 'Dining activity' });
	await expect(dining.getByRole('listitem')).toHaveText([/Pollos Copacabana/]);
	await dining.getByRole('link', { name: 'Wallet' }).click();
	await expect(page.getByRole('heading', { name: 'Wallet' })).toBeVisible();
	await page.getByLabel('Payee').click();

	await page.goto('/');
	await page.getByRole('button', { name: 'Next month' }).click();
	await page.getByRole('button', { name: 'Activity in Groceries: 0.00' }).click();
	await expect(page.getByRole('dialog', { name: 'Groceries activity' })).toContainText('No transactions this month.');
});
