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
	// Ready to Assign comes first; only same-currency categories follow.
	await expect(page.getByRole('option')).toHaveText([/Ready to Assign\s*870.00/, /Dining/]);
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

test('cover an overspend from Ready to Assign', async ({ page }) => {
	await signInNewUser(page, 'cover-rta');
	await seed(page, {
		accounts: [{ name: 'Checking', currency: 'BOB', starting: 100000 }],
		// A category may even be named like the pile; the two must stay distinct.
		categories: [
			{ name: 'Groceries', currency: 'BOB', assign: 3000 },
			{ name: 'Ready to Assign', currency: 'BOB', assign: 5000 }
		]
	});
	const { token } = await api(page).post<{ token: string }>('/v1/tokens', { name: 'agent' });
	const res = await page.request.post('/v1/notes', {
		data: { text: 'groceries hipermaxi 50 bs' },
		headers: { Authorization: `Bearer ${token}` }
	});
	// The agent hears the category runs short, in words it can repeat.
	const note = await res.json();
	expect(note.category).toMatchObject({ name: 'Groceries', empty: true, available_after: -2000, ready_to_assign: 92000 });
	expect(note.category.notice).toContain('overspends it by 20.00 BOB');

	await page.goto(`/inbox/${note.id}`);
	await page.getByRole('button', { name: 'Confirm' }).click();
	await page.getByRole('combobox', { name: 'Cover from' }).click();
	await expect(page.getByRole('option', { name: /Ready to Assign/ })).toHaveCount(2);
	// Keyboard: ArrowDown from the pile lands on the category of the same name.
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('combobox', { name: 'Cover from' })).toContainText('50.00');
	await page.getByRole('combobox', { name: 'Cover from' }).click();
	await page.getByRole('option', { name: /Ready to Assign\s*920\.00/ }).click();
	await expect(page.getByRole('combobox', { name: 'Cover from' })).toContainText('920.00');
	await page.getByRole('button', { name: 'Cover', exact: true }).click();
	await expect(page).toHaveURL(/\/inbox$/);

	await page.goto('/');
	await expect(available(page, 'Groceries')).toHaveText('0.00');
	await expect(page.getByRole('status', { name: 'Ready to Assign BOB' })).toContainText('900.00 BOB');
	await expect(available(page, 'Ready to Assign')).toHaveText('50.00');
});
