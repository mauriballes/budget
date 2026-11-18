import { defineConfig, devices } from '@playwright/test';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

// E2E runs against the real Go binary (UI embedded from internal/static/dist,
// so run `npm run build` first; `npm run test:e2e` does). Each run gets a fresh
// SQLite dir, and Jev is a local stub. Set E2E_BINARY to a prebuilt binary (CI);
// otherwise `go run` compiles the current tree.
const APP_PORT = 8181;
const STUB_PORT = 8191;
const dataDir = join(tmpdir(), `budget-e2e-${APP_PORT}`);
const app = process.env.E2E_BINARY ?? 'go run ./cmd/app';

export const ADMIN_EMAIL = 'admin@e2e.test';

export default defineConfig({
	testDir: 'e2e',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
	use: {
		baseURL: `http://127.0.0.1:${APP_PORT}`, // keep in sync with e2e/helpers.ts BASE
		trace: 'retain-on-failure'
	},
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] } },
		// The daily loop happens on a phone: inbox, confirm, cover.
		{ name: 'phone', use: { ...devices['Pixel 7'] }, grep: /@phone/ }
	],
	webServer: [
		{
			command: `node e2e/jev-stub.mjs ${STUB_PORT}`,
			port: STUB_PORT,
			reuseExistingServer: false
		},
		{
			command: `rm -rf ${dataDir} && ${app}`,
			cwd: '..',
			url: `http://127.0.0.1:${APP_PORT}/healthz`,
			reuseExistingServer: false,
			timeout: 120_000,
			env: {
				PORT: String(APP_PORT),
				DATA_DIR: dataDir,
				ADMIN_EMAIL,
				SESSION_SECRET: 'e2e',
				TYPESAFE_API_KEY: 'e2e-dummy', // the Jev client refuses to call without a key
				JEV_BASE_URL: `http://127.0.0.1:${STUB_PORT}`
			}
		}
	]
});
