<script lang="ts">
	import '$lib/styles/tokens.css';
	import '$lib/styles/app.css';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack, type Snippet } from 'svelte';
	import type { LayoutData } from './$types';
	import { createDashboardContext } from '$lib/state/dashboard.svelte';
	import TopBar from '$lib/components/shell/TopBar.svelte';
	import NavRail from '$lib/components/shell/NavRail.svelte';
	import DossierModal from '$lib/components/interactive/DossierModal.svelte';

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	const ctrl = untrack(() => createDashboardContext(data.workspace, data.specimen, data.localTelemetry));

	function handleKeydown(e: KeyboardEvent) {
		const target = e.target as HTMLElement | null;
		if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)) {
			return;
		}
		if (e.key === 'Escape' && (ctrl.activeOverlay || ctrl.customDossier)) {
			ctrl.closeOverlay();
			return;
		}
		if (e.metaKey || e.ctrlKey || e.altKey) return;
		const matched = ctrl.activeData.tabs.find((t) => t.shortcut === e.key);
		if (matched) {
			ctrl.closeOverlay();
			goto(matched.href);
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="app-shell">
	<TopBar data={ctrl.activeData} extentStatus={data.extentStatus} />
	<div class="workspace-body">
		<NavRail tabs={ctrl.activeData.tabs} currentPath={page.url.pathname} />
		<main class="workspace-main">
			{@render children()}
		</main>
	</div>
	<DossierModal overlays={ctrl.activeData.overlays} />
</div>
