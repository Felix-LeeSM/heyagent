import { expect, it } from 'vitest';
import { slots } from './timeline.ts';

it('shows a completed tick and both regular slots in the week', () => {
	const person = {
		status: 'ok',
		next: '2026-01-01T08:00:00Z',
		retry: null,
		episodes: [{ date: '2026-01-01' }]
	};
	expect(slots(person, '2026-01-01', '예정')).toEqual(['완료(현지)', '예정']);
	expect(slots(person, '2026-01-04', '예정')).toEqual(['예정']);
	expect(slots(person, '2026-01-05', '예정')).toEqual([]);
	expect(slots({ ...person, status: 'paused' }, '2026-01-04', '정지')).toEqual([]);
	expect(slots({ ...person, retry: '2026-01-02T10:00:00Z' }, '2026-01-02', '재시도')).toEqual([
		'재시도'
	]);
});

it('shows immediate wakeup and honours retry without losing future slots', () => {
	const p = {
		status: 'ok',
		next: '2026-01-03T00:00:00Z',
		retry: null,
		catchup: true,
		episodes: []
	};
	const now = Date.parse('2026-01-01T08:00:00Z');
	expect(slots(p, '2026-01-01', '대기', now)).toEqual(['대기']);
	expect(slots(p, '2026-01-03', '대기', now)).toEqual(['예정']);
	expect(slots(p, '2026-01-06', '대기', now)).toEqual(['예정']);
	const backoff = { ...p, status: 'retrying', retry: '2026-01-02T02:00:00Z' };
	expect(slots(backoff, '2026-01-01', '재시도', now)).toEqual([]);
	expect(slots(backoff, '2026-01-02', '재시도', now)).toEqual(['재시도']);
});
