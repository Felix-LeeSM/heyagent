<script lang="ts">
import {
	BookOpen,
	CalendarDays,
	Camera,
	Clock3,
	CookingPot,
	Pause,
	Play,
	ShieldCheck,
	Sparkles,
	Zap
} from '@lucide/svelte';
import { onMount } from 'svelte';
import {
	type AdminCall,
	type AdminReport,
	cyclePercent,
	densityMeta,
	formatDateTime,
	personaLabel,
	personaLanguage,
	stageOf,
	toneBannerClass,
	utcDayOffset
} from '#lib/admin.ts';
import OperatorHeader from '#lib/components/OperatorHeader.svelte';
import { dueAt, slots } from '#lib/domain/timeline.ts';
import { describeWorldRuntime } from '#lib/domain/worldStatus.ts';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	onBack: () => void;
	onNavigate: (view: 'dashboard' | 'world') => void;
	onLogout: () => void;
}

let { onBack, onNavigate, onLogout }: Props = $props();

let report = $state<AdminReport>();
let calls = $state<AdminCall[]>([]);
let language = $state('');
let phase = $state('');
let selectedId = $state('');
let elapsed = $state(0);
let busy = $state(false);
let actionBusy = $state(false);
let error = $state('');

let now = $derived(report ? Date.parse(report.time) + elapsed : 0);
let monthCalls = $derived(
	calls.filter(
		(c) =>
			report &&
			new Date(c.time).toISOString().slice(0, 7) === new Date(report.time).toISOString().slice(0, 7)
	)
);
let spent = $derived(monthCalls.reduce((sum, c) => sum + (c.cost ?? 0), 0));
let held = $derived(
	monthCalls.reduce(
		(sum, c) => sum + (c.status === 'reserved' || c.status === 'failed' ? c.reserved : 0),
		0
	)
);
let runtime = $derived(
	report
		? describeWorldRuntime({
				scheduler: report.scheduler,
				workerEnabled: report.workerEnabled ?? false,
				paused: report.paused,
				spent,
				held,
				limit: report.limit,
				lastActive: report.lastActive,
				now
			})
		: undefined
);
let filteredPeople = $derived.by(() => {
	const r = report;
	if (!r) {
		return [];
	}
	return r.people.filter(
		(person) =>
			(!language || personaLanguage(person, r.languages) === language) &&
			(!phase || phase === stageOf(person, now))
	);
});
let selected = $derived(
	filteredPeople.find((p) => p.id === selectedId) ??
		filteredPeople[0] ??
		report?.people[0] ??
		undefined
);
let nextTickMs = $derived(
	report
		? Math.min(...report.people.filter((p) => p.status !== 'paused').map((p) => dueAt(p, now)))
		: Number.POSITIVE_INFINITY
);
let idlePct = $derived(runtime ? Math.round((runtime.idleDaysLeft / 14) * 100) : 0);
let allEpisodes = $derived(report ? report.people.flatMap((p) => p.episodes ?? []) : []);
let densityCounts = $derived({
	calm: allEpisodes.filter((e) => e.kind === 'routine_variation').length,
	progress: allEpisodes.filter((e) => e.kind === 'goal_progress_or_hiccup').length,
	happening: allEpisodes.filter(
		(e) => e.kind !== 'routine_variation' && e.kind !== 'goal_progress_or_hiccup'
	).length
});
let dayColumns = $derived.by(() => {
	const r = report;
	return r ? [0, 1, 2, 3, 4, 5, 6].map((n) => utcDayOffset(r.time, n)) : [];
});

async function reload(): Promise<void> {
	busy = true;
	try {
		const [nextReport, nextCalls] = await Promise.all([
			api<AdminReport>('admin/world-status'),
			api<AdminCall[]>('admin/llm-calls')
		]);
		report = nextReport;
		calls = nextCalls ?? [];
		elapsed = 0;
		error = '';
		if (!selectedId && nextReport.people.length > 0) {
			selectedId = nextReport.people[0].id;
		}
	} catch {
		error = '월드 관측 데이터를 불러오지 못했어요.';
	} finally {
		busy = false;
	}
}

async function togglePause(personaId: string, currentlyPaused: boolean): Promise<void> {
	if (actionBusy) {
		return;
	}
	actionBusy = true;
	error = '';
	try {
		await api(`admin/world/${personaId}/pause`, 'PATCH', { paused: !currentlyPaused });
		toast.show(currentlyPaused ? '캐릭터 월드를 재개했어요' : '캐릭터 월드를 정지했어요');
		await reload();
	} catch {
		error = '상태를 변경하지 못했어요.';
	} finally {
		actionBusy = false;
	}
}

