import { dueAt } from '#lib/domain/timeline.ts';
import type { WorldRuntimeStatus } from '#lib/domain/worldStatus.ts';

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
	scheduler: string;
	lastActive: string | null;
	people: WorldPerson[];
	users: { id: string; name: string | null; handle: string | null }[];
	queue: QueueJob[];
};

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

export function densityMeta(kind: string): { label: string; chipClass: string } {
	if (kind === 'routine_variation') {
		return { label: '평온', chipClass: 'bg-tile text-ink-2' };
	}
	if (kind === 'goal_progress_or_hiccup') {
		return { label: '진전', chipClass: 'bg-info-bg text-info-ink' };
	}
	return { label: '해프닝', chipClass: 'bg-confirm-bg text-confirm-ink' };
}

export function toneBannerClass(tone: WorldRuntimeStatus['tone']): string {
	if (tone === 'ok') {
		return 'border-ok-ink/25 bg-ok-bg text-ok-ink';
	}
	if (tone === 'err') {
		return 'border-error-ink/25 bg-error-bg text-error-ink';
	}
	if (tone === 'warn') {
		return 'border-confirm-ink/25 bg-confirm-bg text-confirm-ink';
	}
	return 'border-info-ink/25 bg-info-bg text-info-ink';
}

export function formatUsd(micro: number, maxDigits = 6): string {
	return new Intl.NumberFormat('en-US', {
		style: 'currency',
		currency: 'USD',
		maximumFractionDigits: maxDigits
	}).format(micro / 1_000_000);
}

export function formatDateTime(iso: string): string {
	return new Date(iso).toLocaleString('ko-KR');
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
