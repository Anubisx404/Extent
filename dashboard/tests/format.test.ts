import { describe, expect, it } from 'vitest';
import { dumbbellPercent, formatMs, formatPercent, formatShare, logScalePercent } from '../src/lib/domain/format';

describe('format utilities', () => {
	it('computes log-scale percentage across 1ms..1000ms', () => {
		expect(logScalePercent(1)).toBe(0);
		expect(logScalePercent(10)).toBeCloseTo(33.333, 2);
		expect(logScalePercent(100)).toBeCloseTo(66.667, 2);
		expect(logScalePercent(1000)).toBe(100);
		expect(logScalePercent(0.5)).toBe(0);
		expect(logScalePercent(5000)).toBe(100);
	});

	it('formats milliseconds, percentages, and shares safely', () => {
		expect(formatMs(412.64)).toBe('412.6 ms');
		expect(formatPercent(0.34)).toBe('34%');
		expect(formatShare(186.4, 412.6)).toBe('45%');
		expect(formatShare(10, 0)).toBe('0%');
	});

	it('maps dumbbell ratios onto -10%..+50% scale', () => {
		expect(dumbbellPercent(-0.1)).toBe(0);
		expect(dumbbellPercent(0)).toBeCloseTo(16.667, 2);
		expect(dumbbellPercent(0.5)).toBe(100);
		expect(dumbbellPercent(0.9)).toBe(100);
	});
});
