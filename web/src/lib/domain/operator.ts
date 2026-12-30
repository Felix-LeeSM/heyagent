import type { BadgeTone } from './mail.ts';
import { dueAt } from './timeline.ts';
import type { WorldRuntimeStatus } from './worldStatus.ts';

export type AdminCall = {
	id: string;
	time: string;
	catchup: boolean;
	letters: number;
	purpose: string;
	reason: string;
	status: string;
	persona: string;
	user: string | null;
	name: string | null;
	handle: string | null;
	model: string;
	tier?: string;
	ref: number;
	error: string | null;
	input: number | null;
	cached?: number | null;
	output: number | null;
	thinking: number | null;
	cost: number | null;
	reserved: number;
	latency: number | null;
	attempt: number;
	photos: number | null;
	toolRound?: number;
	toolCalls?: string[];
	diagnostic?: string | null;
	finishReason?: string | null;
	savedMicros?: number | null;
};

export type WorldAnchors = {
	meal: string;
	commute: string;
	detail: string;
};

export type WorldEpisode = {
	seq?: number;
	date: string;
	kind: string;
	text: string;
	milestone?: string | null;
	keywords?: string[];
};

export type SeasonDigest = {
	season: string;
	summary: string;
};

export type WorldEvent = {
	review?: string;
	date: string;
	workId: string;
	kind: string;
	title?: string;
	category?: string;
	summary?: string;
	eventPeriod?: string;
	source?: string;
};

export const WORK_CATEGORY_OPTIONS = [
	{ id: 'film', label: '영화' },
	{ id: 'book', label: '책 · 소설' },
	{ id: 'music', label: '음악 · 앨범' },
	{ id: 'event', label: '전시 · 행사' }
] as const;

export function workCategoryLabel(category?: string): string {
	const found = WORK_CATEGORY_OPTIONS.find((item) => item.id === category);
	return found ? found.label : '기타';
}

export function workSourceLabel(source?: string): string {
	if (source === 'ai') {
		return 'AI 해설';
	}
	if (source === 'tmdb' || source === 'books' || source === 'itunes' || source === 'web') {
		return '웹 검색';
	}
	if (source === 'catalog' || source === 'seed') {
		return '카탈로그';
	}
	return '미등록';
}

export function workStatusOf(kind: string): 'scheduled' | 'watched' {
	return kind === 'watched' || kind === 'visited' ? 'watched' : 'scheduled';
}

export function dedupeWorldEvents(events: WorldEvent[]): WorldEvent[] {
	const byWork = new Map<string, WorldEvent>();
	for (const ev of events) {
		const prev = byWork.get(ev.workId);
		if (!prev) {
			byWork.set(ev.workId, ev);
			continue;
		}
		if (workStatusOf(prev.kind) !== 'watched' && workStatusOf(ev.kind) === 'watched') {
			byWork.set(ev.workId, ev);
		}
	}
	return [...byWork.values()];
}

export function filterWorldEvents(
	events: WorldEvent[],
	category: string,
	status: string
): WorldEvent[] {
	return events.filter((ev) => {
		const cat = ev.category || 'other';
		const st = workStatusOf(ev.kind);
		return (category === 'all' || cat === category) && (status === 'all' || st === status);
	});
}

export type WorldPerson = {
	id: string;
	name?: string;
	city?: string;
	country?: string;
	language?: string;
	job?: string;
	zone?: string;
	date?: string;
	catchup: boolean;
	overridden?: boolean;
	status: string;
	headline: string;
	goal: string | null;
	next: string;
	retry: string | null;
	lease: string | null;
	error?: string | null;
	pending: number;
	completed: number;
	anchors?: WorldAnchors;
	seasonDigests?: SeasonDigest[];
	episodes: WorldEpisode[];
	events?: WorldEvent[];
};

export type QueueJob = {
	id: string;
	persona: string;
	user: string;
	status: string;
	error: string | null;
	due: string;
	next: string;
	attempt: number;
};

