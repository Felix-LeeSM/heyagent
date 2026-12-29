<script lang="ts">
import {
	AlertTriangle,
	CalendarDays,
	Clock3,
	RotateCcw,
	Search,
	ShieldCheck,
	Zap
} from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Checkbox } from '#lib/components/ui/checkbox/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import {
	cyclePercent,
	densityMeta,
	personaLabel,
	personaLanguage,
	runtimeToneToBadge,
	schedulerLabel,
	slotBadgeTone,
	stageOf
} from '#lib/domain/operator.ts';
import { adminPathFor } from '#lib/domain/routes.ts';
import { slots } from '#lib/domain/timeline.ts';
import OperatorHeader from '#lib/screens/OperatorHeader.svelte';
import { createOperatorState } from '#lib/state/operator.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	onLogout: () => void;
}

let { onLogout }: Props = $props();

const ctrl = createOperatorState({
	notify: (message) => toast.show(message)
});

let selectedIds = $state<string[]>([]);

const idlePct = $derived(ctrl.runtime ? Math.round((ctrl.runtime.idleDaysLeft / 14) * 100) : 0);

const bannerToneClasses = {
	ok: 'border-ok-ink/25 bg-ok-bg text-ok-ink',
	danger: 'border-error-ink/25 bg-error-bg text-error-ink',
	warn: 'border-confirm-ink/25 bg-confirm-bg text-confirm-ink',
	info: 'border-info-ink/25 bg-info-bg text-info-ink'
} as const;

const canRunAi = $derived(
	Boolean(
		ctrl.report &&
			!ctrl.report.paused &&
			ctrl.report.workerEnabled &&
			ctrl.report.limit > 0 &&
			ctrl.gauge.spent + ctrl.gauge.held < ctrl.report.limit
	)
);

const statusCounts = $derived.by(() => {
	const counts = { ok: 0, retrying: 0, paused: 0, error: 0 };
	for (const person of ctrl.report?.people ?? []) {
		const phase = stageOf(person, ctrl.now);
		if (phase === '정지') {
			counts.paused += 1;
		} else if (phase === '재시도') {
			counts.retrying += 1;
		} else if (phase === '오류') {
			counts.error += 1;
		} else {
			counts.ok += 1;
		}
	}
	return counts;
});

const allFilteredSelected = $derived(
	ctrl.filteredPeople.length > 0 && ctrl.filteredPeople.every((p) => selectedIds.includes(p.id))
);

const selectedEligibleIds = $derived(
	selectedIds.filter((id) => {
		const p = ctrl.filteredPeople.find((item) => item.id === id);
		if (!p) {
			return false;
		}
		const phase = stageOf(p, ctrl.now);
		return phase !== '정지' && phase !== '오류' && phase !== '재시도';
	})
);

const activeFilteredIds = $derived(
	ctrl.filteredPeople
		.filter((p) => {
			const phase = stageOf(p, ctrl.now);
			return phase !== '정지' && phase !== '오류' && phase !== '재시도';
		})
		.map((p) => p.id)
);

function stageTone(phase: string): 'ok' | 'warn' | 'danger' | 'neutral' | 'info' {
	if (phase === '정지') {
		return 'neutral';
	}
	if (phase === '오류') {
		return 'danger';
	}
	if (phase === '재시도') {
		return 'warn';
	}
	if (phase === '대기') {
		return 'info';
	}
	return 'ok';
}

function toggleSelect(id: string): void {
	if (selectedIds.includes(id)) {
		selectedIds = selectedIds.filter((item) => item !== id);
	} else {
		selectedIds = [...selectedIds, id];
	}
}

function toggleSelectAll(): void {
	if (allFilteredSelected) {
		const visible = new Set(ctrl.filteredPeople.map((p) => p.id));
		selectedIds = selectedIds.filter((id) => !visible.has(id));
	} else {
		selectedIds = [...new Set([...selectedIds, ...ctrl.filteredPeople.map((p) => p.id)])];
	}
}

async function runBulk(ids: string[], label: string): Promise<void> {
	const completed = await ctrl.triggerBulkTick(ids, label);
	if (completed) {
		selectedIds = [];
	}
}

