import { expect, test } from '@playwright/test';
import { api, choose, MONTH, seed, signInNewUser } from './helpers';

const month = (n: number) => {
	const [y, m] = MONTH.split('-').map(Number);
	return new Intl.DateTimeFormat('en-US', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(Date.UTC(y, m - 1 + n, 1)));
};

test('turn on the year plan in Labs, move an item until the year fits, and turn it off without losing it', { tag: '@phone' }, async ({ page }) => {
	await signInNewUser(page, 'year');
	await seed(page, {
		accounts: [{ name: 'Bank', currency: 'USD', starting: 100000 }],
		categories: [{ name: 'Living costs', currency: 'USD', assign: 30000 }]
	});
	const before = await api(page).get(`/v1/plan?month=${MONTH}`);

	await page.goto('/year-plan');
	await expect(page.getByText('Year plan is off.')).toBeVisible();
	await page.goto('/settings');
	const labs = page.getByRole('switch', { name: 'Year plan' });
	await expect(labs).not.toBeChecked();
	await labs.click();
	await expect(labs).toBeChecked();
	await page.getByRole('link', { name: 'Open year plan' }).click();

	await page.getByRole('tab', { name: 'USD' }).click();
	await page.getByLabel('Monthly income').fill('6000');
	await page.getByRole('button', { name: 'Create plan' }).click();
	const dialog = page.getByRole('dialog');

	await page.getByRole('button', { name: 'Add item' }).click();
	await choose(page, 'Category', 'Living costs');
	await dialog.getByLabel('Monthly amount').fill('4500');
	await dialog.getByRole('button', { name: 'Add item' }).click();
	await expect(dialog).toBeHidden();

	await page.getByRole('button', { name: 'Add item' }).click();
	await choose(page, 'Category', 'Not a category yet');
	await dialog.getByLabel('Name').fill('Laptop');
	await choose(page, 'Amount is', 'Total to split');
	await dialog.getByLabel('Total').fill('4000');
	await choose(page, 'Last month', month(2));
	await dialog.getByRole('button', { name: 'Add item' }).click();
	await expect(dialog).toBeHidden();

	const short = page.getByRole('status').filter({ hasText: 'short' });
	await expect(short).toContainText(`${month(1)} ends 500.00 USD short.`);
	await expect(short).toContainText(`The lowest point is -1,000.00 USD in ${month(2)}.`);
	await expect(page.getByText('14,000.00 USD')).toBeVisible();

	await page.getByRole('button', { name: /^Laptop/ }).click();
	await choose(page, 'First month', month(4));
	await dialog.getByRole('button', { name: 'Save item' }).click();
	await expect(dialog.getByRole('alert')).toHaveText('The last month is before the first one');
	await choose(page, 'Last month', month(5));
	await dialog.getByRole('button', { name: 'Save item' }).click();
	await expect(dialog).toBeHidden();
	await expect(short).toHaveCount(0);
	await expect(page.getByText('14,000.00 USD')).toBeVisible();
	expect(await api(page).get(`/v1/plan?month=${MONTH}`)).toEqual(before);

	await page.goto('/settings');
	await labs.click();
	await expect(page.getByRole('link', { name: 'Open year plan' })).toHaveCount(0);
	await page.goto('/year-plan');
	await expect(page.getByText('Year plan is off.')).toBeVisible();
	await page.goto('/settings');
	await labs.click();
	await page.getByRole('link', { name: 'Open year plan' }).click();
	await page.getByRole('button', { name: /^Laptop/ }).click();
	await expect(dialog.getByLabel('First month')).toHaveText(month(4));
	await expect(dialog.getByLabel('Last month')).toHaveText(month(5));
});
