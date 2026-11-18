import { expect, test } from '@playwright/test';
import { choose, seed, signInNewUser } from './helpers';

// Journey 5: same-currency transfer, then reconcile an account to its real balance.

test('transfer between BOB accounts and reconcile the wallet', async ({ page }) => {
	await signInNewUser(page, 'xfer');
	const { accounts } = await seed(page, {
		accounts: [
			{ name: 'Checking', currency: 'BOB', starting: 200000 },
			{ name: 'Wallet', type: 'cash', currency: 'BOB', starting: 10000 },
			{ name: 'Dollars', type: 'savings', currency: 'USD', starting: 50000 }
		],
		categories: []
	});

	await page.goto('/accounts');
	const rtaBob = page.getByRole('status', { name: 'Ready to Assign BOB' });
	await expect(rtaBob).toContainText('2,100.00 BOB');

	await choose(page, 'From', 'Checking (BOB)');
	// BOB and USD never mix: only the other BOB account is a target.
	await page.getByLabel('To', { exact: true }).click();
	await expect(page.getByRole('option')).toHaveText(['Wallet']);
	await page.getByRole('option', { name: 'Wallet' }).click();
	await page.getByLabel('Amount', { exact: true }).fill('250');
	await page.getByRole('button', { name: 'Transfer', exact: true }).click();

	const row = (name: string) => page.getByRole('row').filter({ has: page.getByRole('link', { name, exact: true }) });
	await expect(row('Checking')).toContainText('1,750.00 BOB');
	await expect(row('Wallet')).toContainText('350.00 BOB');
	await expect(rtaBob).toContainText('2,100.00 BOB');

	await page.goto(`/accounts/${accounts.Wallet}`);
	await page.getByLabel('Actual balance (BOB)').fill('320');
	await page.getByRole('button', { name: 'Set balance' }).click();
	await expect(page.getByRole('cell', { name: 'Reconciliation' }).first()).toBeVisible();
	await expect(page.getByRole('row').filter({ hasText: 'Reconciliation' })).toContainText('-30.00 BOB');
	await expect(page.getByText('320.00 BOB').first()).toBeVisible();
	// The 30.00 difference comes out of Ready to Assign, not a category.
	await expect(rtaBob).toContainText('2,070.00 BOB');
});
