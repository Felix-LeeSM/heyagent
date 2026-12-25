import { expect, it } from 'vitest';
import { addDaysIso, diffDaysIso, mondayOfIso } from './dates';

it('윤년과 연말을 넘어 날짜를 계산한다', () => {
	expect(addDaysIso('2024-02-28', 1)).toBe('2024-02-29');
	expect(diffDaysIso('2026-12-30', '2027-01-02')).toBe(3);
	expect(mondayOfIso('2027-01-03')).toBe('2026-12-28');
});