export type ModelRate = {
	input: number;
	cachedInput: number;
	output: number;
};

export type ModelRoutes = {
	reply?: string;
	world?: string;
	note?: string;
	search?: string;
};

export const MODEL_ROUTE_FIELDS = [
	{ key: 'reply', label: '편지 답장', optional: false },
	{ key: 'world', label: '일상 갱신 (월드 틱)', optional: true },
	{ key: 'note', label: '단어 · 표현 풀이', optional: true },
	{ key: 'search', label: '작품 검색 · 해설', optional: true }
] as const;

export function buildModelRoutesPayload(routes: ModelRoutes): {
	models: string[];
	modelRoutes: ModelRoutes;
} {
	const cleaned: ModelRoutes = {};
	const models: string[] = [];
	for (const { key } of MODEL_ROUTE_FIELDS) {
		const value = (routes[key] ?? '').trim();
		if (!value) {
			continue;
		}
		cleaned[key] = value;
		if (!models.includes(value)) {
			models.push(value);
		}
	}
	return { models, modelRoutes: cleaned };
}

export type AdminReport = {
	searchQueries?: number;
	searchLimit?: number;
	searchPending?: number;
	languages: Record<string, string>;
	workerEnabled?: boolean;
	time: string;
	limit: number;
	paused: boolean;
	models: string[];
	modelRoutes?: ModelRoutes;
	availableModels?: string[];
	modelRates?: Record<string, ModelRate>;
	scheduler: string;
	lastActive: string | null;
	people: WorldPerson[];
	users: { id: string; name: string | null; handle: string | null }[];
	queue: QueueJob[];
};

export function formatRateUsd(micros: number): string {
	const formatted = (micros / 1_000_000).toFixed(4).replace(/\.?0+$/, '');
	return `$${formatted}`;
}

export function formatModelOption(model: string, rate?: ModelRate): string {
	if (!rate) {
		return model;
	}
	const parts = [`입력 ${formatRateUsd(rate.input)}`];
	if (rate.cachedInput > 0) {
		parts.push(`캐시 ${formatRateUsd(rate.cachedInput)}`);
	}
	parts.push(`출력 ${formatRateUsd(rate.output)}`);
	return `${model} (${parts.join(' · ')} / 1M)`;
}

export type AuditFilters = {
	user: string;
	persona: string;
	reason: string;
	status: string;
};

export type BudgetGauge = {
	spent: number;
	held: number;
	remaining: number;
	spentPct: number;
	heldPct: number;
};

export type AdminPersonaPrompts = {
	world: string;
	stage1: string;
	stage2: string;
	stage3: string;
};

export type AdminPersonaDetail = {
	id: string;
	version: number;
	asOf: string;
	overridden?: boolean;
	profile: {
		name: string;
		handle: string;
		language: string;
		languageVariety?: string;
		voiceRegister?: string;
		gender: string;
		birthDate: string;
		age: number;
		hometown: string;
		city: string;
		country: string;
		zone: string;
		distanceKm: number;
		replyTempo: string;
		scheduleProfile: string;
		photoCadence: string;
		paceLabel: string;
		traits: string[];
		interests: string[];
		dislikes: string[];
		quote: string;
		aboutNative?: string;
		about: string;
		hometownNoteNative?: string;
		hometownNote: string;
		avatarPhotoId: string;
		visualBrief: string;
	};
	initialWorldState: {
		currentStatus: string;
		activeGoalNote: string;
		anchors: WorldAnchors;
	};
	base: {
		upbringingAndHabit: string;
		educationAndWork: string;
		weekdayAndWeekendRoutine: string;
		moneyContradiction: { usual: string; exception: string };
		people: { id: string; relationship: string; history: string }[];
		voice: {
			register: string;
			lengthRhythm: string;
			humorEmoji: string;
			avoids: string[];
			sampleLetters: {
				ordinaryDay: string;
				afterLongSilence: string;
				disagreementOrBoundary: string;
			};
		};
	};
	trusted: { key: string; minToneStage: number; detail: string }[];
	boundaries: string[];
	photoCatalog: { id: string; tags: string[]; caption: string }[];
	prompts?: AdminPersonaPrompts;
};