onMount(() => {
	void ctrl.reload('펜팔 일상 현황을 불러오지 못했어요.');
	const timer = setInterval(() => {
		ctrl.elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader
		active="world"
		title="펜팔 관리"
		busy={ctrl.busy}
		onReload={() => void ctrl.reload('펜팔 일상 현황을 불러오지 못했어요.')}
		{onLogout}
	/>

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if ctrl.error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{ctrl.error}
			</p>
		{/if}

		{#if ctrl.report && ctrl.runtime}
			{@const report = ctrl.report}
			{@const runtime = ctrl.runtime}
			{@const tone = runtimeToneToBadge(runtime.tone)}
			<section class="grid gap-4 rounded-panel border p-4 sm:p-5 {bannerToneClasses[tone as keyof typeof bannerToneClasses] ?? bannerToneClasses.info}">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div class="grid min-w-0 gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<Badge tone="outline" class="border-transparent bg-card/85 px-2.5 text-micro text-ink-1">
								{runtime.badge}
							</Badge>
							<span class="text-micro font-semibold opacity-90 tnum">
								자동 일정: {schedulerLabel(report.scheduler)}
							</span>
						</div>
						<h2 class="text-lg font-bold text-ink-1">{runtime.headline}</h2>
						<p class="text-caption leading-relaxed text-ink-2">
							{runtime.detail} · 정상 {statusCounts.ok}명 · 재시도 {statusCounts.retrying}명 · 오류 {statusCounts.error}명 · 정지 {statusCounts.paused}명
						</p>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<Badge tone="outline" class="border-transparent bg-card px-3 py-1 text-micro tnum">
							평온 {ctrl.densityCounts.calm}
						</Badge>
						<Badge tone="info" class="px-3 py-1 text-micro tnum">진전 {ctrl.densityCounts.progress}</Badge>
						<Badge tone="warn" class="px-3 py-1 text-micro tnum">해프닝 {ctrl.densityCounts.happening}</Badge>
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
							<span>다음 일상 갱신</span>
						</span>
						<span class="font-bold text-ink-1 tnum">
							{!runtime.autoTickRunning
								? runtime.badge
								: Number.isFinite(ctrl.nextTickMs)
									? `약 ${Math.max(0, Math.ceil((ctrl.nextTickMs - ctrl.now) / 60_000))}분 후`
									: '일정 대기'}
						</span>
					</div>
				</div>
			</section>

			<Card variant="bordered" class="gap-3 rounded-panel p-4 sm:p-5">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<div class="grid gap-0.5">
						<h2 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<CalendarDays size={18} class="text-accent" aria-hidden="true" />
							<span>{ctrl.filteredPeople.length}명 × 7일 일상 일정표 · 분위기 분포</span>
						</h2>
						<p class="text-micro text-ink-3">
							캐릭터 이름을 누르면 일상·기억·설정을 함께 다듬는 통합 상세 화면으로 이동해요.
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<div class="relative w-full sm:w-56">
							<Search size={14} class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-3" aria-hidden="true" />
							<Input
								aria-label="이름 또는 도시 검색"
								placeholder="이름 · 도시 · 직업 검색"
								class="min-h-10 bg-tile py-2 pr-3 pl-9 text-caption"
								bind:value={ctrl.worldSearch}
							/>
						</div>
						<div class="w-32">
							<NativeSelect aria-label="언어 필터" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.worldLanguage}>
								<option value="">언어 전체</option>
								<option value="ja">일본어</option>
								<option value="en">영어</option>
							</NativeSelect>
						</div>
						<div class="w-32">
							<NativeSelect aria-label="상태 필터" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.worldPhase}>
								<option value="">상태 전체</option>
								{#each ['정지', '실행 중', '재시도', '오류', '대기', '예정'] as option (option)}
									<option value={option}>{option}</option>
								{/each}
							</NativeSelect>
						</div>
					</div>
				</div>

				<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile border border-hairline bg-tile px-3.5 py-2.5">
					<div class="flex flex-wrap items-center gap-2 text-caption text-ink-2">
						{#if ctrl.bulkProgress}
							<strong class="text-ink-1 tnum">
								{ctrl.bulkProgress.completed} / {ctrl.bulkProgress.total} 처리 중
							</strong>
							<Button
								variant="outline"
								size="sm"
								disabled={ctrl.bulkCancelling}
								class="cursor-pointer rounded-tile bg-card px-2.5 text-micro"
								onclick={() => ctrl.cancelBulkTick()}
							>
								{ctrl.bulkCancelling ? '중단 중…' : '중단'}
							</Button>
						{:else}
							<strong class="text-ink-1 tnum">선택 {selectedIds.length}명</strong>
							<span>·</span>
							<span>정지·재시도·오류 상태는 일괄 틱에서 자동 제외돼요.</span>
						{/if}
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<Button
							variant="outline"
							size="sm"
							disabled={ctrl.actionBusy || !canRunAi || selectedEligibleIds.length === 0}
							class="min-h-9 cursor-pointer rounded-tile bg-card"
							onclick={() => void runBulk(selectedEligibleIds, `선택 ${selectedEligibleIds.length}명 일괄 틱`)}
						>
							<Zap size={13} aria-hidden="true" />
							<span>선택 {selectedEligibleIds.length}명 일괄 틱</span>
						</Button>
						<Button
							size="sm"
							disabled={ctrl.actionBusy || !canRunAi || activeFilteredIds.length === 0}
							class="min-h-9 cursor-pointer rounded-tile"
							onclick={() => void runBulk(activeFilteredIds, `활성 전체 ${activeFilteredIds.length}명 틱`)}
						>
							<Zap size={13} aria-hidden="true" />
							<span>활성 전체 틱 ({activeFilteredIds.length})</span>
						</Button>
					</div>
				</div>

				<div class="overflow-x-auto">
					<table class="w-full min-w-[52rem] border-collapse text-left text-caption">
						<thead>
							<tr class="border-b border-hairline text-micro font-bold text-ink-3">
								<th class="w-9 py-2 pr-1">
									<Checkbox aria-label="전체 선택" checked={allFilteredSelected} onchange={toggleSelectAll} />
								</th>
								<th class="py-2 pr-3">펜팔</th>
								<th class="px-2 py-2">84시간 주기</th>
								<th class="px-2 py-2">최근 사건 밀도</th>
								{#each ctrl.dayColumns as day (day)}
									<th class="px-1.5 py-2 text-center tnum">{day.slice(5)}</th>
								{/each}
								<th class="py-2 pl-3 text-right">빠른 작업</th>
							</tr>
						</thead>
						<tbody>
							{#each ctrl.filteredPeople as person (person.id)}
								{@const personStage = stageOf(person, ctrl.now)}
								{@const lang = personaLanguage(person, report.languages)}
								{@const cyclePct = cyclePercent(person, ctrl.now)}
								{@const needsRetry = personStage === '재시도' || personStage === '오류'}
								<tr class="border-b border-hairline last:border-b-0 hover:bg-tile/50">
									<td class="py-2.5 pr-1 align-middle">
										<Checkbox
											aria-label="{personaLabel(person)} 선택"
											checked={selectedIds.includes(person.id)}
											onchange={() => toggleSelect(person.id)}
										/>
									</td>
									<td class="py-2.5 pr-3">
										<div class="grid gap-0.5">
											<div class="flex flex-wrap items-center gap-1.5">
												<a
													href={adminPathFor('persona', person.id)}
													class="font-bold text-ink-1 hover:text-accent hover:underline"
												>
													{personaLabel(person)}
												</a>
												{#if person.city}
													<span class="text-micro text-ink-3">{person.city}</span>
												{/if}
												<Badge tone={stageTone(personStage)} class="px-1.5 text-micro">{personStage}</Badge>
												{#if person.overridden}
													<Badge tone="warn" class="px-1.5 text-micro">수정됨</Badge>
												{/if}
											</div>
											<span class="text-micro text-ink-3">
												{lang === 'ja' ? 'JA' : lang === 'en' ? 'EN' : lang}{person.job ? ` · ${person.job}` : ''}
											</span>
											{#if person.error || personStage === '정지'}
												<span class="inline-flex items-center gap-1 text-micro font-semibold {personStage === '오류' ? 'text-error-ink' : personStage === '재시도' ? 'text-confirm-ink' : 'text-ink-3'}">
													<AlertTriangle size={11} class="shrink-0" aria-hidden="true" />
													<span>{personStage === '정지' ? '개별 정지 상태 · 재개 전까지 실행 제외' : `최근 오류: ${person.error}`}</span>
												</span>
											{/if}
										</div>
									</td>
									<td class="px-2 py-2.5">
										<div class="flex items-center gap-2">
											<div class="h-1.5 w-16 overflow-hidden rounded-full bg-tile">
												<div class="h-full w-(--w) rounded-full bg-accent" style="--w: {cyclePct}%"></div>
											</div>
											<span class="text-micro text-ink-3 tnum">{cyclePct}%</span>
										</div>
									</td>
									<td class="px-2 py-2.5">
										<div class="flex flex-wrap gap-1">
											{#each (person.episodes ?? []).slice(0, 3) as ep, idx (`${person.id}-${ep.date}-${idx}`)}
												{@const meta = densityMeta(ep.kind)}
												<Badge tone={meta.tone} class="px-1.5 text-micro">{meta.label}</Badge>
											{:else}
												<span class="text-micro text-ink-3">기록 없음</span>
											{/each}
										</div>
									</td>
									{#each ctrl.dayColumns as day (day)}
										{@const daySlots = slots(person, day, personStage, ctrl.now)}
										<td class="px-1.5 py-2.5 text-center">
											{#each daySlots as label, sIdx (`${day}-${label}-${sIdx}`)}
												<Badge tone={slotBadgeTone(label)} class="px-1.5 text-micro">
													{label === '완료(현지)' ? '완료' : label}
												</Badge>
											{:else}
												<span class="text-micro text-ink-3">—</span>
											{/each}
										</td>
									{/each}
									<td class="py-2.5 pl-3 text-right whitespace-nowrap">
										<div class="inline-flex items-center justify-end gap-1.5">
											{#if needsRetry}
												<Button
													variant="outline"
													size="sm"
													disabled={ctrl.actionBusy || !canRunAi}
													aria-label="{personaLabel(person)} 백오프 해제 재시도"
													class="min-h-8 cursor-pointer rounded-tile border-confirm-ink/40 bg-confirm-bg px-2 text-micro text-confirm-ink"
													onclick={() => void ctrl.triggerManualTick(person.id, { clearBackoff: true })}
												>
													<RotateCcw size={12} aria-hidden="true" />
													<span>재시도</span>
												</Button>
											{:else}
												<Button
													variant="outline"
													size="sm"
													disabled={ctrl.actionBusy || !canRunAi || person.status === 'paused'}
													aria-label="{personaLabel(person)} 지금 하루 갱신"
													class="min-h-8 cursor-pointer rounded-tile px-2 text-micro"
													onclick={() => void ctrl.triggerManualTick(person.id)}
												>
													<Zap size={12} aria-hidden="true" />
													<span>틱</span>
												</Button>
											{/if}
											<Button
												variant="ghost"
												size="sm"
												disabled={ctrl.actionBusy}
												aria-label="{personaLabel(person)} {person.status === 'paused' ? '재개' : '정지'}"
												class="min-h-8 cursor-pointer rounded-tile px-2 text-micro text-ink-2 hover:bg-tile"
												onclick={() => void ctrl.togglePersonaPause(person.id, person.status === 'paused')}
											>
												{person.status === 'paused' ? '재개' : '정지'}
											</Button>
										</div>
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan={12} class="py-8 text-center text-caption text-ink-3">
										조건에 맞는 캐릭터가 없어요.
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</Card>

			<p class="flex items-start gap-2 rounded-panel border border-hairline bg-tile p-4 text-caption leading-relaxed text-ink-2">
				<ShieldCheck size={16} class="mt-0.5 shrink-0 text-accent" aria-hidden="true" />
				<span>
					이 화면은 모든 사용자에게 공통으로 적용되는 캐릭터의 공용 일정과 상태만 표시해요.
					개인 편지 본문, 표현 노트, 관계 기억 원문, 사용자 첨부 사진은 표시하지 않아요.
				</span>
			</p>
		{:else if !ctrl.error}
			<p class="py-16 text-center text-caption text-ink-3">펜팔 일상을 불러오는 중…</p>
		{/if}
	</main>
</div>
