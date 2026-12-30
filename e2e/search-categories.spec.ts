import { expect, test } from '@playwright/test';
import { seed, signInNewUser } from './helpers';

test('find a category by typing part of its name', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'search');
	const { accounts } = await seed(page, {
		accounts: [{ name: 'Checking', currency: 'BOB', starting: 100000 }],
		categories: [
			{ name: '🏠 Crédito Casa Principal', currency: 'BOB' },
			{ name: '🏦 Credito Casa Consumo', currency: 'BOB' },
			{ name: '🚗 Credito Auto', currency: 'BOB' },
			{ name: '👸 Nicole', currency: 'BOB' },
			{ name: 'Casa Miami', currency: 'USD' }
		]
	});
	await page.goto(`/accounts/${accounts.Checking}`);

	const category = page.getByRole('combobox', { name: 'Category' });
	const search = page.getByPlaceholder('Search categories…');
	const options = page.getByRole('option');
	await category.click();
	await expect(search).toBeFocused();
	await expect(options).toHaveCount(4);

	await search.fill('casa credito');
	await expect(options).toHaveText(['🏠 Crédito Casa Principal', '🏦 Credito Casa Consumo']);
	await search.fill('zzz');
	await expect(page.getByText('No category found.')).toBeVisible();

	await search.fill('crédito auto');
	await expect(options).toHaveText(['🚗 Credito Auto']);
	await search.press('Enter');
	await expect(search).toBeHidden();
	await expect(category).toHaveText('🚗 Credito Auto');

	await page.getByLabel('Payee').fill('Banco');
	await page.getByLabel('Amount (BOB)').fill('120');
	await page.getByRole('button', { name: 'Save transaction' }).click();
	await expect(page.getByRole('row').filter({ hasText: 'Banco' })).toContainText('🚗 Credito Auto');
});
