import { describe, expect, it } from 'vitest';
import { describeWorldRuntime, type WorldRuntimeInput } from './worldStatus';

const NOW = Date.parse('2026-12-02T09:00:00Z');

const BASE: WorldRuntimeInput = {
	scheduler: 'active',
	workerEnabled: true,
	paused: false,
	spent: 100_000,
	held: 0,
	limit: 5_000_000,
	lastActive: '2026-11-30T09:00:00Z',
	now: NOW
};

describe('describeWorldRuntime', () => {
	it.each([
		{
			name: 'active and healthy',
			patch: {},
			want: { autoTickRunning: true, tone: 'ok', badge: '자동 진행 중', idleDaysLeft: 12 }
		},
		{
			name: 'active scheduler but worker disabled',
			patch: { workerEnabled: false },
			want: { autoTickRunning: false, tone: 'err', badge: '자동 처리 꺼짐', idleDaysLeft: 12 }
		},
		{
			name: 'active scheduler but paused in settings',
			patch: { paused: true },
			want: { autoTickRunning: false, tone: 'warn', badge: '일시중지됨', idleDaysLeft: 12 }
		},
		{
			name: 'worker disabled takes precedence over paused',
			patch: { workerEnabled: false, paused: true },
			want: { autoTickRunning: false, tone: 'err', badge: '자동 처리 꺼짐', idleDaysLeft: 12 }
		},
		{
			name: 'budget reached with held amount',
			patch: { spent: 4_500_000, held: 500_000 },
			want: { autoTickRunning: false, tone: 'warn', badge: '예산 보류', idleDaysLeft: 12 }
		},
		{
			name: 'zero budget limit',
			patch: { spent: 0, held: 0, limit: 0 },
			want: { autoTickRunning: false, tone: 'warn', badge: '예산 보류', idleDaysLeft: 12 }
		},
		{
			name: 'awaiting first login',
			patch: { scheduler: 'awaiting_first_login', lastActive: null },
			want: { autoTickRunning: false, tone: 'info', badge: '첫 로그인 대기', idleDaysLeft: 14 }
		},
		{
			name: 'paused idle after 14 days',
			patch: { scheduler: 'paused_idle', lastActive: '2026-11-10T09:00:00Z' },
			want: { autoTickRunning: false, tone: 'warn', badge: '휴면 정지', idleDaysLeft: 0 }
		},
		{
			name: 'active scheduler past 14 idle days awaits pause transition',
			patch: { scheduler: 'active', lastActive: '2026-11-10T09:00:00Z' },
			want: { autoTickRunning: false, tone: 'warn', badge: '휴면 대기', idleDaysLeft: 0 }
		}
	])('$name', ({ patch, want }) => {
		const status = describeWorldRuntime({ ...BASE, ...patch });
		expect(status.autoTickRunning).toBe(want.autoTickRunning);
		expect(status.tone).toBe(want.tone);
		expect(status.badge).toBe(want.badge);
		expect(status.idleDaysLeft).toBe(want.idleDaysLeft);
	});
});
