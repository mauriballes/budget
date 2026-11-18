import { expect, test } from '@playwright/test';
import { api, available, seed, signInNewUser } from './helpers';

// Journey 3 (the daily loop): an agent posts a note → draft in the inbox with
// Jev's suggestion → confirm → overspend shown → cover from another category.

test('confirm a note that overspends, then cover it @phone', async ({ page }) => {
	await signInNewUser(page, 'cover');
	await seed(page, {
		accounts: [{ name: 'Checking', currency: 'BOB', starting: 100000 }],
		categories: [
			{ name: 'Groceries', currency: 'BOB', assign: 3000 },
			{ name: 'Dining', currency: 'BOB', assign: 10000 },
			{ name: 'Travel', currency: 'USD' }
		]
	});
	const { token } = await api(page).post<{ token: string }>('/v1/tokens', { name: 'agent' });
	// The agent writes through the door with its bearer token, not the session.
	const res = await page.request.post('/v1/notes', {
		data: { text: 'groceries hipermaxi 50 bs' },
		headers: { Authorization: `Bearer ${token}` }
	});
	expect(res.status()).toBe(201);

	// The visible Inbox link (phone tab bar or desktop sidebar) carries the draft count.
	await page.goto('/');
	await page.getByRole('link', { name: /^Inbox\b.*1 draft/ }).click();
	await expect(page).toHaveURL(/\/inbox$/);
	await page.getByRole('link', { name: /groceries hipermaxi 50 bs/ }).click();

	// The stub picked Groceries; 30.00 available - 50.00 spend = -20.00.
	await expect(page.getByLabel('Category')).toHaveText('Groceries');
	await expect(page.getByLabel('Amount (BOB)')).toHaveValue('50.00');
	await expect(page.getByRole('status').filter({ hasText: 'after this spend' })).toContainText('-20.00 BOB (overspent)');

	await page.getByRole('button', { name: 'Confirm' }).click();
	const panel = page.getByRole('region', { name: /Groceries is overspent by 20.00 BOB/ });
	await expect(panel).toBeVisible();
	await expect(page.getByText('Spend recorded', { exact: true })).toBeVisible();
	// No donor is preselected; only same-currency categories are offered.
	const from = page.getByRole('combobox', { name: 'Cover from' });
	await expect(from).toHaveText(/Choose a category/);
	await expect(page.getByRole('button', { name: 'Cover', exact: true })).toBeDisabled();
	await from.click();
	await expect(page.getByRole('option')).toHaveText([/Dining/]);
	await page.getByRole('option', { name: /Dining/ }).click();
	await expect(page.getByLabel('Amount', { exact: true })).toHaveValue('20.00');
	await expect(panel.getByRole('status')).toHaveText(/Dining: 100.00 BOB → 80.00 BOB · Groceries: -20.00 BOB → 0.00 BOB/);

	await page.getByRole('button', { name: 'Cover', exact: true }).click();
	await expect(page).toHaveURL(/\/inbox$/);
	await expect(page.getByText('No drafts.')).toBeVisible();

	await page.goto('/');
	await expect(available(page, 'Groceries')).toHaveText('0.00');
	await expect(available(page, 'Dining')).toHaveText('80.00');
	await expect(available(page, 'Travel')).toHaveText('0.00');
});
