import { expect, request, test, type APIRequestContext, type Page } from '@playwright/test';

export const ADMIN = { email: 'admin@e2e.test', password: 'admin-pass-1' };
export const MONTH = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/La_Paz' }).format(new Date()).slice(0, 7);
export const TODAY = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/La_Paz' }).format(new Date());
export const dayText = (date: string) =>
	new Intl.DateTimeFormat('en-US', { dateStyle: 'medium', timeZone: 'UTC' }).format(new Date(`${date}T00:00:00Z`));

let n = 0;
export const uniqueEmail = (tag: string) => `${tag}-${Date.now()}-${process.pid}-${n++}@e2e.test`;

export async function xsrf(req: APIRequestContext) {
	const find = async () => (await req.storageState()).cookies.find((c) => c.name === 'XSRF-TOKEN')?.value;
	if (!(await find())) await req.get('/');
	return decodeURIComponent((await find()) ?? '');
}

async function call<T>(req: APIRequestContext, method: 'GET' | 'POST' | 'DELETE', path: string, data?: unknown, headers?: Record<string, string>) {
	if (method !== 'GET') headers = { 'X-XSRF-TOKEN': await xsrf(req), ...headers };
	const res = await req.fetch(path, { method, data, headers });
	const text = await res.text();
	if (!res.ok()) throw new Error(`${method} ${path} -> ${res.status()}: ${text}`);
	return (text ? JSON.parse(text) : null) as T;
}

export function api(page: Page) {
	const req = page.request;
	return {
		get: <T = any>(path: string) => call<T>(req, 'GET', path),
		post: <T = any>(path: string, data: unknown = {}, headers?: Record<string, string>) => call<T>(req, 'POST', path, data, headers),
		del: (path: string) => call(req, 'DELETE', path)
	};
}

export async function signInAdmin(req: APIRequestContext) {
	const res = await req.post('/v1/auth/register', { data: ADMIN, headers: { 'X-XSRF-TOKEN': await xsrf(req) } });
	if (!res.ok() && res.status() !== 409) throw new Error(`admin register ${res.status()}`);
	await call(req, 'POST', '/v1/auth/login', ADMIN);
}

export async function approve(userId: number) {
	const admin = await request.newContext({ baseURL: test.info().project.use.baseURL });
	await signInAdmin(admin);
	await call(admin, 'POST', `/v1/admin/users/${userId}/approve`);
	await admin.dispose();
}

export async function signInNewUser(page: Page, tag: string) {
	const user = { email: uniqueEmail(tag), password: 'password-123' };
	const created = await api(page).post<{ id: number }>('/v1/auth/register', user);
	await approve(created.id);
	await api(page).post('/v1/auth/login', user);
	return user;
}

export async function seed(
	page: Page,
	opts: {
		accounts: { name: string; type?: string; currency: string; starting: number }[];
		categories: { name: string; currency: string; assign?: number }[];
	}
) {
	const a = api(page);
	const accounts: Record<string, number> = {};
	for (const acct of opts.accounts) {
		const r = await a.post<{ id: number }>('/v1/accounts', {
			name: acct.name,
			type: acct.type ?? 'checking',
			currency: acct.currency,
			starting_balance: acct.starting,
			date: `${MONTH}-01`
		});
		accounts[acct.name] = r.id;
	}
	const group = await a.post<{ id: number }>('/v1/category-groups', { name: 'Everyday' });
	const categories: Record<string, number> = {};
	for (const c of opts.categories) {
		const r = await a.post<{ id: number }>('/v1/categories', { group_id: group.id, name: c.name, currency: c.currency });
		categories[c.name] = r.id;
		if (c.assign) await a.post('/v1/assign', { category_id: r.id, month: MONTH, amount: c.assign });
	}
	return { accounts, categories };
}

export const available = (page: Page, category: string) =>
	page.getByRole('row', { name: category, exact: true }).locator('[data-label=available]');

export async function choose(page: Page, label: string, option: string) {
	await page.getByLabel(label, { exact: true }).click();
	await page.getByRole('option', { name: option, exact: true }).click();
	await expect(page.getByRole('listbox')).toBeHidden();
}
