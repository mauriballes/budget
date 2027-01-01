import { defineConfig, devices } from '@playwright/test';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const APP_PORT = 8181;
const STUB_PORT = 8191;
const dataDir = join(tmpdir(), `budget-e2e-${APP_PORT}`);
const app = process.env.E2E_BINARY ?? 'go run .';

export const ADMIN_EMAIL = 'admin@e2e.test';
export const ADMIN_PASSWORD = 'admin-pass-1';

export default defineConfig({
	testDir: 'e2e',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
	use: {
		baseURL: `http://127.0.0.1:${APP_PORT}`,
		timezoneId: 'America/La_Paz',
		trace: 'retain-on-failure'
	},
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] } },
		{ name: 'phone', use: { ...devices['Pixel 7'] }, grep: /@phone/ }
	],
	webServer: [
		{
			command: `node e2e/jev-stub.mjs ${STUB_PORT}`,
			port: STUB_PORT,
			reuseExistingServer: false
		},
		{
			command: `rm -rf ${dataDir} && ${app} migrate --force && echo ${ADMIN_PASSWORD} | ${app} set-up-admin && ${app}`,
			url: `http://127.0.0.1:${APP_PORT}/healthz`,
			reuseExistingServer: false,
			timeout: 120_000,
			env: {
				PORT: String(APP_PORT),
				SERVER_PORT: String(APP_PORT),
				APP_URL: `http://127.0.0.1:${APP_PORT}`,
				APP_KEY: 'base64:Cu95C7t/sCN3hAxsvkUbzRLHKdvZ0FSI/t8W8GpnMFo=',
				DATA_DIR: dataDir,
				ADMIN_EMAIL,
				SESSION_SECRET: 'e2e',
				JEV_BASE_URL: `http://127.0.0.1:${STUB_PORT}`
			}
		}
	]
});
