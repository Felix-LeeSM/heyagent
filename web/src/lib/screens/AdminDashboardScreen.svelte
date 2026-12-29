<script lang="ts">
import { onMount, tick } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import LoadingState from '#lib/components/ui/LoadingState.svelte';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import {
	cacheHitLabel,
	callPurposeLabel,
	callReasonLabel,
	callStatusLabel,
	formatDateTime,
	formatUsd,
	jobStatusLabel,
	runtimeToneToBadge,
	schedulerLabel,
	summarizeCacheSavings,
	summarizeCalls,
	summarizeOperations,
	toolCallLabel
} from '#lib/domain/operator.ts';
import OperatorControlsPanel from '#lib/screens/OperatorControlsPanel.svelte';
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

const maxDaily = $derived(Math.max(1, ...ctrl.dailyCounts.map((d) => d.count)));
const cacheSummary = $derived(summarizeCacheSavings(ctrl.filteredCalls));
let expandedCallIds = $state<Record<string, boolean>>({});

function toggleCallDetail(id: string): void {
	expandedCallIds = { ...expandedCallIds, [id]: !expandedCallIds[id] };
}

async function openFailure(id: string): Promise<void> {
	Object.assign(ctrl.filters, { user: '', persona: '', reason: '', status: '' });
	expandedCallIds = { ...expandedCallIds, [id]: true };
	await tick();
	const detail = document.getElementById(`call-detail-${id}`);
	detail?.focus();
	detail?.scrollIntoView({ block: 'center' });
}

const bannerToneClasses = {
	ok: 'border-ok-ink/25 bg-ok-bg text-ok-ink',
	danger: 'border-error-ink/25 bg-error-bg text-error-ink',
	warn: 'border-confirm-ink/25 bg-confirm-bg text-confirm-ink',
	info: 'border-info-ink/25 bg-info-bg text-info-ink'
} as const;

