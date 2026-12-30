import { expect, test } from '@playwright/test';
import { api, available, dayText, MONTH, seed, signInNewUser } from './helpers';

test('move a spend saved on the wrong account and fix its details @phone', async ({ page }) => {
	await signInNewUser(page, 'edit');
	const { accounts, categories } = await seed(page, {
		accounts: [
			{ name: 'Checking', currency: 'BOB', starting: 100000 },
			{ name: 'Wallet', type: 'cash', currency: 'BOB', starting: 20000 },
			{ name: 'Dollars', type: 'savings', currency: 'USD', starting: 5000 }
		],
		categories: [
			{ name: 'Groceries', currency: 'BOB', assign: 10000 },
			{ name: 'Dining', currency: 'BOB', assign: 5000 }
		]
	});
	await api(page).post('/v1/transactions', {
		account_id: accounts.Checking,
		category_id: categories.Groceries,
		amount: -4000,
		date: `${MONTH}-02`,
		payee: 'Hipermaxi'
	});

	await page.goto(`/accounts/${accounts.Checking}`);
	await expect(page.getByRole('heading', { name: 'Checking' })).toBeVisible();
	await page.getByRole('button', { name: `Edit Hipermaxi on ${dayText(`${MONTH}-02`)}` }).click();

	const dialog = page.getByRole('dialog', { name: 'Edit transaction' });
	await expect(dialog.getByLabel('Amount (BOB)')).toHaveValue('40.00');
	await dialog.getByLabel('Account', { exact: true }).click();
	await expect(page.getByRole('option')).toHaveText(['Checking', 'Wallet']);
	await page.getByRole('option', { name: 'Wallet' }).click();
	await dialog.getByLabel('Category', { exact: true }).click();
	await page.getByRole('option', { name: 'Dining', exact: true }).click();
	await dialog.getByLabel('Payee').fill('Pollos Copacabana');
	await dialog.getByLabel('Amount (BOB)').fill('45');
	await dialog.getByLabel('Memo').fill('dinner');
	await dialog.getByRole('button', { name: 'Save changes' }).click();
	await expect(dialog).toHaveCount(0);

	await expect(page.getByText('Hipermaxi')).toHaveCount(0);
	await expect(page.getByRole('main').getByText('1,000.00 BOB').first()).toBeVisible();
	await page.goto(`/accounts/${accounts.Wallet}`);
	await expect(page.getByRole('row').filter({ hasText: 'Pollos Copacabana' })).toContainText('-45.00 BOB');
	await expect(page.getByRole('row').filter({ hasText: 'Pollos Copacabana' })).toContainText('Dining');
	await expect(page.getByRole('main').getByText('155.00 BOB').first()).toBeVisible();

	await page.goto('/');
	await expect(available(page, 'Groceries')).toContainText('100.00');
	await expect(available(page, 'Dining')).toContainText('5.00');

	await page.goto(`/accounts/${accounts.Wallet}`);
	await page.getByRole('button', { name: `Edit Pollos Copacabana on ${dayText(`${MONTH}-02`)}` }).click();
	const again = page.getByRole('dialog', { name: 'Edit transaction' });
	await again.getByRole('button', { name: 'Delete transaction' }).click();
	await again.getByRole('button', { name: 'Keep it' }).click();
	await again.getByRole('button', { name: 'Delete transaction' }).click();
	await again.getByRole('button', { name: 'Yes, delete' }).click();
	await expect(again).toHaveCount(0);
	await expect(page.getByText('Pollos Copacabana')).toHaveCount(0);
	await expect(page.getByRole('main').getByText('200.00 BOB').first()).toBeVisible();

	await page.goto('/');
	await expect(available(page, 'Dining')).toContainText('50.00');
});
