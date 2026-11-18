import { expect, test } from '@playwright/test';
import { api, seed, signInNewUser } from './helpers';

// Journey 6: one user's accounts, drafts, and tokens are invisible to another.

test("user B sees none of user A's data", async ({ browser }) => {
	const ctxA = await browser.newContext();
	const a = await ctxA.newPage();
	await signInNewUser(a, 'alice');
	const { accounts } = await seed(a, {
		accounts: [{ name: 'Alice checking', currency: 'BOB', starting: 70000 }],
		categories: [{ name: 'Alice groceries', currency: 'BOB', assign: 1000 }]
	});
	const { token } = await api(a).post<{ token: string }>('/v1/tokens', { name: 'alice-agent' });
	await a.request.post('/v1/notes', { data: { text: 'alice lunch 40 bs' }, headers: { Authorization: `Bearer ${token}` } });

	const ctxB = await browser.newContext();
	const b = await ctxB.newPage();
	await signInNewUser(b, 'bob');

	await b.goto('/');
	await expect(b.getByText('No categories yet.')).toBeVisible();
	await expect(b.getByRole('status', { name: 'Ready to Assign BOB' })).toContainText('0.00 BOB');

	await b.goto('/inbox');
	await expect(b.getByText('No drafts.')).toBeVisible();

	await b.goto(`/accounts/${accounts['Alice checking']}`);
	await expect(b.getByText('Account not found.')).toBeVisible();
	expect((await b.request.get(`/v1/accounts/${accounts['Alice checking']}/transactions`)).status()).toBe(404);

	await b.goto('/settings');
	await expect(b.getByRole('list', { name: 'Agent tokens' })).toHaveText('No tokens yet.');

	// Alice's token writes only as Alice.
	await b.request.post('/v1/notes', { data: { text: 'via alice token 10 bs' }, headers: { Authorization: `Bearer ${token}` } });
	expect(await api(b).get('/v1/drafts')).toEqual([]);

	await ctxA.close();
	await ctxB.close();
});
