import { expect, test } from '@playwright/test';
import { api, available, choose, seed, signInNewUser, TODAY } from './helpers';

test('a savings goal splits what is left by month, or just shows it without a date', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'goal');
	const { accounts, categories } = await seed(page, {
		accounts: [{ name: 'Bank', currency: 'BOB', starting: 5000000 }],
		categories: [{ name: 'Vacation', currency: 'BOB', assign: 1200000 }]
	});

	await page.goto('/settings');
	const list = page.getByRole('list', { name: 'Categories by group' });
	const edit = list.getByRole('button', { name: 'Edit Vacation' });
	const save = list.getByRole('button', { name: 'Save' });
	await edit.click();
	await choose(page, 'Target', 'Savings goal');
	await list.getByLabel('Goal amount (BOB)').fill('20000');
	await expect(list.getByRole('button', { name: 'Goal date' })).toHaveText('No date');
	await save.click();
	await expect(list).toContainText('Goal of 20,000.00');

	await page.goto('/');
	const vacation = page.getByRole('row', { name: 'Vacation', exact: true });
	await expect(vacation).toContainText('12,000.00 of 20,000.00 · 8,000.00 to go');
	await expect(vacation.getByRole('button', { name: /^Assign / })).toHaveCount(0);

	await page.goto('/settings');
	await edit.click();
	await list.getByRole('button', { name: 'Goal date' }).click();
	const calendar = page.getByRole('application', { name: /Date picker/ });
	await calendar.getByRole('button', { name: 'Next' }).click();
	await calendar.getByText('15', { exact: true }).click();
	await save.click();
	await expect(list).toContainText(/Goal of 20,000\.00 for \w+ 15, \d{4}/);

	await page.goto('/');
	await expect(vacation).toContainText('12,000.00 of 20,000.00 · 4,000.00 needed this month');
	await vacation.getByRole('button', { name: 'Assign 4,000.00 to Vacation' }).click();
	await expect(vacation).toContainText('16,000.00 of 20,000.00 · nothing more needed this month');

	await api(page).post('/v1/transactions', { account_id: accounts.Bank, category_id: categories.Vacation, amount: -500000, date: TODAY });
	await page.reload();
	await expect(available(page, 'Vacation')).toHaveText('11,000.00');
	await expect(vacation).toContainText('16,000.00 of 20,000.00');

	await page.getByRole('button', { name: 'Next month' }).click();
	await vacation.getByRole('button', { name: 'Assign 4,000.00 to Vacation' }).click();
	await expect(vacation).toContainText('Goal of 20,000.00 reached');

	await page.goto('/settings');
	await edit.click();
	await list.getByRole('button', { name: 'Goal date' }).click();
	await page.getByRole('button', { name: 'No date' }).click();
	await save.click();
	await expect(list).not.toContainText(' for ');
	await edit.click();
	await choose(page, 'Target', 'None');
	await save.click();
	await expect(list).not.toContainText('Goal of');
});
