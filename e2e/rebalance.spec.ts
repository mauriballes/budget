import { expect, test } from '@playwright/test';
import { api, available, MONTH, seed, signInNewUser, TODAY } from './helpers';

test('turn on Rebalance, fix several overspent categories at once, and refuse moves planned on old balances', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'rebalance');
	const { accounts, categories } = await seed(page, {
		accounts: [{ name: 'Bank', currency: 'BOB', starting: 100000 }],
		categories: [
			{ name: 'Dining', currency: 'BOB' },
			{ name: 'Gifts', currency: 'BOB' },
			{ name: 'Trip', currency: 'BOB', assign: 30000 }
		]
	});
	const spend = (category: string, amount: number) =>
		api(page).post('/v1/transactions', { account_id: accounts.Bank, category_id: categories[category], amount: -amount, date: TODAY });
	await spend('Dining', 15000);
	await spend('Gifts', 8000);

	await page.goto('/rebalance');
	await expect(page.getByText('Rebalance is off.')).toBeVisible();
	await page.goto('/settings');
	await page.getByRole('switch', { name: 'Rebalance' }).click();
	await expect(page.getByRole('switch', { name: 'Year plan' })).not.toBeChecked();
	await page.getByRole('link', { name: 'Open rebalance' }).click();

	const ready = page.getByRole('status', { name: 'Ready to Assign BOB' });
	const overspent = page.getByRole('status', { name: 'Overspent BOB' });
	const apply = page.getByRole('button', { name: /^Apply/ });
	await expect(ready).toHaveText(/Ready to Assign\s*700\.00/);
	await expect(overspent).toHaveText(/Overspent\s*230\.00/);
	await expect(apply).toBeDisabled();

	await page.getByRole('button', { name: 'Fill all: Overspent' }).click();
	await expect(ready).toHaveText(/700\.00 →\s*470\.00/);
	await expect(overspent).toHaveText(/230\.00 →\s*0\.00/);

	await page.getByLabel('Amount for Gifts').fill('50');
	await expect(overspent).toHaveText(/230\.00 →\s*30\.00/);
	await page.getByRole('button', { name: 'Add source for Gifts' }).click();
	await page.getByRole('button', { name: 'Fill 30.00 for Gifts, source 2' }).click();
	await expect(page.getByRole('status', { name: 'Moves' })).toHaveText('Choose where the money for Gifts comes from');
	await expect(apply).toBeDisabled();
	await page.getByLabel('Take from for Gifts, source 2').click();
	await page.getByRole('option', { name: /Trip/ }).click();
	await expect(page.getByRole('list', { name: 'Categories that give money' })).toHaveText(/Trip\s*300\.00 → 270\.00/);
	await expect(ready).toHaveText(/700\.00 →\s*500\.00/);

	await spend('Dining', 1000);
	await apply.click();
	await expect(page.getByRole('alert')).toContainText('Nothing was saved');
	await expect(overspent).toHaveText(/240\.00 →\s*10\.00/);
	expect((await api(page).get(`/v1/plan?month=${MONTH}`)).ready_to_assign[0].amount).toBe(70000);

	await page.getByLabel('Amount for Dining').fill('160');
	await expect(apply).toHaveText('Apply 3 moves');
	await apply.click();
	await expect(page.getByText('Applied 3 moves in BOB')).toBeVisible();
	await expect(ready).toHaveText(/Ready to Assign\s*490\.00/);
	await expect(page.getByText('Nothing needs money in BOB this month.')).toBeVisible();
	await expect(page.getByRole('alert')).toHaveCount(0);

	await page.goto('/');
	await expect(available(page, 'Dining')).toHaveText('0.00');
	await expect(available(page, 'Gifts')).toHaveText('0.00');
	await expect(available(page, 'Trip')).toHaveText('270.00');
});
