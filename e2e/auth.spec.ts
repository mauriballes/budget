import { expect, test } from '@playwright/test';
import { ADMIN, signInNewUser, uniqueEmail } from './helpers';

async function register(page: import('@playwright/test').Page, email: string) {
	await page.goto('/login');
	await page.getByRole('tab', { name: 'Register' }).click();
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password').fill('password-123');
	await page.getByRole('button', { name: 'Register' }).click();
	await expect(page.getByRole('status')).toHaveText('Registered. Wait for admin approval.');
}

async function signIn(page: import('@playwright/test').Page, email: string, password = 'password-123') {
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
}

async function adminActs(browser: import('@playwright/test').Browser, email: string, action: 'Approve' | 'Reject' | 'Suspend' | 'Restore') {
	const ctx = await browser.newContext();
	const page = await ctx.newPage();
	await signIn(page, ADMIN.email, ADMIN.password);
	await page.getByRole('link', { name: 'Admin' }).click();
	await expect(page.getByRole('status', { name: /Ready to Assign/ })).toHaveCount(0);
	const row = page.getByRole('row', { name: email });
	await row.getByRole('button', { name: action }).click();
	await expect(row).toContainText({ Approve: 'active', Reject: 'rejected', Suspend: 'suspended', Restore: 'active' }[action]);
	await ctx.close();
}

test('a new user waits for approval, then signs in', async ({ page, browser }) => {
	const email = uniqueEmail('pending');
	await register(page, email);

	await signIn(page, email);
	await expect(page.getByRole('alert')).toHaveText('An admin has not approved your account yet.');

	await adminActs(browser, email, 'Approve');

	await signIn(page, email);
	await expect(page).toHaveURL('/');
	await expect(page.getByRole('status', { name: 'Ready to Assign BOB' })).toContainText('0.00 BOB');
});

test('a rejected user cannot sign in', async ({ page, browser }) => {
	const email = uniqueEmail('rejected');
	await register(page, email);
	await adminActs(browser, email, 'Reject');

	await signIn(page, email);
	await expect(page.getByRole('alert')).toHaveText('An admin rejected your account.');
	await expect(page).toHaveURL(/\/login$/);
});

test('a suspended user is signed out until an admin restores the account', async ({ page, browser }) => {
	const user = await signInNewUser(page, 'suspended');
	await page.goto('/');
	await expect(page.getByRole('link', { name: 'Admin' })).toHaveCount(0);

	await adminActs(browser, user.email, 'Suspend');
	await page.goto('/accounts');
	await expect(page).toHaveURL(/\/login$/);
	await signIn(page, user.email);
	await expect(page.getByRole('alert')).toHaveText('An admin suspended your account.');

	await adminActs(browser, user.email, 'Restore');
	await signIn(page, user.email);
	await expect(page).toHaveURL('/accounts');
});

test('signed-out visits land on the login page', async ({ page }) => {
	await page.goto('/inbox');
	await expect(page).toHaveURL(/\/login$/);
});

test('change password in Settings, then sign in with the new one', async ({ page }) => {
	const user = await signInNewUser(page, 'pw');

	await page.goto('/settings');
	await page.getByLabel('Current password').fill(user.password);
	await page.getByLabel('New password', { exact: true }).fill('fresh-pass-456');
	await page.getByLabel('Confirm new password').fill('fresh-pass-45');
	await expect(page.getByRole('alert')).toHaveText('Passwords do not match.');
	await expect(page.getByRole('button', { name: 'Change password' })).toBeDisabled();
	await page.getByLabel('Confirm new password').fill('fresh-pass-456');
	await page.getByRole('button', { name: 'Change password' }).click();
	await expect(page.getByText('Password changed')).toBeVisible();

	await page.getByRole('button', { name: 'Sign out' }).click();
	await signIn(page, user.email, user.password);
	await expect(page.getByRole('alert')).toHaveText('Wrong email or password.');
	await signIn(page, user.email, 'fresh-pass-456');
	await expect(page).toHaveURL('/');
});