async function manualTick(personaId: string): Promise<void> {
	if (actionBusy) {
		return;
	}
	actionBusy = true;
	error = '';
	try {
		await api(`admin/world/${personaId}/tick`, 'POST');
		toast.show('수동 1회 실행을 요청했어요');
		await reload();
	} catch {
		error = '수동 틱을 실행하지 못했어요. 호출 중지·예산·워커 상태를 확인해 주세요.';
	} finally {
		actionBusy = false;
	}
}

onMount(() => {
	void reload();
	const timer = setInterval(() => {
		elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader active="world" title="펜팔들의 하루" {busy} {onBack} {onNavigate} onReload={reload} {onLogout} />

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		{#if report && runtime}
			<section class="grid gap-4 rounded-panel border p-4 sm:p-5 {toneBannerClass(runtime.tone)}">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div class="grid min-w-0 gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="rounded-full bg-card/85 px-2.5 py-0.5 text-micro font-bold text-ink-1">
								{runtime.badge}
							</span>
							<span class="text-micro font-semibold opacity-90 tnum">
								DB scheduler: {report.scheduler}
							</span>
						</div>
						<h2 class="text-lg font-bold text-ink-1">{runtime.headline}</h2>
						<p class="text-caption leading-relaxed text-ink-2">{runtime.detail}</p>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<span class="rounded-full bg-card px-3 py-1 text-micro font-bold text-ink-2 tnum">
							평온 {densityCounts.calm}
						</span>
						<span class="rounded-full bg-info-bg px-3 py-1 text-micro font-bold text-info-ink tnum">
							진전 {densityCounts.progress}
						</span>
						<span class="rounded-full bg-confirm-bg px-3 py-1 text-micro font-bold text-confirm-ink tnum">
							해프닝 {densityCounts.happening}
						</span>
					</div>
				</div>

				<div class="grid gap-3 border-t border-hairline pt-3 sm:grid-cols-2">
					<div class="grid gap-1.5">
						<div class="flex items-center justify-between gap-2 text-caption font-semibold text-ink-1">
							<span>휴면 진입까지 남은 일수</span>
							<span class="tnum">{report.lastActive ? `D-${runtime.idleDaysLeft}` : '첫 로그인 대기'}</span>
						</div>
						<div class="h-2 w-full overflow-hidden rounded-full bg-card/80">
							<div class="h-full w-(--w) rounded-full bg-accent" style="--w: {idlePct}%"></div>
						</div>
					</div>
					<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-card/80 px-3 py-2 text-caption text-ink-2">
						<span class="inline-flex items-center gap-1.5 font-semibold text-ink-1">
							<Clock3 size={14} class="text-accent" aria-hidden="true" />
							<span>다음 예정 틱</span>
						</span>
						<span class="font-bold text-ink-1 tnum">
							{!runtime.autoTickRunning
								? runtime.badge
								: Number.isFinite(nextTickMs)
									? `약 ${Math.max(0, Math.ceil((nextTickMs - now) / 60_000))}분 후`
									: '일정 대기'}
						</span>
					</div>
				</div>
			</section>

			<section class="grid min-w-0 gap-3 rounded-panel border border-hairline bg-card p-4 sm:p-5">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<div class="grid gap-0.5">
						<h2 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<CalendarDays size={18} class="text-accent" aria-hidden="true" />
							<span>16인 × 7일 타임라인 · 사건 밀도</span>
						</h2>
						<p class="text-micro text-ink-3">예정은 UTC 기준, 완료는 현지 날짜 기준이에요.</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<select
							aria-label="월드 언어"
							class="min-h-10 rounded-tile border border-hairline bg-tile px-3 text-caption font-semibold text-ink-1"
							bind:value={language}
						>
							<option value="">언어 전체</option>
							<option value="ja">일본어</option>
							<option value="en">영어</option>
						</select>
						<select
							aria-label="월드 상태"
							class="min-h-10 rounded-tile border border-hairline bg-tile px-3 text-caption font-semibold text-ink-1"
							bind:value={phase}
						>
							<option value="">상태 전체</option>
							{#each ['정지', '실행 중', '재시도', '오류', '대기', '예정'] as option (option)}
								<option value={option}>{option}</option>
							{/each}
						</select>
					</div>
				</div>

				<div class="overflow-x-auto">
					<table class="w-full min-w-[720px] border-collapse text-left text-caption">
						<thead>
							<tr class="border-b border-hairline text-micro font-bold text-ink-3">
								<th class="py-2 pr-3">펜팔</th>
								<th class="px-2 py-2">84시간 주기</th>
								<th class="px-2 py-2">최근 사건 밀도</th>
								{#each dayColumns as day (day)}
									<th class="px-1.5 py-2 text-center tnum">{day.slice(5)}</th>
								{/each}
							</tr>
						</thead>
						<tbody>
							{#each filteredPeople as person (person.id)}
								{@const personStage = stageOf(person, now)}
								{@const lang = personaLanguage(person, report.languages)}
								{@const cyclePct = cyclePercent(person, now)}
								<tr class="border-b border-hairline last:border-b-0 {selected?.id === person.id ? 'bg-accent-soft' : ''}">
									<td class="py-2.5 pr-3">
										<button
											type="button"
											class="grid cursor-pointer gap-0.5 text-left"
											onclick={() => {
												selectedId = person.id;
											}}
										>
											<span class="font-bold text-ink-1 hover:text-accent">{personaLabel(person)}</span>
											<span class="text-micro text-ink-3">
												{lang === 'ja' ? 'JA' : lang === 'en' ? 'EN' : lang} · {personStage}
											</span>
										</button>
									</td>
									<td class="px-2 py-2.5">
										<div class="flex items-center gap-2">
											<div class="h-1.5 w-20 overflow-hidden rounded-full bg-tile">
												<div class="h-full w-(--w) rounded-full bg-accent" style="--w: {cyclePct}%"></div>
											</div>
											<span class="text-micro text-ink-3 tnum">{cyclePct}%</span>
										</div>
									</td>
									<td class="px-2 py-2.5">
										<div class="flex flex-wrap gap-1">
											{#each (person.episodes ?? []).slice(0, 6) as ep, idx (`${person.id}-${ep.date}-${idx}`)}
												{@const meta = densityMeta(ep.kind)}
												<span class="rounded-full px-1.5 py-0.5 text-micro font-bold {meta.chipClass}">
													{meta.label}
												</span>
											{:else}
												<span class="text-micro text-ink-3">기록 없음</span>
											{/each}
										</div>
									</td>
									{#each dayColumns as day (day)}
										{@const daySlots = slots(person, day, personStage, now)}
										<td class="px-1.5 py-2.5 text-center">
											{#each daySlots as label, sIdx (`${day}-${label}-${sIdx}`)}
												<span class="inline-block rounded-full px-1.5 py-0.5 text-micro font-bold {label.includes('완료')
													? 'bg-ok-bg text-ok-ink'
													: label === '오류'
														? 'bg-error-bg text-error-ink'
														: label === '재시도'
															? 'bg-confirm-bg text-confirm-ink'
															: 'bg-accent-soft text-accent'}">
													{label === '완료(현지)' ? '완료' : label}
												</span>
											{:else}
												<span class="text-micro text-ink-3">—</span>
											{/each}
										</td>
									{/each}
								</tr>
							{:else}
								<tr>
									<td colspan={10} class="py-8 text-center text-caption text-ink-3">
										조건에 맞는 캐릭터가 없어요.
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>

			<section aria-label="펜팔 선택" class="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-4">
				{#each filteredPeople as person (person.id)}
					{@const personStage = stageOf(person, now)}
					{@const lang = personaLanguage(person, report.languages)}
					{@const isSelected = selected?.id === person.id}
					<button
						type="button"
						aria-pressed={isSelected}
						onclick={() => {
							selectedId = person.id;
						}}
						class="flex min-w-0 cursor-pointer flex-col gap-1 rounded-panel border px-3.5 py-3 text-left transition-colors {isSelected
							? 'border-accent bg-accent-soft ring-1 ring-accent'
							: 'border-hairline bg-card hover:bg-tile'}"
					>
						<span class="flex w-full min-w-0 flex-wrap items-center justify-between gap-1 text-micro text-ink-3">
							<span class="truncate">{person.city || person.id} · {lang === 'en' ? '영어' : '일본어'}</span>
							<span class="font-bold text-accent">{personStage}</span>
						</span>
						<strong class="truncate text-base font-bold text-ink-1" title={personaLabel(person)}>
							{personaLabel(person)}{isSelected ? ' ✓' : ''}
						</strong>
						<span class="line-clamp-1 text-caption text-ink-2">
							{person.headline || person.goal || '아직 기록된 근황이 없어요'}
						</span>
					</button>
				{/each}
			</section>

			{#if selected}
				{@const person = selected}
				{@const lang = personaLanguage(person, report.languages)}
				{@const cyclePct = cyclePercent(person, now)}
				{@const isPhotoGoal = /렌즈|전시|사진|카메라/.test(person.goal || '')}
				{@const subtitleParts = [
					personaLabel(person),
					person.city,
					person.job,
					lang === 'en' ? '영어' : '일본어'
				].filter(Boolean)}
				<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)]">
					<section class="grid min-w-0 gap-5">
						<article class="overflow-hidden rounded-panel border border-hairline bg-card">
							<div class="relative isolate overflow-hidden bg-accent px-5 py-6 text-on-accent sm:px-7">
								<svg aria-hidden="true" viewBox="0 0 240 120" class="absolute right-0 bottom-0 -z-10 h-32 opacity-40 max-sm:opacity-20">
									<circle cx="167" cy="41" r="24" fill="#ffdb9f"></circle>
									<path d="M0 120L88 43l20 -1 44 36 56 -13 32 10v45" fill="#a0cabe"></path>
									<path d="M68 60l20-17 20 -1 20 17-14 -4 -7 6 -12 -6 -9 7 -7 -5" fill="white"></path>
									<path d="M0 88Q50 60 130 86T240 82V120H0" fill="#428678"></path>
									<path d="M0 117Q54 87 126 96T240 76V120H0" fill="#0b4a40"></path>
									<path d="M176 90V74l12-9 12 9v16M208 86V62l13-8 13 8v24" fill="#d7e6d9"></path>
									<path d="M172 75l16-12 16 12M204 63l17-12 17 12" fill="#124539"></path>
									<path d="M65 20q4-3 9 2 4-6 8-4M96 11q4-3 7 2 4-6 8-4" fill="none" stroke="white" stroke-width="1.5"></path>
								</svg>
								<div class="flex flex-wrap items-center gap-2 text-caption font-semibold">
									<span class="[overflow-wrap:anywhere]">{subtitleParts.join(' · ')}</span>
									<span class="rounded-full bg-card/20 px-2 py-0.5 text-micro font-bold">
										{stageOf(person, now)}
									</span>
								</div>
								<h2 class="mt-5 flex items-start gap-2 text-xl font-bold [overflow-wrap:anywhere]">
									{#if isPhotoGoal}
										<Camera size={21} class="mt-0.5 shrink-0" aria-hidden="true" />
									{:else}
										<CookingPot size={21} class="mt-0.5 shrink-0" aria-hidden="true" />
									{/if}
									<span>{person.goal || '아직 설정된 장기 목표가 없어요'}</span>
								</h2>
								<div class="mt-3 flex flex-wrap items-center gap-3 text-xs font-bold">
									<div class="h-1.5 w-44 max-w-2/3 overflow-hidden rounded-full bg-card/25">
										<div class="h-full w-(--w) rounded-full bg-card" style="--w: {cyclePct}%"></div>
									</div>
									<span class="tnum">84시간 주기 {cyclePct}%</span>
								</div>
								<div class="mt-4 flex flex-wrap items-center gap-2">
									<button
										type="button"
										disabled={actionBusy}
										class="inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-tile bg-card px-3 text-caption font-bold text-ink-1 hover:bg-tile disabled:opacity-50"
										onclick={() => togglePause(person.id, person.status === 'paused')}
									>
										{#if person.status === 'paused'}
											<Play size={14} aria-hidden="true" />
											<span>재개</span>
										{:else}
											<Pause size={14} aria-hidden="true" />
											<span>정지</span>
										{/if}
									</button>
									<button
										type="button"
										disabled={actionBusy || person.status === 'paused' || report.paused || !report.workerEnabled}
										class="inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-tile border border-card/40 bg-card/15 px-3 text-caption font-bold text-on-accent hover:bg-card/25 disabled:cursor-default disabled:opacity-50"
										onclick={() => manualTick(person.id)}
									>
										<Zap size={14} aria-hidden="true" />
										<span>1회 실행</span>
									</button>
								</div>
							</div>

							<div class="grid gap-3 p-5 text-body leading-relaxed sm:px-7">
								<h3 class="text-base font-bold text-ink-1">오늘의 장면</h3>
								<p class="text-sm text-ink-1 [overflow-wrap:anywhere]">
									{person.headline || '아직 갱신된 한 줄 근황이 없어요.'}
								</p>
								<dl class="grid gap-2 text-sm text-ink-2">
									<div class="grid grid-cols-[4.5rem_minmax(0,1fr)] gap-2">
										<dt class="font-semibold text-accent">식사</dt>
										<dd class="[overflow-wrap:anywhere]">{person.anchors?.meal || '기록 없음'}</dd>
									</div>
									<div class="grid grid-cols-[4.5rem_minmax(0,1fr)] gap-2">
										<dt class="font-semibold text-accent">출근길</dt>
										<dd class="[overflow-wrap:anywhere]">{person.anchors?.commute || '기록 없음'}</dd>
									</div>
									<div class="grid grid-cols-[4.5rem_minmax(0,1fr)] gap-2">
										<dt class="font-semibold text-accent">일상 단서</dt>
										<dd class="[overflow-wrap:anywhere]">{person.anchors?.detail || '기록 없음'}</dd>
									</div>
								</dl>
								<div class="mt-1 flex flex-wrap items-center gap-2 border-t border-hairline pt-3 text-micro text-ink-3 tnum">
									<span class="rounded-full bg-tile px-2.5 py-1 font-semibold text-ink-2">
										관람 예정 {person.pending}건
									</span>
									<span class="rounded-full bg-tile px-2.5 py-1 font-semibold text-ink-2">
										완료 {person.completed}건
									</span>
									<span>다음 틱: {person.catchup && !person.retry ? '공백 요약 대기' : formatDateTime(person.retry || person.next)}</span>
								</div>
							</div>
						</article>
					</section>

					<section class="grid min-w-0 gap-5">
						<article class="rounded-panel border border-hairline bg-card p-5 sm:px-7">
							<h3 class="mb-4 flex items-center gap-2 text-base font-bold text-ink-1">
								<BookOpen size={18} class="text-accent" aria-hidden="true" />
								<span>지나온 시간</span>
							</h3>
							<ol class="ml-1 max-h-80 overflow-y-auto">
								{#each person.episodes ?? [] as ep, idx (`${person.id}-${ep.date}-${idx}`)}
									{@const meta = densityMeta(ep.kind)}
									<li class="relative ml-1 border-l border-hairline pl-5 pb-4 last:pb-0">
										<span class="absolute top-1.5 -left-1 size-2 rounded-full {idx === 0 ? 'bg-accent' : 'bg-hairline'}" aria-hidden="true"></span>
										<div class="flex flex-wrap items-center gap-1.5">
											<span class="text-xs font-semibold text-accent tnum">{ep.date}</span>
											<span class="rounded-full px-1.5 py-0.5 text-micro font-bold {meta.chipClass}">{meta.label}</span>
										</div>
										<p class="mt-1 text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{ep.text}</p>
									</li>
								{:else}
									<li class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
										아직 생성된 공용 에피소드가 없어요.
									</li>
								{/each}
							</ol>
						</article>

						<article class="rounded-panel border border-hairline bg-card p-5 sm:px-7">
							<h3 class="mb-3 flex items-center gap-2 text-base font-bold text-ink-1">
								<Sparkles size={18} class="text-accent" aria-hidden="true" />
								<span>공개 카탈로그 사건</span>
							</h3>
							<div class="grid gap-2">
								{#each person.events ?? [] as ev, idx (`${ev.workId}-${ev.kind}-${idx}`)}
									<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-tile px-3 py-2 text-caption">
										<span class="font-bold text-ink-1 [overflow-wrap:anywhere]">{ev.workId}</span>
										<span class="flex items-center gap-1.5 text-micro text-ink-3 tnum">
											<span class="rounded-full bg-card px-2 py-0.5 font-bold text-ink-2">{ev.kind}</span>
											<span>{ev.date}</span>
										</span>
									</div>
								{:else}
									<p class="rounded-tile bg-tile px-3 py-4 text-center text-caption text-ink-3">
										기록된 공개 카탈로그 사건이 없어요.
									</p>
								{/each}
							</div>
						</article>

						<p class="flex items-start gap-2 rounded-panel border border-hairline bg-tile p-4 text-caption leading-relaxed text-ink-2">
							<ShieldCheck size={16} class="mt-0.5 shrink-0 text-accent" aria-hidden="true" />
							<span>
								이 화면은 공용 세계선 상태(`daily_anchors`, `persona_episodes`, 공개 `persona_events`)만 표시해요.
								개인 편지 본문, 표현 노트, 관계 기억, 사용자 첨부 사진, 추천인 신원은 표시하지 않아요.
							</span>
						</p>
					</section>
				</div>
			{/if}
		{:else if !error}
			<p class="py-16 text-center text-caption text-ink-3">월드 상태를 불러오는 중…</p>
		{/if}
	</main>
</div>