export type PersonaOverridePatch = {
	quote?: string;
	aboutNative?: string;
	about?: string;
	hometownNote?: string;
	languageVariety?: string;
	voiceRegister?: string;
	traits?: string[];
	replyTempo?: string;
	scheduleProfile?: string;
	photoCadence?: string;
	paceLabel?: string;
	interests?: string[];
	dislikes?: string[];
	routine?: string;
	moneyUsual?: string;
	moneyException?: string;
	people?: { id: string; relationship: string; history: string }[];
	voiceRegisterNote?: string;
	lengthRhythm?: string;
	avoids?: string[];
	boundaries?: string[];
	trusted?: { key: string; minToneStage: number; detail: string }[];
	sampleLetters?: {
		ordinaryDay?: string;
		afterLongSilence?: string;
		disagreementOrBoundary?: string;
	};
};

export type DryRunResult = {
	reply: string;
	model: string;
	prompt: string;
};

export function schedulerLabel(scheduler: string): string {
	switch (scheduler) {
		case 'active':
			return '정상 가동';
		case 'awaiting_first_login':
			return '첫 로그인 대기';
		case 'paused_idle':
			return '휴면 정지';
		default:
			return scheduler || '미지정';
	}
}

export function jobStatusLabel(status: string): string {
	switch (status) {
		case 'queued':
			return '대기';
		case 'generating':
			return '작성 중';
		case 'scheduled':
			return '배달 대기';
		case 'failed_hold':
			return '오류 보류';
		case 'budget_hold':
			return '예산 보류';
		case 'abandoned':
			return '포기됨';
		case 'delivered':
			return '배달 완료';
		default:
			return status || '확인 필요';
	}
}

export function callPurposeLabel(purpose: string): string {
	if (purpose === 'reply') {
		return '답장 작성';
	}
	if (purpose === 'world_tick') {
		return '일상 갱신';
	}
	if (purpose === 'admin_dry_run') {
		return '답장 테스트';
	}
	if (purpose === 'note_explain') {
		return '표현 풀이';
	}
	return purpose || '기타';
}

export function callReasonLabel(reason: string): string {
	switch (reason) {
		case 'work_search':
			return 'Google 검색';
		case 'work_commentary':
			return 'AI 작품 해설';
		case 'note_explain':
			return '표현 풀이';
		case 'user_letter_reply':
			return '편지 답장';
		case 'user_letter_reply_retry':
			return '편지 답장 재시도';
		case 'world_tick_regular':
			return '정기 일상 갱신';
		case 'world_tick_catchup':
			return '휴면 복귀 요약';
		case 'world_tick_manual':
			return '수동 일상 갱신';
		case 'admin_dry_run':
			return '답장 테스트';
		default:
			return reason || '기타';
	}
}

export function callStatusLabel(status: string): string {
	switch (status) {
		case 'reserved':
			return '진행·예약';
		case 'settled':
			return '정산 완료';
		case 'released':
			return '예약 해제';
		case 'failed':
			return '실패';
		default:
			return status || '확인 필요';
	}
}

export function eventKindLabel(kind: string): string {
	switch (kind) {
		case 'recommended':
			return '추천받음';
		case 'watched':
			return '감상 완료';
		case 'scheduled':
			return '감상 예정';
		default:
			return kind || '기록';
	}
}

export function cacheHitLabel(input?: number | null, cached?: number | null): string {
	if (!cached || cached <= 0 || !input || input <= 0) {
		return '캐시 0';
	}
	return `캐시 ${cached} (${Math.round((cached / input) * 100)}%)`;
}

export function toolCallLabel(name: string): string {
	switch (name) {
		case 'recall_world_history':
			return '공용 과거 회상';
		case 'recall_our_letters':
			return '이전 편지 회상';
		default:
			return name;
	}
}

