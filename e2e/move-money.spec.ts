import { expect, test, type Page } from '@playwright/test';
import { api, available, seed, signInNewUser, TODAY } from './helpers';

async function pick(page: Page, label: string, option: RegExp) {
	await page.getByRole('combobox', { name: label }).click();
	await page.getByRole('option', { name: option }).click();
}

test('move money between categories and Ready to Assign from the plan @phone', async ({ page }) => {
	await signInNewUser(page, 'move');
	const { accounts, categories } = await seed(page, {
		accounts: [
			{ name: 'Bank', currency: 'BOB', starting: 100000 },
			{ name: 'Dollars', currency: 'USD', starting: 5000 }
		],
		categories: [
			{ name: 'Savings', currency: 'BOB', assign: 40000 },
			{ name: 'Dining', currency: 'BOB', assign: 10000 },
			{ name: 'Taxi', currency: 'BOB' },
			{ name: 'Travel', currency: 'USD' }
		]
	});
	await api(page).post('/v1/transactions', { account_id: accounts.Bank, category_id: categories.Taxi, amount: -6550, date: TODAY });
	await page.goto('/');
	const rta = page.getByRole('status', { name: 'Ready to Assign BOB' });
	await expect(rta).toContainText('500.00 BOB');

	await page.getByRole('button', { name: 'Add money to Taxi: -65.50 available' }).click();
	const add = page.getByRole('dialog', { name: 'Add money: Taxi' });
	await expect(add.getByRole('textbox', { name: 'Amount (BOB)' })).toHaveValue('65.50');
	await page.getByRole('combobox', { name: 'Take from' }).click();
	await expect(page.getByRole('option')).toHaveText([/Ready to Assign\s*500\.00/, /Savings/, /Dining/]);
	await page.getByRole('option', { name: /Dining/ }).click();
	await expect(add.getByRole('status')).toHaveText(/Dining\s*100\.00 → 34\.50\s*Taxi\s*-65\.50 → 0\.00/);
	await add.getByRole('button', { name: 'Move money' }).click();
	await expect(add).toHaveCount(0);
	await expect(available(page, 'Taxi')).toHaveText('0.00');
	await expect(available(page, 'Dining')).toHaveText('34.50');
	await expect(rta).toContainText('500.00 BOB');

	const savings = page.getByRole('button', { name: /^Move money from Savings/ });
	const move = page.getByRole('dialog', { name: 'Move money: Savings' });
	await savings.click();
	await expect(move.getByRole('textbox', { name: 'Amount (BOB)' })).toHaveValue('400.00');
	await move.getByRole('textbox', { name: 'Amount (BOB)' }).fill('150');
	await pick(page, 'Move to', /Dining/);
	await move.getByRole('button', { name: 'Move money' }).click();
	await expect(move).toHaveCount(0);
	await expect(available(page, 'Savings')).toHaveText('250.00');
	await expect(available(page, 'Dining')).toHaveText('184.50');

	await savings.click();
	await move.getByRole('textbox', { name: 'Amount (BOB)' }).fill('50');
	await pick(page, 'Move to', /Ready to Assign/);
	await move.getByRole('button', { name: 'Move money' }).click();
	await expect(available(page, 'Savings')).toHaveText('200.00');
	await expect(rta).toContainText('550.00 BOB');

	await savings.click();
	await move.getByRole('tab', { name: 'Bring in' }).click();
	await move.getByRole('textbox', { name: 'Amount (BOB)' }).fill('25');
	await pick(page, 'Take from', /Ready to Assign/);
	await move.getByRole('button', { name: 'Move money' }).click();
	await expect(available(page, 'Savings')).toHaveText('225.00');
	await expect(rta).toContainText('525.00 BOB');
});
