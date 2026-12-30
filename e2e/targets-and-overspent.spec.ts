import { expect, test } from '@playwright/test';
import { api, available, choose, MONTH, seed, signInNewUser, TODAY } from './helpers';

test('a monthly target asks for the missing amount again each month', async ({ page }) => {
	await signInNewUser(page, 'target');
	await seed(page, {
		accounts: [{ name: 'Bank', currency: 'BOB', starting: 200000 }],
		categories: [{ name: 'Rent', currency: 'BOB', assign: 30000 }]
	});

	await page.goto('/settings');
	const list = page.getByRole('list', { name: 'Categories by group' });
	await list.getByRole('button', { name: 'Edit Rent' }).click();
	await choose(page, 'Target', 'Every month');
	await list.getByLabel('Monthly target').fill('500');
	await list.getByRole('button', { name: 'Save' }).click();
	await expect(list).toContainText('500.00 a month');

	await list.getByRole('button', { name: 'Edit Rent' }).click();
	await list.getByLabel('Monthly target').fill('abc');
	await list.getByRole('button', { name: 'Save' }).click();
	await expect(list.getByLabel('Monthly target')).toBeFocused();
	await list.getByRole('button', { name: 'Cancel' }).click();
	await expect(list).toContainText('500.00 a month');

	await page.goto('/');
	const rent = page.getByRole('row', { name: 'Rent', exact: true });
	await expect(rent).toContainText('200.00 more needed of 500.00');
	await rent.getByRole('button', { name: 'Assign 200.00 to Rent' }).click();
	await expect(rent).toContainText('Target of 500.00 met');
	await expect(available(page, 'Rent')).toHaveText('500.00');
	await expect(page.getByRole('status', { name: 'Ready to Assign BOB' })).toContainText('1,500.00 BOB');

	await page.getByRole('button', { name: 'Next month' }).click();
	await expect(available(page, 'Rent')).toHaveText('500.00');
	await expect(rent).toContainText('500.00 more needed of 500.00');
});

test('a payment due soon stays on the plan until its target is assigned', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'due');
	await seed(page, {
		accounts: [{ name: 'Bank', currency: 'BOB', starting: 200000 }],
		categories: [{ name: 'Loan', currency: 'BOB', assign: 30000 }]
	});

	await page.goto('/settings');
	const list = page.getByRole('list', { name: 'Categories by group' });
	await list.getByRole('button', { name: 'Edit Loan' }).click();
	await choose(page, 'Target', 'Every month');
	await expect(list.getByLabel('Due day')).toBeDisabled();
	await list.getByLabel('Monthly target').fill('500');
	await list.getByLabel('Due day').fill(String(Number(TODAY.slice(8))));
	await list.getByRole('button', { name: 'Save' }).click();
	await expect(list).toContainText(`500.00 a month, due day ${Number(TODAY.slice(8))}`);

	await page.goto('/');
	const due = page.getByRole('list', { name: 'Needs money in the next 7 days' });
	await expect(due.getByRole('listitem')).toHaveCount(1);
	await expect(due).toContainText('Loan');
	await expect(due).toContainText('200.00 BOB');

	await page.getByRole('button', { name: 'Assign 200.00 to Loan' }).click();
	await expect(page.getByRole('row', { name: 'Loan', exact: true })).toContainText('Target of 500.00 met');
	await expect(available(page, 'Loan')).toHaveText('500.00');
	await expect(due).toHaveCount(0);
});

test('the plan totals overspending per currency', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'overspent');
	const { accounts, categories } = await seed(page, {
		accounts: [
			{ name: 'Bank', currency: 'BOB', starting: 100000 },
			{ name: 'Dollars', currency: 'USD', starting: 10000 }
		],
		categories: [
			{ name: 'Groceries', currency: 'BOB', assign: 3000 },
			{ name: 'Taxi', currency: 'BOB' },
			{ name: 'Savings', currency: 'BOB', assign: 40000 },
			{ name: 'Streaming', currency: 'USD' }
		]
	});
	for (const [account, category, amount] of [
		['Bank', 'Groceries', -5000],
		['Bank', 'Taxi', -1550],
		['Dollars', 'Streaming', -999]
	] as const) {
		await api(page).post('/v1/transactions', {
			account_id: accounts[account],
			category_id: categories[category],
			amount,
			date: TODAY
		});
	}

	await page.goto(`/?month=${MONTH}`);
	const bob = page.getByRole('status', { name: 'Overspent BOB' });
	const usd = page.getByRole('status', { name: 'Overspent USD' });
	await expect(bob).toContainText('2 categories');
	await expect(bob).toContainText('-35.50 BOB');
	await expect(usd).toContainText('1 category');
	await expect(usd).toContainText('-9.99 USD');

	await page.getByLabel('Assign to Taxi').fill('15.50');
	await page.getByRole('button', { name: 'Apply to Taxi' }).click();
	await expect(bob).toContainText('-20.00 BOB');
	await page.getByLabel('Assign to Groceries').fill('20');
	await page.getByRole('button', { name: 'Apply to Groceries' }).click();
	await expect(bob).toHaveCount(0);
	await expect(usd).toContainText('-9.99 USD');
});
