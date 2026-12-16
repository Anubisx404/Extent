import { existsSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { applyCapabilityResult } from '$lib/domain/hydrate';
import type { DashboardData } from '$lib/domain/types';
import { buildLiveWorkspaceBase } from '$lib/domain/workspaceClient';
import { resolveExtentRepo, runExtentCapability } from './extentCli';
import { loadDashboardData } from './reportRepository';
import { SPECIMEN_DASHBOARD } from './specimen';

export interface WorkspaceLoadOptions {
	reportPath?: string;
	binOverride?: string;
	repoOverride?: string;
}

export async function loadInitialWorkspace(opts: WorkspaceLoadOptions = {}): Promise<DashboardData> {
	const trimmedReport = opts.reportPath?.trim();
	if (trimmedReport) {
		const loaded = await loadDashboardData(trimmedReport);
		if (loaded.dataOrigin === 'report-file') {
			return loaded;
		}
	}

	const repo = resolveExtentRepo(opts.repoOverride);
	const repoName = path.basename(repo) || 'extent';

	let base = buildLiveWorkspaceBase(repoName);

	const [scanRes, cardRes] = await Promise.all([
		runExtentCapability('scan', { binOverride: opts.binOverride, repoOverride: repo }),
		runExtentCapability('cardinality', { binOverride: opts.binOverride, repoOverride: repo })
	]);

	if (scanRes.data) {
		base = applyCapabilityResult(base, scanRes);
	}
	if (cardRes.data) {
		base = applyCapabilityResult(base, cardRes);
	}

	const collectorPath = path.join(repo, 'otel-collector.yml');
	if (existsSync(collectorPath)) {
		try {
			base.architecture.collectorYaml = await readFile(collectorPath, 'utf-8');
		} catch {
			base.architecture.collectorYaml = SPECIMEN_DASHBOARD.architecture.collectorYaml;
		}
	}

	return base;
}
