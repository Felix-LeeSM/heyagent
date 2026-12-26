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
