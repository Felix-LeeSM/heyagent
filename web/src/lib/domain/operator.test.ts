import { describe, expect, it } from 'vitest';
import {
	type AdminCall,
	type AdminModelOption,
	type AdminPersonaDetail,
	buildModelOptions,
	buildPersonaYamlSnippet,
	buildPromptPreview,
	cacheHitLabel,
	callPurposeLabel,
	callReasonLabel,
	callStatusLabel,
	callsInMonth,
	computeDailyCounts,
	cyclePercent,
	dedupeWorldEvents,
	densityMeta,
	eventKindLabel,
	filterAuditCalls,
	filterWorldEvents,
	formatModelCallEstimate,
	formatModelRateSummary,
	formatUsd,
	jobStatusLabel,
	projectBudgetGauge,
	registerLabel,
	schedulerLabel,
	summarizeCalls,
	TRAIT_EDITOR_OPTIONS,
	tickFailureReasonLabel,
	varietyLabel,
	workCategoryLabel,
	workSourceLabel,
	workStatusOf
} from './operator.ts';

const baseCalls: AdminCall[] = [
	{
		id: '1',
		time: '2026-12-02T10:00:00Z',
		catchup: false,
		letters: 1,
		purpose: 'reply',
		reason: 'reply_batch',
		status: 'settled',
		persona: 'haruka',
		user: '1',
		name: '테스트',
		handle: 'tester',
		model: 'gemini-helium',
		ref: 10,
		error: null,
		input: 1000,
		output: 200,
		thinking: 50,
		cost: 250_000,
		reserved: 300_000,
		latency: 1200,
		attempt: 1,
		photos: 0
	},
	{
		id: '2',
		time: '2026-11-30T23:59:59Z',
		catchup: false,
		letters: 0,
		purpose: 'world_tick',
		reason: 'world_tick_scheduled',
		status: 'reserved',
		persona: 'sam',
		user: null,
		name: null,
		handle: null,
		model: 'gemini-helium',
		ref: 11,
		error: null,
		input: null,
		output: null,
		thinking: null,
		cost: null,
		reserved: 100_000,
		latency: null,
		attempt: 1,
		photos: null
	}
];

