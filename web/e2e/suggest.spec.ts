import { expect, test } from '@playwright/test';
import { choose, seed, signInNewUser } from './helpers';

// Typing a transaction by hand: Jev suggests a category from the payee, only
// fills the field, and nothing is saved until the user presses Save.

test('Suggest fills the category from the payee', async ({ page }) => {
	await signInNewUser(page, 'suggest');
	const { accounts } = await seed(page, {
		accounts: [{ name: 'Checking', currency: 'BOB', starting: 100000 }],
		categories: [
			{ name: 'Groceries', currency: 'BOB' },
			{ name: 'Dining', currency: 'BOB' }
		]
	});
	await page.goto(`/accounts/${accounts.Checking}`);
	const suggest = page.getByRole('button', { name: 'Suggest category' });
	await expect(suggest).toBeDisabled();

	await page.getByLabel('Payee').fill('Dining at Gustu');
	await suggest.click();
	await expect(page.getByRole('combobox', { name: 'Category' })).toHaveText('Dining');
	await expect(page.getByRole('cell', { name: 'Dining at Gustu' })).toHaveCount(0);

	await page.getByLabel('Payee').fill('Somewhere else');
	await suggest.click();
	await expect(page.getByText('No suggestion for this payee')).toBeVisible();
	await expect(page.getByRole('combobox', { name: 'Category' })).toHaveText('Dining');

	// A slow answer must not overwrite a category the user picked meanwhile.
	await page.getByLabel('Payee').fill('Dining at Gustu');
	let release!: () => void;
	const held = new Promise<void>((r) => (release = r));
	await page.route('**/v1/suggest', async (route) => {
		await held;
		await route.continue();
	});
	const answered = page.waitForResponse('**/v1/suggest');
	await suggest.click();
	await choose(page, 'Category', 'Groceries');
	release();
	await answered;
	await expect(page.getByRole('combobox', { name: 'Category' })).toHaveText('Groceries');
	await page.unroute('**/v1/suggest');
	await choose(page, 'Category', 'Dining');

	await page.getByLabel('Payee').fill('Dining at Gustu');
	await page.getByLabel('Amount (BOB)').fill('120');
	await page.getByRole('button', { name: 'Save transaction' }).click();
	await expect(page.getByRole('row').filter({ hasText: 'Dining at Gustu' })).toContainText('Dining');
});
