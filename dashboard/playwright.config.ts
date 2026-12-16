import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
	testDir: './e2e',
	fullyParallel: false,
	workers: 1,
	reporter: 'list',
	use: {
		baseURL: 'http://127.0.0.1:4174',
		viewport: { width: 1440, height: 900 },
		trace: 'on-first-retry'
	},
	projects: [
		{
			name: 'chromium',
			use: { ...devices['Desktop Chrome'] }
		}
	],
	webServer: {
		command:
			process.platform === 'win32'
				? '..\\extent.exe dashboard --host 127.0.0.1 --port 4174 --open=false ..'
				: '../extent dashboard --host 127.0.0.1 --port 4174 --open=false ..',
		url: 'http://127.0.0.1:4174',
		reuseExistingServer: !process.env.CI,
		timeout: 60000
	}
});
