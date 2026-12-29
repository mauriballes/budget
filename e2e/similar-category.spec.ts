import { expect, test } from '@playwright/test';
import { choose, seed, signInNewUser } from './helpers';

test('adding or renaming a category warns about similar names in the same currency', async ({ page }) => {
	await signInNewUser(page, 'similar');
	await seed(page, {
		accounts: [],
		categories: [
			{ name: '🌐 Namecheap', currency: 'USD' },
			{ name: 'Crédito Auto', currency: 'BOB' },
			{ name: 'Luz', currency: 'BOB' }
		]
	});

	await page.goto('/settings');
	const warning = page.getByRole('status').filter({ hasText: 'You already have a similar' });
	const name = page.getByLabel('Category name', { exact: true });

	await name.fill(' namecheap ');
	await expect(warning).toHaveCount(0);
	await choose(page, 'Currency', 'USD');
	await expect(warning).toContainText('similar USD category');
	await expect(warning.getByRole('listitem')).toHaveText([/^🌐 Namecheap in Everyday$/]);

	await name.fill('Name');
	await expect(warning).toHaveCount(0);
	await name.fill('Namecheap domains');
	await expect(warning).toBeVisible();

	await name.fill('Namecheap');
	await page.getByRole('button', { name: 'Hide 🌐 Namecheap' }).click();
	await expect(warning).toContainText('(hidden)');
	await choose(page, 'Group', 'Everyday');
	await page.getByRole('button', { name: 'Add category' }).click();
	await expect(name).toHaveValue('');
	await expect(page.getByRole('button', { name: 'Hide Namecheap', exact: true })).toBeVisible();
	await expect(warning).toHaveCount(0);

	await page.getByRole('button', { name: 'Edit Luz' }).click();
	await expect(warning).toHaveCount(0);
	await name.first().fill('credito auto');
	await expect(warning.getByRole('listitem')).toHaveText([/^Crédito Auto in Everyday$/]);
});
