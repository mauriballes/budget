import { expect, test } from '@playwright/test';
import { api, MONTH, signInNewUser } from './helpers';

const monthAt = (n: number) => {
	const [y, m] = MONTH.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1 + n, 1));
};
const key = (n: number) => monthAt(n).toISOString().slice(0, 7);
const name = (n: number) => new Intl.DateTimeFormat('en-US', { month: 'long', timeZone: 'UTC' }).format(monthAt(n));
const full = (n: number) => `${name(n)} ${monthAt(n).getUTCFullYear()}`;

test('reflect on last month, open what changed, and compare months and currencies', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'reflect');
	const a = api(page);
	const start = `${key(-5)}-01`;
	const bob = await a.post('/v1/accounts', { name: 'Bank', type: 'checking', currency: 'BOB', starting_balance: 500000, date: start });
	const usd = await a.post('/v1/accounts', { name: 'Dollars', type: 'checking', currency: 'USD', starting_balance: 10000, date: start });
	const group = await a.post('/v1/category-groups', { name: 'Everyday' });
	const groceries = await a.post('/v1/categories', { group_id: group.id, name: 'Groceries', currency: 'BOB' });
	const hosting = await a.post('/v1/categories', { group_id: group.id, name: 'Hosting', currency: 'USD' });
	const spend = (account: number, category: number, n: number, amount: number) =>
		a.post('/v1/transactions', { account_id: account, category_id: category, amount: -amount, date: `${key(n)}-10`, payee: 'Shop' });
	for (const n of [-4, -3, -2, -1, -1, -1]) await spend(bob.id, groceries.id, n, 10000);
	await spend(usd.id, hosting.id, -1, 2000);
	await a.post('/v1/transactions', { account_id: bob.id, amount: 50000, date: `${key(-1)}-28`, payee: 'Salary' });

	await page.goto('/');
	await page.getByRole('link', { name: 'Reflect' }).filter({ visible: true }).click();
	await expect(page.getByRole('heading', { name: full(-1) })).toBeVisible();
	await expect(page.getByRole('heading', { name: '200.00 BOB more came in than went out' })).toBeVisible();

	await page.getByRole('link', { name: 'Groceries rose 200.00 above its usual 100.00, in 3 purchases.' }).click();
	await expect(page.getByText(`300.00 BOB in ${name(-1)}, usually 100.00`)).toBeVisible();
	await expect(page.getByRole('list', { name: 'Transactions' }).getByRole('listitem')).toHaveCount(3);
	await page.getByRole('button', { name: new RegExp(`^${full(-2)}: spent 100.00 BOB`) }).click();
	await expect(page.getByRole('list', { name: 'Transactions' }).getByRole('listitem')).toHaveCount(1);
	await page.getByRole('main').getByRole('link', { name: 'Reflect' }).click();

	await expect(page.getByRole('heading', { name: '100.00 BOB more went out than came in' })).toBeVisible();
	await page.getByRole('button', { name: /^Everyday/ }).click();
	await expect(page.getByRole('list', { name: 'Everyday' }).getByRole('link', { name: /^Groceries/ })).toBeVisible();

	await page.getByRole('button', { name: 'Next month' }).click();
	await expect(page.getByRole('heading', { name: '200.00 BOB more came in than went out' })).toBeVisible();
	await page.getByRole('list', { name: 'Everyday' }).getByRole('link', { name: /^Groceries/ }).click();
	await expect(page.getByText(`300.00 BOB in ${name(-1)}, usually 100.00`)).toBeVisible();
	await page.getByRole('tab', { name: 'USD' }).click();
	await expect(page.getByRole('heading', { name: '20.00 USD more went out than came in' })).toBeVisible();
	await page.getByRole('button', { name: 'Next month' }).click();
	await expect(page.getByRole('heading', { name: /^0.00 USD spent through/ })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Next month' })).toBeDisabled();

	const menu = page.getByRole('button', { name: 'Open menu' });
	if (await menu.isVisible()) await menu.click();
	await page.getByRole('link', { name: 'Settings' }).filter({ visible: true }).click();
	await expect(page.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible();
});
