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
	ref: number;
	error: string | null;
	input: number | null;
	output: number | null;
	thinking: number | null;
	cost: number | null;
	reserved: number;
	latency: number | null;
	attempt: number;
	photos: number | null;
};

export type WorldAnchors = {
	meal: string;
	commute: string;
	detail: string;
};

export type WorldEpisode = {
	date: string;
	kind: string;
	text: string;
};

export type WorldEvent = {
	date: string;
	workId: string;
	kind: string;
};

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

export type AdminReport = {
	languages: Record<string, string>;
	workerEnabled?: boolean;
	time: string;
	limit: number;
	paused: boolean;
	models: string[];
	availableModels?: string[];
	scheduler: string;
	lastActive: string | null;
	people: WorldPerson[];
	users: { id: string; name: string | null; handle: string | null }[];
	queue: QueueJob[];
};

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

export type AdminPersonaDetail = {
	id: string;
	version: number;
	asOf: string;
	profile: {
		name: string;
		handle: string;
		language: string;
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
	return purpose || '기타';
}

export function callReasonLabel(reason: string): string {
	switch (reason) {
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
