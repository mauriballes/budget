import { expect, test, type Page } from '@playwright/test';
import { seed, signInNewUser } from './helpers';

async function openSwitcher(page: Page, current: string) {
	const menu = page.getByRole('button', { name: 'Open menu' });
	if (await menu.isVisible()) await menu.click();
	await page.getByRole('button', { name: `Budget: ${current}` }).click();
}

const ready = (page: Page) => page.getByRole('status', { name: 'Ready to Assign BOB' });

test('create a second budget, switch back, and rename it @phone', async ({ page }) => {
	await signInNewUser(page, 'budgets');
	await seed(page, { accounts: [{ name: 'Wallet', currency: 'BOB', starting: 5000 }], categories: [{ name: 'Food', currency: 'BOB' }] });

	await page.goto('/');
	await expect(ready(page)).toContainText('50.00 BOB');

	await openSwitcher(page, 'My budget');
	await page.getByRole('button', { name: 'New budget' }).click();
	await page.getByLabel('Budget name').fill('Shop');
	await page.getByRole('button', { name: 'Create budget' }).click();
	await expect(ready(page)).toContainText('0.00 BOB');
	await expect(page.getByText('No categories yet.')).toBeVisible();

	await page.goto('/settings');
	await page.getByLabel('Budget name').fill('Corner shop');
	await page.getByRole('button', { name: 'Rename budget' }).click();
	await expect(page.getByText('Renamed to Corner shop')).toBeVisible();

	await openSwitcher(page, 'Corner shop');
	await page.getByRole('list', { name: 'Budgets' }).getByRole('button', { name: 'My budget' }).click();
	await expect(page).toHaveURL('/');
	await expect(ready(page)).toContainText('50.00 BOB');
	await expect(page.getByRole('row', { name: 'Food', exact: true })).toBeVisible();
});

test('a tab left on another budget saves nothing and says so', async ({ page, context }) => {
	await signInNewUser(page, 'stale');
	await page.goto('/settings');
	const other = await context.newPage();
	await other.goto('/');
	await openSwitcher(other, 'My budget');
	await other.getByRole('button', { name: 'New budget' }).click();
	await other.getByLabel('Budget name').fill('Shop');
	await other.getByRole('button', { name: 'Create budget' }).click();
	await expect(other.getByRole('button', { name: 'Budget: Shop' })).toBeVisible();

	await page.getByLabel('Group name').fill('Everyday');
	await page.getByRole('button', { name: 'Add group' }).click();
	await expect(page.getByText('Nothing was saved: that page showed another budget. Shop is open now.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Budget: Shop' })).toBeVisible();

	await page.goto('/settings');
	await expect(page.getByText('No groups yet. Add one below.')).toBeVisible();
});

test('delete a budget by typing its name, then restore it from Settings @phone', async ({ page }) => {
	await signInNewUser(page, 'delete');
	await seed(page, { accounts: [{ name: 'Wallet', currency: 'BOB', starting: 5000 }], categories: [] });
	await page.goto('/');
	await openSwitcher(page, 'My budget');
	await page.getByRole('button', { name: 'New budget' }).click();
	await page.getByLabel('Budget name').fill('Shop');
	await page.getByRole('button', { name: 'Create budget' }).click();
	await expect(ready(page)).toContainText('0.00 BOB');

	await page.goto('/settings');
	const remove = page.getByRole('button', { name: 'Delete budget' });
	await expect(remove).toBeDisabled();
	await page.getByLabel('Type Shop to confirm').fill('My budget');
	await expect(remove).toBeDisabled();
	await page.getByLabel('Type Shop to confirm').fill('Shop');
	await remove.click();

	await expect(page.getByText('Deleted Shop. You can restore it from Settings for 30 days.')).toBeVisible();
	await expect(page).toHaveURL('/');
	await expect(ready(page)).toContainText('50.00 BOB');
	await openSwitcher(page, 'My budget');
	await expect(page.getByRole('list', { name: 'Budgets' }).getByRole('listitem')).toHaveCount(1);

	await page.goto('/settings');
	const deleted = page.getByRole('list', { name: 'Deleted budgets' });
	await expect(deleted).toContainText('Can be restored until');
	await deleted.getByRole('button', { name: 'Restore Shop' }).click();
	await expect(page.getByText('Restored Shop')).toBeVisible();
	await expect(page).toHaveURL('/');
	await page.goto('/settings');
	await expect(page.getByLabel('Budget name')).toHaveValue('Shop');
	await expect(deleted).toHaveCount(0);
});
