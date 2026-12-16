import { SPECIMEN_DASHBOARD } from '$lib/domain/specimen';
import type { DashboardData, ExtentStatus } from '$lib/domain/types';
import {
	buildLiveWorkspaceBase,
	hydrateWorkspaceResponse,
	type WorkspaceApiPayload
} from '$lib/domain/workspaceClient';
import type { LayoutLoad } from './$types';

export const ssr = false;
export const prerender = false;

export const load: LayoutLoad = async ({ fetch }) => {
	const specimen = JSON.parse(JSON.stringify(SPECIMEN_DASHBOARD)) as DashboardData;
	try {
		const res = await fetch('/api/extent/workspace');
		if (res.ok) {
			const payload = (await res.json()) as WorkspaceApiPayload;
			const hydrated = hydrateWorkspaceResponse(payload);
			return {
				workspace: hydrated.workspace,
				specimen,
				extentStatus: hydrated.extentStatus,
				localTelemetry: hydrated.localTelemetry
			};
		}
	} catch {}

	const fallbackStatus: ExtentStatus = {
		available: false,
		binaryPath: '',
		repoPath: '',
		version: '',
		commit: '',
		go: '',
		os: '',
		arch: '',
		capabilities: [],
		mutatingCapabilities: []
	};

	return {
		workspace: buildLiveWorkspaceBase('extent'),
		specimen,
		extentStatus: fallbackStatus,
		localTelemetry: null
	};
};