export function summarizeCacheSavings(calls: AdminCall[]): {
	cachedTokens: number;
	totalInput: number;
	savedMicros: number;
	hitPct: number;
} {
	let cachedTokens = 0;
	let totalInput = 0;
	let savedMicros = 0;
	for (const c of calls) {
		totalInput += c.input ?? 0;
		cachedTokens += c.cached ?? 0;
		savedMicros += c.savedMicros ?? 0;
	}
	const hitPct = totalInput > 0 ? Math.round((cachedTokens / totalInput) * 100) : 0;
	return { cachedTokens, totalInput, savedMicros, hitPct };
}

export function replyTempoLabel(tempo: string): string {
	switch (tempo) {
		case 'hours_to_day':
			return '몇 시간~하루';
		case 'half_day_to_day':
			return '반나절~하루';
		case 'day_to_few_days':
			return '하루~며칠';
		case 'weekend_batch':
			return '주말 몰아쓰기';
		default:
			return tempo || '미지정';
	}
}

export function scheduleProfileLabel(profile: string): string {
	switch (profile) {
		case 'weekday_office':
			return '평일 주간 근무';
		case 'evening_shift':
			return '저녁·야간 근무';
		case 'flexible_remote':
			return '유연·재택 근무';
		case 'weekend_retail':
			return '주말 매장 근무';
		default:
			return profile || '미지정';
	}
}

export function photoCadenceLabel(cadence: string): string {
	switch (cadence) {
		case 'rare':
			return '드물게';
		case 'occasional':
			return '가끔';
		case 'frequent':
			return '자주';
		default:
			return cadence || '미지정';
	}
}

export const TRAIT_EDITOR_OPTIONS = [
	'이모지 적음',
	'담백함',
	'장난기',
	'답장 며칠',
	'반말'
] as const;

export const JA_VARIETY_OPTIONS = [
	{ value: 'ja_standard', label: '표준어 (도쿄)' },
	{ value: 'ja_kansai', label: '간사이벤' },
	{ value: 'ja_kyushu', label: '규슈' },
	{ value: 'ja_chugoku_shikoku', label: '주고쿠 · 시코쿠' },
	{ value: 'ja_tohoku_hokkaido', label: '도호쿠 · 홋카이도' },
	{ value: 'ja_chubu_hokuriku', label: '주부 · 호쿠리쿠' },
	{ value: 'ja_okinawa', label: '오키나와' }
] as const;

export const EN_VARIETY_OPTIONS = [
	{ value: 'en_us', label: '미국식' },
	{ value: 'en_uk', label: '영국식' },
	{ value: 'en_au', label: '호주식' },
	{ value: 'en_nz', label: '뉴질랜드식' },
	{ value: 'en_ca', label: '캐나다식' },
	{ value: 'en_ie', label: '아일랜드식' },
	{ value: 'en_sg', label: '싱가포르식' },
	{ value: 'en_eu', label: '유럽권' }
] as const;

export const BASE_REGISTER_OPTIONS = [
	{ value: 'casual', label: '편한 반말 · 구어' },
	{ value: 'polite_everyday', label: '일상 존댓말' },
	{ value: 'dry_understated', label: '담백 · 절제' }
] as const;

export const RELATIONSHIP_STAGES = [
	{
		stage: 1,
		title: '1단계 · 첫인사',
		condition: '기본 상태',
		unlock: '공개 프로필 · 일상 · 관심사'
	},
	{
		stage: 2,
		title: '2단계 · 친숙',
		condition: '4회 왕복 · 7일 경과',
		unlock: '가벼운 속내 해금'
	},
	{
		stage: 3,
		title: '3단계 · 깊은 신뢰',
		condition: '10회 왕복 · 21일 경과',
		unlock: '깊은 고민 · 속내 해금'
	}
] as const;