describe('domain/operator', () => {
	it('projects monthly budget gauges and filters audit calls', () => {
		const dec = callsInMonth(baseCalls, '2026-12-02T12:00:00Z');
		expect(dec.map((c) => c.id)).toEqual(['1']);
		expect(projectBudgetGauge(dec, 1_000_000)).toEqual({
			spent: 250_000,
			held: 0,
			remaining: 750_000,
			spentPct: 25,
			heldPct: 0
		});
		expect(
			filterAuditCalls(baseCalls, { user: '', persona: 'sam', reason: '', status: 'reserved' }).map(
				(c) => c.id
			)
		).toEqual(['2']);
		expect(summarizeCalls(dec)).toBe('1회 · 1,250 토큰 · $0.25');
	});

	it('emits semantic density tones and computes daily bar heights', () => {
		expect(densityMeta('routine_variation')).toEqual({ label: '평온', tone: 'neutral' });
		expect(densityMeta('goal_progress_or_hiccup')).toEqual({ label: '진전', tone: 'info' });
		expect(densityMeta('unexpected_event')).toEqual({ label: '해프닝', tone: 'warn' });
		expect(formatUsd(123_456, 4)).toBe('$0.1235');

		const days = computeDailyCounts(baseCalls, '2026-12-02T12:00:00Z');
		expect(days).toHaveLength(7);
		expect(days.at(-1)).toEqual({ day: '2026-12-02', count: 1, heightPct: 100 });
		expect(days[0].heightPct).toBe(4);
	});

	it('clamps 84-hour cycle progress percentage between 0 and 100', () => {
		const basePerson = {
			id: 'haruka',
			catchup: false,
			status: 'ok',
			headline: '',
			goal: null,
			next: '2026-12-04T06:00:00Z',
			retry: null,
			lease: null,
			pending: 0,
			completed: 0,
			episodes: []
		};
		expect(cyclePercent(basePerson, Date.parse('2026-12-02T12:00:00Z'))).toBe(50);
		expect(cyclePercent(basePerson, Date.parse('2026-12-10T12:00:00Z'))).toBe(100);
	});

	it('maps internal operator enums to plain Korean labels', () => {
		expect(schedulerLabel('active')).toBe('정상 가동');
		expect(jobStatusLabel('failed_hold')).toBe('오류 보류');
		expect(jobStatusLabel('budget_hold')).toBe('예산 보류');
		expect(callPurposeLabel('world_tick')).toBe('일상 갱신');
		expect(callReasonLabel('user_letter_reply')).toBe('편지 답장');
		expect(callReasonLabel('world_tick_regular')).toBe('정기 일상 갱신');
		expect(callStatusLabel('settled')).toBe('정산 완료');
		expect(callStatusLabel('released')).toBe('예약 해제');
		expect(eventKindLabel('watched')).toBe('감상 완료');
		expect(workCategoryLabel('film')).toBe('영화');
		expect(workCategoryLabel('book')).toBe('책 · 소설');
		expect(workCategoryLabel('music')).toBe('음악 · 앨범');
		expect(workCategoryLabel('event')).toBe('전시 · 행사');
		expect(workCategoryLabel('unknown')).toBe('기타');
		expect(workSourceLabel('tmdb')).toBe('웹 검색');
		expect(workSourceLabel('books')).toBe('웹 검색');
		expect(workSourceLabel('itunes')).toBe('웹 검색');
		expect(workSourceLabel('web')).toBe('웹 검색');
		expect(workSourceLabel('catalog')).toBe('카탈로그');
		expect(workSourceLabel('seed')).toBe('카탈로그');
		expect(workSourceLabel('unknown')).toBe('미등록');
		expect(workStatusOf('watched')).toBe('watched');
		expect(workStatusOf('recommended')).toBe('scheduled');
		const deduped = dedupeWorldEvents([
			{
				date: '2026-12-20',
				workId: 'perfect_days',
				kind: 'recommended',
				title: 'Perfect Days',
				category: 'film'
			},
			{
				date: '2026-12-21',
				workId: 'perfect_days',
				kind: 'watched',
				title: 'Perfect Days',
				category: 'film'
			},
			{
				date: '2026-12-22',
				workId: 'kitchen',
				kind: 'recommended',
				title: 'Kitchen',
				category: 'book'
			}
		]);
		expect(deduped).toHaveLength(2);
		expect(deduped[0].kind).toBe('watched');
		expect(filterWorldEvents(deduped, 'film', 'all')).toHaveLength(1);
		expect(filterWorldEvents(deduped, 'all', 'scheduled')).toHaveLength(1);
		expect(filterWorldEvents(deduped, 'music', 'all')).toHaveLength(0);
		const reversed = dedupeWorldEvents([
			{
				date: '2026-12-21',
				workId: 'perfect_days',
				kind: 'watched',
				title: 'Perfect Days',
				category: 'film'
			},
			{
				date: '2026-12-20',
				workId: 'perfect_days',
				kind: 'recommended',
				title: 'Perfect Days',
				category: 'film'
			},
			{ date: '2026-12-22', workId: 'mystery', kind: 'visited' }
		]);
		expect(reversed).toHaveLength(2);
		expect(reversed[0].kind).toBe('watched');
		expect(workStatusOf('visited')).toBe('watched');
		expect(filterWorldEvents(reversed, 'other', 'watched')).toHaveLength(1);
		expect(callPurposeLabel('admin_dry_run')).toBe('답장 테스트');
		expect(callReasonLabel('admin_dry_run')).toBe('답장 테스트');
		expect(varietyLabel('ja_kansai')).toBe('간사이벤');
		expect(registerLabel('refined_keigo')).toBe('정중한 경어');
		expect(tickFailureReasonLabel('retrying')).toContain('백오프 해제');
		expect(tickFailureReasonLabel('paused')).toContain('정지');
		expect(TRAIT_EDITOR_OPTIONS).toEqual(['이모지 적음', '담백함', '장난기', '답장 며칠', '반말']);
		expect(cacheHitLabel(100, 75)).toBe('캐시 75 (75%)');
		expect(cacheHitLabel(100, 0)).toBe('캐시 0');
		expect(cacheHitLabel(null, null)).toBe('캐시 0');
	});

	it('builds prompt preview by relationship stage and serializes YAML snippet', () => {
		const sample: AdminPersonaDetail = {
			id: 'aoi',
			version: 1,
			asOf: '2026-12-01',
			profile: {
				name: 'あおい',
				handle: '@aoi',
				language: 'ja',
				languageVariety: 'ja_kansai',
				voiceRegister: 'casual',
				gender: 'female',
				birthDate: '2000-04-12',
				age: 26,
				hometown: '교토',
				city: '교토',
				country: '일본',
				zone: 'Asia/Tokyo',
				distanceKm: 830,
				replyTempo: 'half_day_to_day',
				scheduleProfile: 'weekend_retail',
				photoCadence: 'frequent',
				paceLabel: '반나절~하루',
				traits: ['장난기'],
				interests: ['동네 맛집'],
				dislikes: ['장편 영화'],
				quote: '今日もいい日',
				aboutNative: '京都の書店です。',
				about: '교토 서점 직원',
				hometownNote: '시장 입구 근처',
				avatarPhotoId: 'aoi-avatar',
				visualBrief: '자연광'
			},
			initialWorldState: {
				currentStatus: '책 정리 중',
				activeGoalNote: '계란말이',
				anchors: { meal: '빵', commute: '도보', detail: '앞치마' }
			},
			base: {
				upbringingAndHabit: '일찍 일어남',
				educationAndWork: '독립 서점',
				weekdayAndWeekendRoutine: '주말 근무',
				moneyContradiction: { usual: '절약', exception: '책' },
				people: [{ id: 'p1', relationship: '친구', history: '단골' }],
				voice: {
					register: '편한 말투',
					lengthRhythm: '짧게',
					humorEmoji: '적게',
					avoids: ['과장'],
					sampleLetters: {
						ordinaryDay: 'こんにちは',
						afterLongSilence: '久しぶり',
						disagreementOrBoundary: 'ゆっくり話そう'
					}
				}
			},
			trusted: [
				{ key: 'k2', minToneStage: 2, detail: 'SECRET_2' },
				{ key: 'k3', minToneStage: 3, detail: 'SECRET_3' }
			],
			boundaries: ['억지 공감 금지'],
			photoCatalog: [{ id: 'ph1', tags: ['daily'], caption: '사진' }]
		};

		expect(buildPromptPreview(sample, null, 'world')).not.toContain('언어 변종');
		expect(buildPromptPreview(sample, null, '1')).not.toContain('SECRET_2');
		expect(buildPromptPreview(sample, null, '2')).toContain('SECRET_2');
		expect(buildPromptPreview(sample, null, '2')).not.toContain('SECRET_3');
		expect(buildPromptPreview(sample, null, '3')).toContain('SECRET_3');
		expect(buildPromptPreview(sample, { languageVariety: 'ja_kyushu' }, '1')).toContain(
			'ja_kyushu'
		);
		expect(buildPersonaYamlSnippet(sample)).toContain('language_variety: ja_kansai');
	});

	it('builds deduplicated model options and formats rates and call estimates', () => {
		const helium: AdminModelOption = {
			id: 'gemini-helium',
			inputMicros: 750_000,
			cachedInputMicros: 75_000,
			outputMicros: 3_750_000,
			thinkingMicros: 3_750_000,
			cap: 2048,
			level: 'low',
			replyMaxMicros: 24_360,
			worldMaxMicros: 13_680,
			isDefault: true
		};
		const lite: AdminModelOption = {
			id: 'gemini-3.1-flash-lite-preview-2026-06',
			inputMicros: 100_000,
			outputMicros: 400_000,
			thinkingMicros: 800_000,
			cap: 512,
			replyMaxMicros: 2429,
			worldMaxMicros: 1130
		};

		const catalogOptions = buildModelOptions({
			models: ['gemini-helium', 'saved-legacy-model'],
			availableModels: ['gemini-helium', 'gemini-3.1-flash-lite-preview-2026-06'],
			modelCatalog: [helium, lite]
		});
		expect(catalogOptions.map((o) => o.id)).toEqual([
			'gemini-helium',
			'gemini-3.1-flash-lite-preview-2026-06',
			'saved-legacy-model'
		]);

		const fallbackOptions = buildModelOptions({
			models: ['local-model'],
			availableModels: ['local-model', 'available-two', 'available-two']
		});
		expect(fallbackOptions.map((o) => o.id)).toEqual(['local-model', 'available-two']);

		expect(formatModelRateSummary(helium)).toBe('입력 $0.75 · 캐시 $0.075 · 출력 $3.75 / 1M');
		expect(formatModelRateSummary(lite)).toBe('입력 $0.10 · 출력 $0.40 / 1M · 사고 $0.80 / 1M');
		expect(formatModelRateSummary(fallbackOptions[0])).toBe('단가 미등록');
		expect(formatModelCallEstimate(helium)).toBe('답장 최대(사진 0장) $0.0244 · 일상 최대 $0.0137');
		expect(formatModelCallEstimate(fallbackOptions[0])).toBe('');
	});
});