onMount(() => {
	void ctrl.reload();
	const timer = setInterval(() => {
		ctrl.elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader
		active="dashboard"
		title="운영 대시보드"
		busy={ctrl.busy}
		onReload={() => void ctrl.reload()}
		{onLogout}
	/>

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if ctrl.error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{ctrl.error}
			</p>
		{/if}

		{#if ctrl.report && ctrl.runtime}
			{@const data = ctrl.report}
			{@const ops = summarizeOperations(ctrl.monthCalls, data.time)}
			{@const runtime = ctrl.runtime}
			{@const tone = runtimeToneToBadge(runtime.tone)}
			<section class="grid gap-4 rounded-panel border p-4 sm:p-5 {bannerToneClasses[tone as keyof typeof bannerToneClasses] ?? bannerToneClasses.info}">
				<div class="grid min-w-0 gap-1">
					<div class="flex flex-wrap items-center gap-2">
						<Badge tone="outline" class="border-transparent bg-card/85 px-2.5 text-micro text-ink-1">
							{runtime.badge}
						</Badge>
						<span class="text-micro font-semibold opacity-90 tnum">
							자동 일정: {schedulerLabel(data.scheduler)} · 휴면까지 D-{runtime.idleDaysLeft}
						</span>
					</div>
					<h2 class="text-lg font-bold text-ink-1">{runtime.headline}</h2>
					<p class="text-caption leading-relaxed text-ink-2">{runtime.detail}</p>
				</div>
			</section>

			<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
				<div class="grid min-w-0 gap-5 lg:col-span-8">
					<Card variant="bordered" class="gap-4 rounded-panel p-4 sm:p-5">
						<div class="flex flex-wrap items-baseline justify-between gap-2">
							<h2 class="text-caption font-bold text-ink-2">이번 달 예산 · UTC</h2>
							<span class="text-micro font-semibold text-ink-3 tnum">잔여 {formatUsd(ctrl.gauge.remaining, 4)}</span>
						</div>

						<div class="flex flex-wrap items-baseline gap-2 tnum">
							<strong class="text-2xl font-bold tracking-tight text-ink-1">{formatUsd(ctrl.gauge.spent)}</strong>
							<span class="text-sm font-medium text-ink-3">/ {formatUsd(data.limit)}</span>
						</div>

						<div
							class="flex h-3 w-full overflow-hidden rounded-full bg-tile"
							role="img"
							aria-label="월 예산 {formatUsd(data.limit)} 중 {formatUsd(ctrl.gauge.spent)} 사용, {formatUsd(ctrl.gauge.held)} 예약"
						>
							<span class="h-full w-(--w) bg-accent" style="--w: {ctrl.gauge.spentPct}%"></span>
							<span class="h-full w-(--w) bg-pending" style="--w: {ctrl.gauge.heldPct}%"></span>
						</div>

						<div class="flex flex-wrap items-center justify-between gap-2 text-micro text-ink-3 tnum">
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-accent" aria-hidden="true"></span>
								<span>사용 {ctrl.gauge.spentPct}%</span>
							</span>
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-pending" aria-hidden="true"></span>
								<span>예약 금액 {formatUsd(ctrl.gauge.held)}</span>
							</span>
							<span class="font-bold text-ink-2">
								{data.paused ? 'AI 일시중지' : data.workerEnabled ? 'AI 자동 실행 중' : '자동 처리 꺼짐'}
							</span>
						</div>
					{#if data.searchLimit}
						<p class="text-caption text-ink-2 tnum">
							Google 검색 · 이번 달 {data.searchQueries ?? 0} / {data.searchLimit}회
							{#if data.searchPending} · 집계 대기 중 (새 검색 중지){:else if (data.searchQueries ?? 0) >= data.searchLimit} · 한도 도달{/if}
						</p>
					{/if}
					</Card>

					<section class="grid grid-cols-2 gap-3 sm:grid-cols-4">
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">이번 달 실행</p>
							<p class="text-lg font-bold text-ink-1 tnum">{ctrl.monthCalls.length.toLocaleString('en-US')}회</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">예약 금액</p>
							<p class="text-lg font-bold text-ink-1 tnum">{formatUsd(ctrl.gauge.held, 4)}</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">운영 중인 펜팔</p>
							<p class="text-lg font-bold text-ink-1 tnum">
								{ctrl.activePersonas}<span class="text-sm font-medium text-ink-3"> / {data.people.length}</span>
							</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">답장 대기 목록</p>
							<p class="text-lg font-bold text-ink-1 tnum">{data.queue.length}건</p>
						</Card>
					</section>

					<Card variant="bordered" class="min-w-0 gap-3 rounded-panel p-4 sm:p-5">
						<h2 class="text-base font-bold text-ink-1">AI 운영 현황</h2>
						<p class="text-micro text-ink-3">UTC 기준 · 완료된 호출만 집계합니다. 비용과 토큰은 기록된 값만 합산합니다.</p>
						<div class="grid gap-2 text-caption tnum sm:grid-cols-2">
							<p>오늘 {ops.today.count}건 · 성공률 {ops.today.success}</p>
							<p>이번 달 {ops.month.count}건 · 성공률 {ops.month.success}</p>
						</div>
						<h3 class="text-caption font-bold">이번 달 모델별 사용량</h3>
						<div class="grid gap-2 sm:grid-cols-2">
							{#each ops.models as item (item.model)}
								<div class="grid min-w-0 gap-1 rounded-tile bg-tile p-3 text-caption tnum">
									<strong>{item.model}</strong>
									<p>{item.count}건 · 실패율 {item.failure} · {formatUsd(item.cost,4)} · 평균 {item.latency===null?'—':item.latency+'ms'}</p>
									<p class="text-micro text-ink-3">입력 {item.input.toLocaleString('ko-KR')} (캐시 {item.cached.toLocaleString('ko-KR')} 포함) · 출력 {item.output.toLocaleString('ko-KR')} · 사고 {item.thinking.toLocaleString('ko-KR')} 토큰</p>
								</div>
							{:else}
								<p class="text-caption">완료된 호출이 없습니다.</p>
							{/each}
						</div>
						<p class="text-caption">이번 달 Google 검색 실패 {ops.searchFailures}건{#if data.searchLimit && !data.searchPending} · 잔여 검색 {Math.max(0,data.searchLimit-(data.searchQueries??0))}회{/if}</p>
						<h3 class="text-caption font-bold">이번 달 오류</h3>
						<div class="flex flex-wrap gap-2 text-caption">
							{#each ops.errors as [reason,count] (reason)}
								<span class="rounded-tile bg-error-bg px-2 py-1 text-error-ink">{reason} {count}건</span>
							{:else}
								<span>오류가 없습니다.</span>
							{/each}
						</div>
						{#if ops.recent.length}
							<p class="text-micro text-ink-3">최근 오류 최대 5건 · 선택하면 필터를 초기화하고 호출 기록을 엽니다.</p>
							{#each ops.recent as row (row.call.id)}
								<Button variant="unstyled" class="min-w-0 rounded-tile bg-tile p-3 text-left text-caption whitespace-normal hover:underline" onclick={()=>openFailure(row.call.id)}>
									{formatDateTime(row.call.time)} · {row.call.model} · {callReasonLabel(row.call.reason)} · {row.reason}
								</Button>
							{/each}
						{/if}
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-4 sm:p-5">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">최근 7일 실행 횟수</h2>
							<span class="text-micro text-ink-3 tnum">최대 {maxDaily}건</span>
						</div>
						<div class="grid h-36 grid-cols-7 items-end gap-2 pt-2">
							{#each ctrl.dailyCounts as d (d.day)}
								<div class="flex h-full min-w-0 flex-col items-center justify-end gap-1.5">
									<span class="text-micro font-semibold text-ink-3 tnum">{d.count}</span>
									<div class="flex h-20 w-full items-end justify-center">
										<span
											role="img"
											class="h-(--h) w-full max-w-8 rounded-t-sm {d.count > 0 ? 'bg-accent/85' : 'bg-tile'}"
											style="--h: {d.heightPct}%"
											aria-label="{d.day} {d.count}건"
										></span>
									</div>
									<span class="text-micro font-bold text-ink-2 tnum">{d.day.slice(5)}</span>
								</div>
							{/each}
						</div>
					</Card>

					<div class="grid grid-cols-[minmax(0,1fr)] gap-5 md:grid-cols-2">
						<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
							<h2 class="text-base font-bold text-ink-1">목적 · 사용자별 비용</h2>
							{#each ['reply', 'world_tick', 'admin_dry_run'] as purpose (purpose)}
								<div class="grid gap-0.5 rounded-tile bg-tile p-3 text-caption">
									<strong class="text-ink-1">{callPurposeLabel(purpose)}</strong>
									<span class="text-ink-2 tnum">{summarizeCalls(ctrl.monthCalls.filter((c) => c.purpose === purpose))}</span>
								</div>
							{/each}
							{#each data.users as u (u.id)}
								<div class="grid gap-0.5 rounded-tile border border-hairline bg-card p-3 text-caption">
									<p class="font-bold text-ink-1 [overflow-wrap:anywhere]">{u.name || `사용자 #${u.id}`}</p>
									<p class="text-ink-2 tnum">{summarizeCalls(ctrl.monthCalls.filter((c) => c.user === u.id))}</p>
								</div>
							{:else}
								<p class="text-caption text-ink-3">등록된 사용자가 없어요.</p>
							{/each}
						</Card>

						<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
							<div class="flex items-center justify-between gap-2">
								<h2 class="text-base font-bold text-ink-1">답장 대기 목록</h2>
								<span class="text-micro font-bold text-ink-3 tnum">{data.queue.length}건</span>
							</div>
							{#each data.queue as job (job.id)}
								<div class="grid gap-1 rounded-tile bg-tile p-3 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-1">
										<strong class="text-ink-1">#{job.id} · {job.persona} · 사용자 #{job.user}</strong>
										<Badge tone="outline" class="text-micro">{jobStatusLabel(job.status)}</Badge>
									</div>
									<p class="text-micro text-ink-2 tnum">
										시도 {job.attempt}회 · {job.error || '오류 없음'} · 배달 {formatDateTime(job.due)}
									</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									대기 중인 답장이 없어요.
								</p>
							{/each}
						</Card>
					</div>

					<Card variant="bordered" class="gap-3 rounded-panel p-4 sm:p-5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<div class="flex min-w-0 flex-wrap items-center gap-2">
								<h2 class="text-base font-bold text-ink-1">AI 사용 기록 · {ctrl.filteredCalls.length}건</h2>
								{#if cacheSummary.cachedTokens > 0}
									<Badge tone="info" class="max-w-full whitespace-normal text-micro leading-snug tnum">
										캐시 적중 {cacheSummary.cachedTokens.toLocaleString()} ({cacheSummary.hitPct}%)
									</Badge>
									{#if cacheSummary.savedMicros > 0}
										<Badge tone="ok" class="max-w-full whitespace-normal text-micro leading-snug tnum">
											절감 {formatUsd(cacheSummary.savedMicros, 4)}
										</Badge>
									{/if}
								{/if}
							</div>
							<span class="text-micro text-ink-3">본문·사진·기억 원문·툴 인자 미포함</span>
						</div>

						<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
							<NativeSelect aria-label="사용자" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.user}>
								<option value="">사용자 전체</option>
								{#each data.users as u (u.id)}
									<option value={u.id}>{u.name || u.id}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="펜팔" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.persona}>
								<option value="">펜팔 전체</option>
								{#each data.people as p (p.id)}
									<option value={p.id}>{p.name || p.id}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="사유" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.reason}>
								<option value="">사유 전체</option>
								{#each [...new Set(ctrl.calls.map((c) => c.reason))] as v (v)}
									<option value={v}>{callReasonLabel(v)}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="상태" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.status}>
								<option value="">상태 전체</option>
								{#each [...new Set(ctrl.calls.map((c) => c.status))] as v (v)}
									<option value={v}>{callStatusLabel(v)}</option>
								{/each}
							</NativeSelect>
						</div>

						<div class="grid gap-2">
							{#each ctrl.filteredCalls as c (c.id)}
								{@const expanded = Boolean(expandedCallIds[c.id])}
								{@const inputTokens = c.input ?? 0}
								{@const cachedTokens = c.cached ?? 0}
								{@const uncachedTokens = Math.max(0, inputTokens - cachedTokens)}
								{@const toolCalls = c.toolCalls ?? []}
								{@const toolRound = c.toolRound ?? 0}
								{@const totalTokens = inputTokens + (c.output ?? 0) + (c.thinking ?? 0)}
								<div class="grid gap-1.5 rounded-tile bg-tile px-3 py-2.5 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-2">
										<div class="flex min-w-0 flex-wrap items-center gap-1.5">
											<strong class="text-ink-1">{callReasonLabel(c.reason)}</strong>
											<Badge tone="outline" class="text-micro">{c.persona}</Badge>
											<Badge tone="outline" class="text-micro">{callStatusLabel(c.status)}</Badge>
											{#if c.error || c.diagnostic}
												<Badge tone="neutral" class="max-w-full whitespace-normal text-micro [overflow-wrap:anywhere]">
													실패 · {c.diagnostic || c.error}{c.finishReason ? ` · ${c.finishReason}` : ''}
												</Badge>
											{/if}
											{#if cachedTokens > 0 && inputTokens > 0}
												<Badge tone="ok" class="text-micro tnum">
													캐시 {Math.round((cachedTokens / inputTokens) * 100)}%
												</Badge>
											{/if}
											{#if toolCalls.length > 0}
												<Badge tone="info" class="text-micro tnum">툴 {toolCalls.length}건</Badge>
											{/if}
											{#if toolRound > 0}
												<Badge tone="neutral" class="text-micro tnum">라운드 +{toolRound}</Badge>
											{/if}
										</div>
										<div class="flex shrink-0 items-center gap-2">
											<span class="font-bold text-ink-1 tnum">{c.cost != null ? formatUsd(c.cost, 4) : '—'}</span>
											<Button
												variant="outline"
												size="sm"
												aria-expanded={expanded}
												aria-controls="call-detail-{c.id}"
												class="min-h-8 cursor-pointer rounded-tile bg-card px-2 text-micro"
												onclick={() => toggleCallDetail(c.id)}
											>
												{expanded ? '접기' : '상세'}
											</Button>
										</div>
									</div>
									<p class="text-micro text-ink-2 [overflow-wrap:anywhere] tnum">
										{formatDateTime(c.time)} · {c.user ? [c.name, c.handle ? `@${c.handle}` : '', `#${c.user}`].filter(Boolean).join(' ') : '공용 · 특정 사용자 없음'}
										· {c.model} · {c.error || '—'} · 작업 {c.ref} · 시도 {c.attempt}
									</p>
									<p class="text-micro text-ink-3 tnum">
										{c.catchup ? '공백 요약 · ' : ''}편지 {c.letters}통 · 사진 {c.photos ?? 0}장
										· 입력 {inputTokens} · {cacheHitLabel(c.input, c.cached)} · 출력 {c.output ?? 0} · 추론 {c.thinking ?? 0} · {c.latency ?? 0}ms
									</p>
									{#if expanded}
										<div id="call-detail-{c.id}" tabindex="-1" class="mt-1 grid grid-cols-1 gap-2 rounded-tile border border-hairline bg-card p-3 text-micro sm:grid-cols-2">
											<dl class="grid gap-1 text-ink-2 tnum">
												<dt class="font-bold text-ink-1">입력 · 캐시</dt>
												<dd>총 입력 {inputTokens.toLocaleString()} · 신규 {uncachedTokens.toLocaleString()}</dd>
												<dd>캐시 적중 {cachedTokens.toLocaleString()} ({inputTokens > 0 ? Math.round((cachedTokens / inputTokens) * 100) : 0}%)</dd>
												<dd>캐시 절감액 {c.savedMicros && c.savedMicros > 0 ? formatUsd(c.savedMicros, 4) : '$0.0000'}</dd>
											</dl>
											<dl class="grid gap-1 text-ink-2 tnum">
												<dt class="font-bold text-ink-1">출력 · 추론</dt>
												<dd>출력 {(c.output ?? 0).toLocaleString()} · 추론 {(c.thinking ?? 0).toLocaleString()}</dd>
												<dd>총 토큰 {totalTokens.toLocaleString()}</dd>
												<dd>티어 {c.tier || 'flex'} · 종료 {c.finishReason || '—'}</dd>
											</dl>
											<dl class="grid gap-1 text-ink-2 [overflow-wrap:anywhere]">
												<dt class="font-bold text-ink-1">툴 콜링</dt>
												<dd>{toolRound > 0 ? `툴 후속 ${toolRound}라운드` : '초기 호출'}</dd>
												<dd>
													{#if toolCalls.length > 0}
														{toolCalls.map((t) => {
															const label = toolCallLabel(t);
															return label === t ? t : `${label} (${t})`;
														}).join(', ')}
													{:else}
														호출된 툴 없음
													{/if}
												</dd>
											</dl>
											<dl class="grid gap-1 text-ink-2 tnum">
												<dt class="font-bold text-ink-1">비용 · 메타</dt>
												<dd>예약 {formatUsd(c.reserved, 4)} · 정산 {c.cost != null ? formatUsd(c.cost, 4) : '—'}</dd>
												<dd>지연 {c.latency ?? 0}ms · 작업 {c.ref} · 시도 {c.attempt}</dd>
												<dd>오류 {c.error || '없음'}{c.diagnostic ? ` · ${c.diagnostic}` : ''}</dd>
												<dd class="[overflow-wrap:anywhere]">호출 ID {c.id}</dd>
											</dl>
										</div>
									{/if}
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									조건에 맞는 실행 기록이 없어요.
								</p>
							{/each}
						</div>
					</Card>
				</div>

				<aside class="grid min-w-0 gap-5 lg:sticky lg:top-24 lg:col-span-4">
					{#key data}
						<OperatorControlsPanel
							{data}
							busy={ctrl.actionBusy}
							onIssueInvite={() => ctrl.issueInvite()}
							onIssueRecovery={(user) => ctrl.issueRecovery(user)}
							onSaveSettings={(settings) => ctrl.saveSettings(settings)}
							onRetryJob={(jobId) => ctrl.retryJob(jobId)}
							onAbandonJob={(jobId) => ctrl.abandonJob(jobId)}
						/>
					{/key}

				</aside>
			</div>
		{:else if !ctrl.error}
			<LoadingState label="운영 현황을 불러오는 중…" />
		{/if}
	</main>
</div>
