import type { CpuFrame, PoolFrame, RulerFrame } from './types';

export const CPU_FRAMES: CpuFrame[] = [
	{ id: 't1', containerPct: 0.34, hostPct: 0.61 },
	{ id: 't2', containerPct: 0.42, hostPct: 0.66 },
	{ id: 't3', containerPct: 0.51, hostPct: 0.73 },
	{ id: 't4', containerPct: 0.38, hostPct: 0.64 }
];

export const POOL_FRAMES: PoolFrame[] = [
	{ id: 'elevated', active: 10, idle: 0, waiting: 3 },
	{ id: 'saturated', active: 10, idle: 0, waiting: 5 },
	{ id: 'draining', active: 9, idle: 1, waiting: 1 },
	{ id: 'nominal', active: 8, idle: 2, waiting: 0 }
];

export const RULER_FRAMES: RulerFrame[] = [
	{ id: '1', httpMs: 412.6, dbMs: 287.0 },
	{ id: '2', httpMs: 468.2, dbMs: 329.4 },
	{ id: '3', httpMs: 384.1, dbMs: 251.8 }
];

export const SIGNAL_STAGE_COUNT = 3;