export function varietyOptionsFor(language: string) {
	return language === 'en' ? EN_VARIETY_OPTIONS : JA_VARIETY_OPTIONS;
}

export function registerOptionsFor(language: string) {
	return language === 'en'
		? [...BASE_REGISTER_OPTIONS, { value: 'posh_rp', label: '영국 격식체' }]
		: [...BASE_REGISTER_OPTIONS, { value: 'refined_keigo', label: '정중한 경어' }];
}

export function varietyLabel(value?: string): string {
	if (!value) {
		return '기본';
	}
	const found = [...JA_VARIETY_OPTIONS, ...EN_VARIETY_OPTIONS].find((item) => item.value === value);
	return found ? found.label : value;
}

export function registerLabel(value?: string): string {
	if (!value) {
		return '기본';
	}
	const found = [
		...BASE_REGISTER_OPTIONS,
		{ value: 'posh_rp', label: '영국 격식체' },
		{ value: 'refined_keigo', label: '정중한 경어' }
	].find((item) => item.value === value);
	return found ? found.label : value;
}

export function tickFailureReasonLabel(reason?: string): string {
	switch (reason) {
		case 'paused':
			return '개별 정지 상태라 실행할 수 없어요. 먼저 재개해 주세요.';
		case 'retrying':
			return '재시도 대기 중이에요. 백오프 해제·재시도로 바로 돌릴 수 있어요.';
		case 'budget_limit':
			return '월 예산이 부족하거나 AI 실행이 일시중지 상태예요.';
		case 'scheduler_inactive':
			return '자동 일정이 휴면·대기 상태라 수동 틱을 실행할 수 없어요.';
		case 'worker_disabled':
			return '서버 워커가 꺼져 있어 실행할 수 없어요.';
		case 'ai_error':
			return 'AI 응답 처리 중 오류가 발생했어요. 잠시 후 다시 시도해 주세요.';
		default:
			return '수동 틱을 실행하지 못했어요. 호출 중지·예산·워커 상태를 확인해 주세요.';
	}
}

function resolvePromptFields(detail: AdminPersonaDetail, override: PersonaOverridePatch | null) {
	const p = detail.profile;
	const b = detail.base;
	const base = {
		name: p.name,
		hometown: p.hometown,
		country: p.country,
		city: p.city,
		quote: p.quote,
		variety: p.languageVariety ?? '',
		vRegister: p.voiceRegister ?? '',
		interests: p.interests,
		dislikes: p.dislikes,
		upbringing: b.upbringingAndHabit,
		work: b.educationAndWork,
		routine: b.weekdayAndWeekendRoutine,
		usual: b.moneyContradiction.usual,
		exception: b.moneyContradiction.exception,
		people: b.people,
		boundaries: detail.boundaries,
		trusted: detail.trusted,
		registerNote: b.voice.register,
		lengthRhythm: b.voice.lengthRhythm,
		humorEmoji: b.voice.humorEmoji,
		avoids: b.voice.avoids,
		ordinaryDay: b.voice.sampleLetters.ordinaryDay,
		afterLongSilence: b.voice.sampleLetters.afterLongSilence,
		disagreementOrBoundary: b.voice.sampleLetters.disagreementOrBoundary
	};
	if (!override) {
		return base;
	}
	const sample = override.sampleLetters;
	return {
		...base,
		...override,
		variety: override.languageVariety ?? base.variety,
		vRegister: override.voiceRegister ?? base.vRegister,
		usual: override.moneyUsual ?? base.usual,
		exception: override.moneyException ?? base.exception,
		registerNote: override.voiceRegisterNote ?? base.registerNote,
		ordinaryDay: sample?.ordinaryDay ?? base.ordinaryDay,
		afterLongSilence: sample?.afterLongSilence ?? base.afterLongSilence,
		disagreementOrBoundary: sample?.disagreementOrBoundary ?? base.disagreementOrBoundary
	};
}

