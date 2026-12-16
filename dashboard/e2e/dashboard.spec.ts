import { expect, test } from '@playwright/test';

test.describe('Extent Svalbard Control Plane', () => {
	test('loads live workspace by default, toggles to specimen, and navigates all routes', async ({ page }) => {
		await page.goto('/');
		const modeBtn = page.getByRole('button', { name: /Data mode/i });
		await expect(modeBtn).toContainText('LIVE');
		await expect(page.getByText(/Runtimes:/i)).toBeVisible();
		await expect(page.getByText(/sveltekit/i)).toBeVisible();

		await modeBtn.click();
		await expect(modeBtn).toContainText('SPECIMEN');
		await expect(page.getByText('/api/orders/{id}', { exact: true })).toBeVisible();

		await page.locator('nav.rail-nav').getByRole('link', { name: /Measurements/ }).click();
		await expect(page.getByRole('heading', { name: 'Measurements', level: 1 })).toBeVisible();

		await page.locator('nav.rail-nav').getByRole('link', { name: /Audit & Score/ }).click();
		await expect(page.getByRole('heading', { name: 'Audit & Score', level: 1 })).toBeVisible();

		await page.keyboard.press('0');
		await expect(page).toHaveURL(/\/architecture$/);
		await expect(page.getByRole('heading', { name: 'Architecture', level: 1 })).toBeVisible();

		await page.keyboard.press('1');
		await expect(page).toHaveURL(/\/$/);
	});

	test('runs real extent report --local and reactively updates overview, measurements, and soak', async ({ page }) => {
		await page.goto('/methods');

		await page.getByLabel('Service').fill('dashboard-e2e');
		await page.getByLabel(/Target URL/i).fill('http://127.0.0.1:4174/');
		await page.getByLabel('Soak').fill('1s');
		await page.getByLabel('Concurrency').fill('2');

		await page.getByRole('button', { name: 'extent report --local' }).click();
		await expect(page.locator('.console')).toContainText('extent.report/v1', { timeout: 25000 });

		await page.keyboard.press('1');
		await expect(page).toHaveURL(/\/$/);
		await expect(page.locator('header.topbar')).toContainText('dashboard-e2e');
		await expect(page.locator('header.topbar')).toContainText('live-cli');

		await page.keyboard.press('6');
		await expect(page).toHaveURL(/\/soak$/);
		await expect(page.getByRole('heading', { name: 'Sustained Soak Performance', level: 1 })).toBeVisible();
		await expect(page.locator('.strip-wrap')).toContainText('2xx');
	});

	test('runs audit cardinality and gates mutating commands behind confirmation', async ({ page, request }) => {
		const wsResp = await request.get('/api/extent/workspace');
		expect(wsResp.status()).toBe(200);
		const wsJson = await wsResp.json();
		expect(wsJson.extentStatus.available).toBe(true);

		await page.goto('/audit');
		await page.getByRole('button', { name: 'Run extent cardinality' }).click();
		await expect(page.locator('.cli-strip')).toContainText('extent.cardinality/v1', { timeout: 15000 });

		await page.goto('/methods');
		await page.getByRole('button', { name: 'extent apply', exact: true }).click();
		const confirmBar = page.getByRole('alert');
		await expect(confirmBar).toBeVisible();
		await expect(confirmBar).toContainText('Confirm mutating action: extent apply');
		await page.getByRole('button', { name: 'Cancel' }).click();
		await expect(confirmBar).toBeHidden();
	});

	test('opens and closes warning, daemon, and span dossier modals in specimen mode', async ({ page }) => {
		await page.goto('/');
		await page.getByRole('button', { name: /Data mode/i }).click();

		await page.getByRole('button', { name: /Full warning text/i }).click();
		const dialog = page.getByRole('dialog');
		await expect(dialog).toBeVisible();
		await expect(dialog).toContainText('Loki evidence query failed');
		await page.keyboard.press('Escape');
		await expect(dialog).toBeHidden();

		await page.locator('g.clickable').first().click();
		await expect(dialog).toContainText('OpenTelemetry Collector');
		await page.getByRole('button', { name: /CLOSE/i }).click();
		await expect(dialog).toBeHidden();

		await page.goto('/traces');
		await page.getByRole('button', { name: /Data mode/i }).click();
		await page.getByRole('button', { name: /SELECT order_items/i }).click();
		await expect(dialog).toContainText('SPAN AUDIT');
	});

	test('runs real extent report --browser and renders Layer 2 Network, Layer 7 Web Vitals, and Layer 8 Apdex', async ({ page }) => {
		const pageErrors: string[] = [];
		page.on('pageerror', (err) => pageErrors.push(err.message));

		await page.goto('/methods');
		await page.getByLabel('Service').fill('browser-vitals-e2e');
		await page.getByLabel(/Target URL/i).fill('http://127.0.0.1:4174/');
		await page.getByLabel('Soak').fill('1s');

		await page.getByRole('button', { name: 'extent report --browser', exact: true }).click();
		await expect(page.locator('.console')).toContainText('extent.report/v1', { timeout: 45000 });

		await page.keyboard.press('1');
		await expect(page).toHaveURL(/\/$/);
		await expect(page.getByText('Browser Web Vitals (Layer 7)')).toBeVisible();
		await expect(page.locator('.vitals-grid')).toContainText('LCP');
		await expect(page.locator('.vitals-grid')).toContainText('ms');
		await expect(page.locator('.net-kpis')).toContainText('ms');
		await expect(page.locator('.layers-grid')).toContainText('Apdex');
		expect(pageErrors).toEqual([]);
	});
});
