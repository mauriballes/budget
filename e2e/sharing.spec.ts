import { expect, test } from '@playwright/test';
import { choose, seed, signInNewUser, uniqueEmail } from './helpers';

test('invite someone to view, then let them edit, then remove them @phone', async ({ page, browser }) => {
	await signInNewUser(page, 'owner');
	await seed(page, { accounts: [{ name: 'Wallet', currency: 'BOB', starting: 5000 }], categories: [{ name: 'Food', currency: 'BOB', assign: 1000 }] });
	const context = await browser.newContext({ viewport: page.viewportSize() });
	const guest = await context.newPage();
	const { email: guestEmail } = await signInNewUser(guest, 'guest');
	const stranger = uniqueEmail('stranger');
	const people = page.getByRole('list', { name: 'People with access' });

	await page.goto('/settings');
	await page.getByLabel('Email').fill(stranger);
	await page.getByRole('button', { name: 'Create link' }).click();
	await expect(page.getByRole('alert')).toContainText(`No approved account uses ${stranger}`);
	await page.getByLabel('Email').fill(guestEmail);
	await choose(page, 'Access', 'Can view');
	await page.getByRole('button', { name: 'Create link' }).click();
	const link = (await page.getByLabel('Invitation link').textContent())!;
	await expect(people).toContainText('Can view, invited until');

	await guest.goto(link);
	await guest.getByRole('button', { name: 'Join budget' }).click();
	await expect(guest).toHaveURL('/');
	await expect(guest.getByText('View only')).toBeVisible();
	await expect(guest.getByRole('row', { name: 'Food', exact: true })).toContainText('10.00');
	await expect(guest.getByLabel('Assign to Food')).toHaveCount(0);
	await guest.goto('/accounts');
	await expect(guest.getByRole('link', { name: 'Wallet' }).last()).toBeVisible();
	await expect(guest.getByRole('button', { name: 'New account' })).toHaveCount(0);

	await page.reload();
	await page.getByRole('button', { name: `Allow editing: ${guestEmail}` }).click();
	await expect(people).toContainText('Can edit');

	await guest.goto('/');
	await expect(guest.getByText('View only')).toHaveCount(0);
	await guest.getByLabel('Assign to Food').fill('5');
	await guest.getByRole('button', { name: 'Apply to Food' }).click();
	await expect(guest.getByRole('row', { name: 'Food', exact: true }).locator('[data-label=available]')).toHaveText('15.00');
	await page.goto('/');
	await expect(page.getByRole('row', { name: 'Food', exact: true }).locator('[data-label=available]')).toHaveText('15.00');

	await page.goto('/settings');
	await page.getByRole('button', { name: `Remove ${guestEmail}` }).click();
	await expect(people).toHaveText('Only you can open this budget.');
	await guest.getByLabel('Assign to Food').fill('5');
	await guest.getByRole('button', { name: 'Apply to Food' }).click();
	await expect(guest.getByText('Nothing was saved: that page showed another budget. My budget is open now.')).toBeVisible();
	await expect(guest.getByText('No categories yet.')).toBeVisible();

	await guest.goto(link);
	await expect(guest.getByRole('heading', { name: 'This invitation is no longer valid' })).toBeVisible();
	await context.close();
});

test('someone with an account signs in from the link, sees both budgets, and can leave', async ({ page, browser }) => {
	const owner = await signInNewUser(page, 'owner2');
	const context = await browser.newContext();
	const guest = await context.newPage();
	const account = await signInNewUser(guest, 'member');
	await guest.goto('/');
	await guest.getByRole('button', { name: 'Sign out' }).click();
	await expect(guest).toHaveURL(/\/login$/);

	await page.goto('/settings');
	await page.getByLabel('Email').fill(account.email);
	await page.getByRole('button', { name: 'Create link' }).click();
	const link = (await page.getByLabel('Invitation link').textContent())!;
	await page.goto(link);
	await expect(page.getByText(`You are signed in as ${owner.email}.`)).toBeVisible();

	await guest.goto(link);
	await guest.getByLabel('Your password').fill(account.password);
	await guest.getByRole('button', { name: 'Sign in and join' }).click();
	await guest.getByRole('button', { name: 'Budget: My budget' }).click();
	const budgets = guest.getByRole('list', { name: 'Budgets' }).getByRole('listitem');
	await expect(budgets).toHaveCount(2);
	await expect(budgets.last()).toContainText(`From ${owner.email}`);

	await guest.goto('/settings');
	await guest.getByRole('button', { name: 'Leave budget' }).click();
	await guest.getByRole('button', { name: 'Leave this budget' }).click();
	await expect(guest.getByText('You left My budget')).toBeVisible();
	await expect(guest.getByText('View only')).toHaveCount(0);
	await context.close();
});