export function buildPromptPreview(
	detail: AdminPersonaDetail,
	override: PersonaOverridePatch | null,
	mode: 'world' | '1' | '2' | '3'
): string {
	const f = resolvePromptFields(detail, override);
	const lines: string[] = [
		`이름 — ${f.name}`,
		`고향 — ${f.hometown}`,
		`거주 — ${f.country}`,
		`거주 — ${f.city}`,
		...f.interests.map((item) => `관심 — ${item}`),
		...f.dislikes.map((item) => `비관심 — ${item}`),
		`일상 — ${f.upbringing}`,
		`일상 — ${f.work}`,
		`일상 — ${f.routine}`,
		`일상 — ${f.usual}`,
		`일상 — ${f.exception}`,
		...f.people.flatMap((rel) => [`주변 인물 — ${rel.relationship}`, `주변 인물 — ${rel.history}`]),
		...f.boundaries.map((rule) => `경계 — ${rule}`)
	];
	if (mode === 'world') {
		return lines.join('\n');
	}
	const stageNum = Number(mode);
	lines.push(`짧은 인용 — ${f.quote}`);
	if (f.variety) {
		lines.push(`언어 변종 — ${f.variety}`);
	}
	if (f.vRegister) {
		lines.push(`말투 레지스터 — ${f.vRegister}`);
	}
	lines.push(
		`문체 — ${f.registerNote}`,
		`문체 — ${f.lengthRhythm}`,
		`문체 — ${f.humorEmoji}`,
		...f.avoids.map((item) => `금지 — ${item}`),
		`예시 — ${f.ordinaryDay}`,
		`예시 — ${f.afterLongSilence}`,
		`예시 — ${f.disagreementOrBoundary}`,
		...f.trusted
			.filter((fact) => stageNum >= fact.minToneStage && stageNum <= 3)
			.map((fact) => `속내 — ${fact.detail}`)
	);
	return lines.join('\n');
}

export function buildPersonaYamlSnippet(detail: AdminPersonaDetail): string {
	const p = detail.profile;
	const b = detail.base;
	const q = (val: string) => JSON.stringify(val);
	const list = (items: string[]) => items.map((item) => `    - ${q(item)}`).join('\n');
	return [
		`persona_id: ${detail.id}`,
		'profile:',
		`  primary_language: ${p.language}`,
		...(p.languageVariety ? [`  language_variety: ${p.languageVariety}`] : []),
		...(p.voiceRegister ? [`  voice_register: ${p.voiceRegister}`] : []),
		`  reply_tempo: ${p.replyTempo}`,
		`  schedule_profile: ${p.scheduleProfile}`,
		`  photo_cadence: ${p.photoCadence}`,
		'  traits:',
		list(p.traits),
		`  short_quote: ${q(p.quote)}`,
		`  about_me_native: ${q(p.aboutNative ?? '')}`,
		`  about_me: ${q(p.about)}`,
		`  hometown_note: ${q(p.hometownNote)}`,
		'  interests:',
		list(p.interests),
		'  dislikes:',
		list(p.dislikes),
		'base:',
		`  weekday_and_weekend_routine: ${q(b.weekdayAndWeekendRoutine)}`,
		'  money_contradiction:',
		`    usual_behavior: ${q(b.moneyContradiction.usual)}`,
		`    exception_and_trigger: ${q(b.moneyContradiction.exception)}`,
		'  people:',
		b.people
			.map(
				(rel) =>
					`    - person_id: ${rel.id}\n      relationship_and_name: ${q(rel.relationship)}\n      history_and_current_vibe: ${q(rel.history)}`
			)
			.join('\n'),
		'  voice:',
		`    register_and_progression: ${q(b.voice.register)}`,
		`    length_rhythm_and_punctuation: ${q(b.voice.lengthRhythm)}`,
		'    avoids:',
		list(b.voice.avoids),
		'    sample_letters:',
		`      ordinary_day: ${q(b.voice.sampleLetters.ordinaryDay)}`,
		`      after_a_long_silence: ${q(b.voice.sampleLetters.afterLongSilence)}`,
		`      disagreement_or_boundary: ${q(b.voice.sampleLetters.disagreementOrBoundary)}`,
		'boundaries:',
		detail.boundaries.map((rule) => `  - ${q(rule)}`).join('\n'),
		'trusted:',
		detail.trusted
			.map(
				(fact) =>
					`  - key: ${fact.key}\n    min_tone_stage: ${fact.minToneStage}\n    detail: ${q(fact.detail)}`
			)
			.join('\n')
	].join('\n');
}

