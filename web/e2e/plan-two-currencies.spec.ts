import { expect, test } from '@playwright/test';
import { available, choose, signInNewUser } from './helpers';

// Journey 2: set up BOB and USD from the UI, assign each Ready to Assign,
// and see the two currencies stay separate.

test('BOB and USD accounts fund separate Ready to Assign piles', async ({ page }) => {
	await signInNewUser(page, 'plan');

	await page.goto('/accounts');
	for (const [name, currency, starting] of [
		['Banco Union', 'BOB', '1000'],
		['Dollar savings', 'USD', '200']
	]) {
		await page.getByLabel('Name').fill(name);
		await choose(page, 'Currency', currency);
		await page.getByLabel('Starting balance').fill(starting);
		await page.getByRole('button', { name: 'Add account' }).click();
		await expect(page.getByRole('cell', { name, exact: true })).toBeVisible();
	}

	// One BOB and one USD account: nothing to transfer between yet.
	await expect(page.getByText('Transfers appear once you have two accounts in the same currency.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Transfer', exact: true })).toHaveCount(0);

	await page.goto('/settings');
	await page.getByLabel('Group name').fill('Monthly');
	await page.getByRole('button', { name: 'Add group' }).click();
	await expect(page.getByLabel('Group', { exact: true })).toHaveText('Monthly');
	for (const [name, currency] of [
		['Groceries', 'BOB'],
		['Streaming', 'USD']
	]) {
		await page.getByLabel('Category name').fill(name);
		await choose(page, 'Currency', currency);
		await page.getByRole('button', { name: 'Add category' }).click();
		await expect(page.getByLabel('Category name')).toHaveValue('');
	}

	await page.goto('/');
	const rtaBob = page.getByRole('status', { name: 'Ready to Assign BOB' });
	const rtaUsd = page.getByRole('status', { name: 'Ready to Assign USD' });
	await expect(rtaBob).toContainText('1,000.00 BOB');
	await expect(rtaUsd).toContainText('200.00 USD');

	await page.getByLabel('Assign to Groceries').fill('400');
	await page.getByRole('button', { name: 'Apply to Groceries' }).click();
	await expect(available(page, 'Groceries')).toHaveText('400.00');
	await expect(rtaBob).toContainText('600.00 BOB');
	await expect(rtaUsd).toContainText('200.00 USD');

	await page.getByLabel('Assign to Streaming').fill('15.99');
	await page.getByLabel('Assign to Streaming').press('Enter');
	await expect(available(page, 'Streaming')).toHaveText('15.99');
	await expect(rtaUsd).toContainText('184.01 USD');
	await expect(rtaBob).toContainText('600.00 BOB');

	// Next month: the balance carries over and says where it came from.
	await page.getByRole('button', { name: 'Next month' }).click();
	await expect(available(page, 'Groceries')).toHaveText('400.00');
	await expect(page.getByRole('row', { name: 'Groceries' })).toContainText(/Carried from \w+ and earlier: 400.00/);

	// Settings lists categories; renaming keeps the money and the currency.
	await page.goto('/settings');
	const list = page.getByRole('list', { name: 'Categories by group' });
	await expect(list.getByRole('listitem', { name: 'Monthly' })).toContainText(/Groceries\s*BOB/);
	await list.getByRole('button', { name: 'Edit Streaming' }).click();
	await expect(list.getByText('Currency stays USD.')).toBeVisible();
	await page.getByLabel('Category name', { exact: true }).first().fill('Video');
	await list.getByRole('button', { name: 'Save' }).click();
	await expect(list).toContainText(/Video\s*USD/);
	await page.goto('/');
	await expect(available(page, 'Video')).toHaveText('15.99');
});
