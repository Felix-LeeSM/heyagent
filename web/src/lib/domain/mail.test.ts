import { describe, expect, it } from 'vitest';
import {
	cityTimeLine,
	filterCities,
	filterNotifications,
	filterPoolPeople,
	formatArrivalLabel,
	formatCountryCity,
	formatLocalTime,
	formatPartnerMeta,
	formatTimeDiffFromSeoul,
	joinSentenceSpace,
	normalizeManualWord,
	normalizeProfile,
	normalizeSelectedWord,
	noteKindBadge,
	type Penpal,
	POOL_PAGE_SIZE,
	paginateItems,
	splitParagraphs,
	validateProfileInterests
} from './mail.ts';

const samplePeople: Penpal[] = [
	{
		id: 'haruka',
		name: 'はるか',
		city: '도쿄',
		zone: 'Asia/Tokyo',
		distance: 1150,
		pace: '반나절~하루',
		language: 'ja',
		status: '퇴근길 편의점',
		traits: ['담백함', '반말'],
		about: '소개',
		favourite: false
	},
	{
		id: 'sam',
		name: 'Sam',
		city: 'London',
		zone: 'Europe/London',
		distance: 8860,
		pace: '하루~이틀',
		language: 'en',
		status: 'Rainy afternoon',
		traits: ['장난기'],
		about: 'About',
		favourite: true
	}
];

describe('domain/mail', () => {
	it('computes explicit-timestamp local time and Seoul offset including DST', () => {
		expect(formatLocalTime('Asia/Tokyo', '2026-12-02T12:15:00Z')).toBe('21:15');
		expect(formatTimeDiffFromSeoul('Asia/Tokyo', '2026-12-02T12:15:00Z')).toBe('시차 없음');
		expect(formatTimeDiffFromSeoul('Europe/London', '2026-12-02T12:15:00Z')).toBe('-9시간');
		expect(formatTimeDiffFromSeoul('Europe/London', '2026-07-02T12:15:00Z')).toBe('-8시간');
	});

	it('filters pool people by language and splits paragraphs cleanly', () => {
		expect(filterPoolPeople(samplePeople, 'all').map((p) => p.id)).toEqual(['haruka', 'sam']);
		expect(filterPoolPeople(samplePeople, 'ja').map((p) => p.id)).toEqual(['haruka']);
		expect(filterPoolPeople(samplePeople, 'en').map((p) => p.id)).toEqual(['sam']);
		expect(splitParagraphs('첫 문단\n\n둘째 문단\n  \n셋째 문단')).toEqual([
			'첫 문단',
			'둘째 문단',
			'셋째 문단'
		]);
		expect(splitParagraphs('')).toEqual([]);
	});

	it('normalizes profiles, validates interest limits, and maps semantic note badges', () => {
		expect(normalizeProfile({ handle: 'hana' }).interests).toEqual([]);
		const nameKey = 'display_name';
		expect(normalizeProfile({ [nameKey]: '민수' }).display_name).toBe('민수');
		expect(filterCities('').length).toBe(8);
		expect(filterCities('', 3).length).toBe(3);
		expect(filterCities('서').map((c) => c.name)).toContain('서울');
		expect(filterCities('일본').map((c) => c.name)).toContain('도쿄');
		expect(filterCities('  TOKYO  ').map((c) => c.name)).toEqual(['도쿄']);
		expect(filterCities('없는도시xyz')).toEqual([]);
		expect(validateProfileInterests(['독서'], '요리').nextInterests).toEqual(['독서', '요리']);
		expect(validateProfileInterests([], 'rock, jazz').nextInterests).toEqual(['rock, jazz']);
		expect(validateProfileInterests(Array(20).fill('a'), 'b').error).not.toBe('');
		expect(noteKindBadge('correction')).toEqual({ label: '표현 다듬기', tone: 'accent' });
		expect(noteKindBadge('nuance')).toEqual({ label: '어감 노트', tone: 'info' });
		expect(noteKindBadge('vocab')).toEqual({ label: '내 단어', tone: 'ok' });
		expect(normalizeManualWord('  木漏れ日  ')).toBe('木漏れ日');
		expect(normalizeManualWord('a\nb')).toBe('');
		expect(normalizeManualWord('あ'.repeat(121))).toBe('');
		expect(normalizeSelectedWord(' ran into ', 'I ran into a friend.')).toBe('ran into');
		expect(normalizeSelectedWord('missing', 'I ran into a friend.')).toBe('');
		expect(joinSentenceSpace('おはよう。', 'ja')).toBe('');
		expect(joinSentenceSpace('おはよう…', 'ja')).toBe(' ');
		expect(joinSentenceSpace('Hello.', 'en')).toBe(' ');
	});

	it('filters unread notices and formats arrival labels', () => {
		const items = [
			{
				id: '1',
				read: true,
				kind: 'delivered',
				persona: 'haruka',
				created: '2026-12-02T00:00:00Z'
			},
			{ id: '2', read: false, kind: 'delayed', persona: 'sam', created: '2026-12-02T01:00:00Z' }
		];
		expect(filterNotifications(items, 'unread').map((n) => n.id)).toEqual(['2']);
		expect(
			formatArrivalLabel({
				personaId: 'sam',
				name: 'Sam',
				preview: '',
				unread: 0,
				state: 'delayed'
			})
		).toBe('답장이 평소보다 조금 늦어지고 있어요');
	});

	it('formats country with city and paginates pool items cleanly', () => {
		expect(formatCountryCity('영국', '글래스고')).toBe('영국 글래스고');
		expect(formatCountryCity('', '도쿄')).toBe('도쿄');
		expect(formatCountryCity('일본', '')).toBe('일본');
		expect(cityTimeLine('ja', '아오모리', 'Asia/Tokyo', '2026-12-02T12:15:00Z', '일본')).toBe(
			'일본어 · 일본 아오모리 21:15'
		);
		expect(
			formatPartnerMeta('글래스고', 8650, 'Europe/London', '2026-12-02T12:15:00Z', '영국')
		).toBe('영국 글래스고 · 8,650km · 12:15');
		expect(POOL_PAGE_SIZE).toBe(10);
		const ids = Array.from({ length: 16 }, (_, i) => i + 1);
		expect(paginateItems(ids, 1, 10)).toEqual({
			items: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
			page: 1,
			totalPages: 2
		});
		expect(paginateItems(ids, 9, 10)).toEqual({
			items: [11, 12, 13, 14, 15, 16],
			page: 2,
			totalPages: 2
		});
		expect(paginateItems([], 0, 10)).toEqual({ items: [], page: 1, totalPages: 1 });
	});
});