export function personaGenderLabel(gender: string): string {
	if (gender === 'female') {
		return '여성';
	}
	if (gender === 'male') {
		return '남성';
	}
	return gender || '미지정';
}

export function stageOf(p: WorldPerson, at: number): string {
	if (p.status === 'paused') {
		return '정지';
	}
	if (p.lease && Date.parse(p.lease) > at) {
		return '실행 중';
	}
	if (p.status === 'retrying') {
		return '재시도';
	}
	if (p.status === 'error') {
		return '오류';
	}
	return dueAt(p, at) <= at ? '대기' : '예정';
}

export function densityMeta(kind: string): { label: string; tone: BadgeTone } {
	if (kind === 'routine_variation') {
		return { label: '평온', tone: 'neutral' };
	}
	if (kind === 'goal_progress_or_hiccup') {
		return { label: '진전', tone: 'info' };
	}
	return { label: '해프닝', tone: 'warn' };
}

export function runtimeToneToBadge(tone: WorldRuntimeStatus['tone']): BadgeTone {
	if (tone === 'ok') {
		return 'ok';
	}
	if (tone === 'err') {
		return 'danger';
	}
	if (tone === 'warn') {
		return 'warn';
	}
	return 'info';
}

export function slotBadgeTone(label: string): BadgeTone {
	if (label.includes('완료')) {
		return 'ok';
	}
	if (label === '오류') {
		return 'danger';
	}
	if (label === '재시도') {
		return 'warn';
	}
	return 'accent';
}

export function formatUsd(micro: number, maxDigits = 6): string {
	return new Intl.NumberFormat('en-US', {
		style: 'currency',
		currency: 'USD',
		maximumFractionDigits: maxDigits
	}).format(micro / 1_000_000);
}

export function formatDateTime(iso: string): string {
	const parsed = new Date(iso);
	return Number.isNaN(parsed.getTime()) ? '' : parsed.toLocaleString('ko-KR');
}

export function utcDayOffset(baseIso: string, offsetDays: number): string {
	return new Date(Date.parse(baseIso) + 86_400_000 * offsetDays).toISOString().slice(0, 10);
}

export function personaLanguage(person: WorldPerson, languages: Record<string, string>): string {
	return person.language || languages[person.id] || '';
}

export function personaLabel(person: WorldPerson): string {
	return person.name || person.id;
}

export function cyclePercent(person: WorldPerson, now: number): number {
	const remainingHours = (Date.parse(person.next) - now) / 3_600_000;
	return Math.round(Math.min(100, Math.max(0, ((84 - remainingHours) / 84) * 100)));
}

export function callsInMonth(calls: AdminCall[], refIso: string): AdminCall[] {
	const monthPrefix = new Date(refIso).toISOString().slice(0, 7);
	return calls.filter((c) => new Date(c.time).toISOString().slice(0, 7) === monthPrefix);
}

export function filterAuditCalls(calls: AdminCall[], filters: AuditFilters): AdminCall[] {
	return calls.filter(
		(c) =>
			(!filters.user || filters.user === c.user) &&
			(!filters.persona || filters.persona === c.persona) &&
			(!filters.reason || filters.reason === c.reason) &&
			(!filters.status || filters.status === c.status)
	);
}

