export function logScalePercent(ms: number, maxDecades = 3): number {
	if (!Number.isFinite(ms) || ms <= 1) return 0;
	const pct = (Math.log10(ms) / maxDecades) * 100;
	return Math.max(0, Math.min(100, pct));
}

export function formatMs(ms: number): string {
	if (!Number.isFinite(ms)) return '0.0 ms';
	return `${ms.toFixed(1)} ms`;
}

export function formatPercent(ratio: number): string {
	if (!Number.isFinite(ratio)) return '0%';
	return `${Math.round(ratio * 100)}%`;
}

export function formatShare(part: number, total: number): string {
	if (!Number.isFinite(part) || !Number.isFinite(total) || total <= 0) return '0%';
	return `${Math.round((part / total) * 100)}%`;
}

export function dumbbellPercent(ratio: number, lo = -0.1, hi = 0.5): number {
	if (!Number.isFinite(ratio) || hi <= lo) return 0;
	const clamped = Math.max(lo, Math.min(hi, ratio));
	return ((clamped - lo) / (hi - lo)) * 100;
}