export function projectBudgetGauge(monthCalls: AdminCall[], limit: number): BudgetGauge {
	const spent = monthCalls.reduce((n, c) => n + (c.cost ?? 0), 0);
	const held = monthCalls.reduce(
		(n, c) => n + (c.status === 'reserved' || c.status === 'failed' ? c.reserved : 0),
		0
	);
	const remaining = Math.max(0, limit - spent - held);
	const spentPct = limit > 0 ? Math.min(100, Math.round((spent / limit) * 100)) : 0;
	const heldPct =
		limit > 0 && held > 0
			? Math.min(100 - spentPct, Math.max(1, Math.round((held / limit) * 100)))
			: 0;
	return { spent, held, remaining, spentPct, heldPct };
}

export function summarizeCalls(list: AdminCall[]): string {
	const cost = list.reduce((n, c) => n + (c.cost ?? 0), 0);
	const tokens = list.reduce((n, c) => n + (c.input ?? 0) + (c.output ?? 0) + (c.thinking ?? 0), 0);
	return `${list.length}회 · ${tokens.toLocaleString('en-US')} 토큰 · ${formatUsd(cost)}`;
}

export function computeDailyCounts(
	calls: AdminCall[],
	baseIso: string
): { day: string; count: number; heightPct: number }[] {
	const rows = [6, 5, 4, 3, 2, 1, 0].map((offset) => {
		const day = utcDayOffset(baseIso, -offset);
		return {
			day,
			count: calls.filter((c) => new Date(c.time).toISOString().slice(0, 10) === day).length
		};
	});
	const maxDaily = Math.max(1, ...rows.map((d) => d.count));
	return rows.map((row) => ({
		...row,
		heightPct: row.count > 0 ? Math.max(10, Math.round((row.count / maxDaily) * 100)) : 4
	}));
}

function failureReason(call: AdminCall): string | null {
	if (call.finishReason && call.finishReason !== 'STOP') {
		return call.finishReason;
	}
	return call.diagnostic || call.error || (call.status === 'failed' ? 'unknown' : null);
}

function rate(count: number, total: number): string {
	return total ? `${Math.round((1000 * count) / total) / 10}%` : '—';
}

function callTotals(calls: AdminCall[]) {
	const count = calls.length;
	return { count, success: rate(calls.filter((c) => !failureReason(c)).length, count) };
}

export function summarizeOperations(monthCalls: AdminCall[], refIso: string) {
	const calls = monthCalls.filter((c) => c.status === 'settled' || c.status === 'failed');
	const day = utcDayOffset(refIso, 0);
	const errors = new Map<string, number>();
	const failures = calls.flatMap((call) => {
		const reason = failureReason(call);
		if (!reason) {
			return [];
		}
		errors.set(reason, (errors.get(reason) ?? 0) + 1);
		return [{ call, reason }];
	});
	const groups = new Map<string, AdminCall[]>();
	for (const c of calls) {
		const group = groups.get(c.model) ?? [];
		group.push(c);
		groups.set(c.model, group);
	}
	const models = Array.from(groups, ([model, list]) => {
		const sum = (key: 'cost' | 'input' | 'cached' | 'output' | 'thinking' | 'latency') =>
			list.reduce((total, c) => total + (c[key] ?? 0), 0);
		const measured = list.filter((c) => c.latency != null).length;
		return {
			model,
			count: list.length,
			failure: rate(list.filter((c) => failureReason(c)).length, list.length),
			cost: sum('cost'),
			input: sum('input'),
			cached: sum('cached'),
			output: sum('output'),
			thinking: sum('thinking'),
			latency: measured ? Math.round(sum('latency') / measured) : null
		};
	});
	return {
		today: callTotals(calls.filter((c) => utcDayOffset(c.time, 0) === day)),
		month: callTotals(calls),
		models,
		errors: Array.from(errors).sort((a, b) => b[1] - a[1]),
		searchFailures: failures.filter((f) => f.call.reason === 'work_search').length,
		recent: failures.sort((a, b) => Date.parse(b.call.time) - Date.parse(a.call.time)).slice(0, 5)
	};
}
