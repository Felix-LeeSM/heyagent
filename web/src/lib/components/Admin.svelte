<script lang="ts">
import { ArrowRight, Globe2 } from '@lucide/svelte';
import { onMount } from 'svelte';
import {
	type AdminCall,
	type AdminReport,
	formatDateTime,
	formatUsd,
	stageOf,
	toneBannerClass,
	utcDayOffset
} from '#lib/admin.ts';
import Controls from '#lib/components/Controls.svelte';
import OperatorHeader from '#lib/components/OperatorHeader.svelte';
import { describeWorldRuntime } from '#lib/domain/worldStatus.ts';
import { api } from '#lib/session.ts';

interface Props {
	onBack: () => void;
	onNavigate: (view: 'dashboard' | 'world') => void;
	onLogout: () => void;
}

let { onBack, onNavigate, onLogout }: Props = $props();

let report = $state<AdminReport>();
let calls = $state<AdminCall[]>([]);
let user = $state('');
let persona = $state('');
let reason = $state('');
let status = $state('');
let elapsed = $state(0);
let busy = $state(false);
let error = $state('');

let now = $derived(report ? Date.parse(report.time) + elapsed : 0);
let month = $derived(
	calls.filter(
		(c) =>
			report &&
			new Date(c.time).toISOString().slice(0, 7) === new Date(report.time).toISOString().slice(0, 7)
	)
);
let filtered = $derived(
	calls.filter(
		(c) =>
			(!user || user === c.user) &&
			(!persona || persona === c.persona) &&
			(!reason || reason === c.reason) &&
			(!status || status === c.status)
	)
);
let spent = $derived(month.reduce((n, c) => n + (c.cost ?? 0), 0));
let held = $derived(
	month.reduce((n, c) => n + (c.status === 'reserved' || c.status === 'failed' ? c.reserved : 0), 0)
);
let remaining = $derived(report ? Math.max(0, report.limit - spent - held) : 0);
let spentPct = $derived(
	report && report.limit > 0 ? Math.min(100, Math.round((spent / report.limit) * 100)) : 0
);
let heldPct = $derived(
	report && report.limit > 0 && held > 0
		? Math.min(100 - spentPct, Math.max(1, Math.round((held / report.limit) * 100)))
		: 0
);
let dailyCounts = $derived.by(() => {
	const r = report;
	if (!r) {
		return [];
	}
	return [6, 5, 4, 3, 2, 1, 0].map((offset) => {
		const day = utcDayOffset(r.time, -offset);
		return {
			day,
			count: calls.filter((c) => new Date(c.time).toISOString().slice(0, 10) === day).length
		};
	});
});
let maxDaily = $derived(Math.max(1, ...dailyCounts.map((d) => d.count)));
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
let activePersonas = $derived(
	report ? report.people.filter((p) => p.status !== 'paused').length : 0
);

function summarize(list: AdminCall[]): string {
	const cost = list.reduce((n, c) => n + (c.cost ?? 0), 0);
	const tokens = list.reduce((n, c) => n + (c.input ?? 0) + (c.output ?? 0) + (c.thinking ?? 0), 0);
	return `${list.length}회 · ${tokens.toLocaleString('en-US')} 토큰 · ${formatUsd(cost)}`;
}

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
	} catch {
		error = '관리 내역을 불러오지 못했어요.';
	} finally {
		busy = false;
	}
}

onMount(() => {
	void reload();
	const timer = setInterval(() => {
		elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});

const field =
	'min-h-10 min-w-0 rounded-tile border border-hairline bg-tile px-3 text-caption font-semibold text-ink-1 focus:border-accent focus:outline-none';
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader active="dashboard" title="운영 대시보드" {busy} {onBack} {onNavigate} onReload={reload} {onLogout} />

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		{#if report && runtime}
			{@const data = report}
			<section class="grid gap-4 rounded-panel border p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:p-5 {toneBannerClass(runtime.tone)}">
				<div class="grid min-w-0 gap-1">
					<div class="flex flex-wrap items-center gap-2">
						<span class="rounded-full bg-card/85 px-2.5 py-0.5 text-micro font-bold text-ink-1">
							{runtime.badge}
						</span>
						<span class="text-micro font-semibold opacity-90 tnum">
							DB scheduler: {data.scheduler} · D-{runtime.idleDaysLeft}
						</span>
					</div>
					<h2 class="text-lg font-bold text-ink-1">{runtime.headline}</h2>
					<p class="text-caption leading-relaxed text-ink-2">{runtime.detail}</p>
				</div>
				<button
					type="button"
					class="inline-flex min-h-11 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-card px-4 text-caption font-bold text-accent transition-colors hover:bg-tile"
					onclick={() => onNavigate('world')}
				>
					<Globe2 size={16} aria-hidden="true" />
					<span>펜팔들의 하루 열기</span>
					<ArrowRight size={15} aria-hidden="true" />
				</button>
			</section>

			<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
				<div class="grid min-w-0 gap-5 lg:col-span-8">
					<section class="grid gap-4 rounded-panel border border-hairline bg-card p-4 sm:p-5">
						<div class="flex flex-wrap items-baseline justify-between gap-2">
							<h2 class="text-caption font-bold text-ink-2">이번 달 예산 · UTC</h2>
							<span class="text-micro font-semibold text-ink-3 tnum">잔여 {formatUsd(remaining, 4)}</span>
						</div>

						<div class="flex flex-wrap items-baseline gap-2 tnum">
							<strong class="text-2xl font-bold tracking-tight text-ink-1">{formatUsd(spent)}</strong>
							<span class="text-sm font-medium text-ink-3">/ {formatUsd(data.limit)}</span>
						</div>

						<div
							class="flex h-3 w-full overflow-hidden rounded-full bg-tile"
							role="img"
							aria-label="월 예산 {formatUsd(data.limit)} 중 {formatUsd(spent)} 사용, {formatUsd(held)} 예약"
						>
							<span class="h-full w-(--w) bg-accent" style="--w: {spentPct}%"></span>
							<span class="h-full w-(--w) bg-pending" style="--w: {heldPct}%"></span>
						</div>

						<div class="flex flex-wrap items-center justify-between gap-2 text-micro text-ink-3 tnum">
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-accent" aria-hidden="true"></span>
								<span>사용 {spentPct}%</span>
							</span>
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-pending" aria-hidden="true"></span>
								<span>예약·미확정 {formatUsd(held)}</span>
							</span>
							<span class="font-bold text-ink-2">
								{data.paused ? '호출 중지' : data.workerEnabled ? '호출 허용' : '워커 꺼짐'}
							</span>
						</div>
					</section>

					<section class="grid grid-cols-2 gap-3 sm:grid-cols-4">
						<div class="rounded-panel border border-hairline bg-card p-3.5">
							<p class="text-micro font-bold text-ink-3">월 호출 수</p>
							<p class="mt-1 text-lg font-bold text-ink-1 tnum">{month.length.toLocaleString('en-US')}회</p>
						</div>
						<div class="rounded-panel border border-hairline bg-card p-3.5">
							<p class="text-micro font-bold text-ink-3">예약·미확정</p>
							<p class="mt-1 text-lg font-bold text-ink-1 tnum">{formatUsd(held, 4)}</p>
						</div>
						<div class="rounded-panel border border-hairline bg-card p-3.5">
							<p class="text-micro font-bold text-ink-3">활성 월드</p>
							<p class="mt-1 text-lg font-bold text-ink-1 tnum">
								{activePersonas}<span class="text-sm font-medium text-ink-3"> / {data.people.length}</span>
							</p>
						</div>
						<div class="rounded-panel border border-hairline bg-card p-3.5">
							<p class="text-micro font-bold text-ink-3">답장 작업 큐</p>
							<p class="mt-1 text-lg font-bold text-ink-1 tnum">{data.queue.length}건</p>
						</div>
					</section>

					<section class="grid gap-3 rounded-panel border border-hairline bg-card p-4 sm:p-5">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">최근 7일 호출 수</h2>
							<span class="text-micro text-ink-3 tnum">최대 {maxDaily}건</span>
						</div>
						<div class="grid h-36 grid-cols-7 items-end gap-2 pt-2">
							{#each dailyCounts as d (d.day)}
								{@const heightPct = d.count > 0 ? Math.max(10, Math.round((d.count / maxDaily) * 100)) : 4}
								<div class="flex h-full min-w-0 flex-col items-center justify-end gap-1.5">
									<span class="text-micro font-semibold text-ink-3 tnum">{d.count}</span>
									<div class="flex h-20 w-full items-end justify-center">
										<span
											class="h-(--h) w-full max-w-8 rounded-t-sm {d.count > 0 ? 'bg-accent/85' : 'bg-tile'}"
											style="--h: {heightPct}%"
											aria-label="{d.day} {d.count}건"
										></span>
									</div>
									<span class="text-micro font-bold text-ink-2 tnum">{d.day.slice(5)}</span>
								</div>
							{/each}
						</div>
					</section>

					<div class="grid grid-cols-[minmax(0,1fr)] gap-5 md:grid-cols-2">
						<section class="grid min-w-0 gap-2.5 rounded-panel border border-hairline bg-card p-4">
							<h2 class="text-base font-bold text-ink-1">목적 · 사용자별 비용</h2>
							{#each ['reply', 'world_tick'] as purpose (purpose)}
								<div class="grid gap-0.5 rounded-tile bg-tile p-3 text-caption">
									<strong class="text-ink-1">{purpose === 'reply' ? '답장 생성' : '공용 월드 틱'}</strong>
									<span class="text-ink-2 tnum">{summarize(month.filter((c) => c.purpose === purpose))}</span>
								</div>
							{/each}
							{#each data.users as u (u.id)}
								<div class="grid gap-0.5 rounded-tile border border-hairline bg-card p-3 text-caption">
									<p class="font-bold text-ink-1 [overflow-wrap:anywhere]">{u.name || `사용자 #${u.id}`}</p>
									<p class="text-ink-2 tnum">{summarize(month.filter((c) => c.user === u.id))}</p>
								</div>
							{:else}
								<p class="text-caption text-ink-3">등록된 사용자가 없어요.</p>
							{/each}
						</section>

						<section class="grid min-w-0 gap-2.5 rounded-panel border border-hairline bg-card p-4">
							<div class="flex items-center justify-between gap-2">
								<h2 class="text-base font-bold text-ink-1">답장 작업 큐</h2>
								<span class="text-micro font-bold text-ink-3 tnum">{data.queue.length}건</span>
							</div>
							{#each data.queue as job (job.id)}
								<div class="grid gap-1 rounded-tile bg-tile p-3 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-1">
										<strong class="text-ink-1">#{job.id} · {job.persona} · 사용자 #{job.user}</strong>
										<span class="rounded-full bg-card px-2 py-0.5 text-micro font-bold text-ink-2">{job.status}</span>
									</div>
									<p class="text-micro text-ink-2 tnum">
										시도 {job.attempt}회 · {job.error || '오류 없음'} · 배달 {formatDateTime(job.due)}
									</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									대기 중인 답장 작업이 없어요.
								</p>
							{/each}
						</section>
					</div>

					<section class="grid min-w-0 gap-3 rounded-panel border border-hairline bg-card p-4 sm:p-5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">호출 감사 · {filtered.length}건</h2>
							<span class="text-micro text-ink-3">본문·사진·기억 원문 미포함</span>
						</div>

						<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
							<select aria-label="사용자" class={field} bind:value={user}>
								<option value="">사용자 전체</option>
								{#each data.users as u (u.id)}
									<option value={u.id}>{u.name || u.id}</option>
								{/each}
							</select>
							<select aria-label="펜팔" class={field} bind:value={persona}>
								<option value="">펜팔 전체</option>
								{#each data.people as p (p.id)}
									<option value={p.id}>{p.name || p.id}</option>
								{/each}
							</select>
							<select aria-label="사유" class={field} bind:value={reason}>
								<option value="">사유 전체</option>
								{#each [...new Set(calls.map((c) => c.reason))] as v (v)}
									<option value={v}>{v}</option>
								{/each}
							</select>
							<select aria-label="상태" class={field} bind:value={status}>
								<option value="">상태 전체</option>
								{#each [...new Set(calls.map((c) => c.status))] as v (v)}
									<option value={v}>{v}</option>
								{/each}
							</select>
						</div>

						<div class="grid gap-2">
							{#each filtered as c (c.id)}
								<div class="grid gap-1 rounded-tile bg-tile px-3 py-2.5 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-2">
										<div class="flex min-w-0 flex-wrap items-center gap-1.5">
											<strong class="text-ink-1">{c.reason}</strong>
											<span class="rounded-full bg-card px-2 py-0.5 text-micro font-bold text-ink-2">{c.persona}</span>
											<span class="rounded-full bg-card px-2 py-0.5 text-micro font-bold text-ink-2">{c.status}</span>
										</div>
										<span class="font-bold text-ink-1 tnum">{formatUsd(c.cost ?? 0)}</span>
									</div>
									<p class="text-micro text-ink-2 [overflow-wrap:anywhere] tnum">
										{formatDateTime(c.time)} · {c.user ? [c.name, c.handle ? `@${c.handle}` : '', `#${c.user}`].filter(Boolean).join(' ') : '공용 · 유저 무관'}
										· {c.model} · {c.error || '—'} · 작업 {c.ref} · 시도 {c.attempt}
									</p>
									<p class="text-micro text-ink-3 tnum">
										{c.catchup ? '공백 요약 · ' : ''}편지 {c.letters}통 · 사진 {c.photos ?? 0}장
										· 입력 {c.input ?? 0} · 출력 {c.output ?? 0} · 사고 {c.thinking ?? 0} · {c.latency ?? 0}ms
									</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									조건에 맞는 호출 기록이 없어요.
								</p>
							{/each}
						</div>
					</section>
				</div>

				<aside class="grid min-w-0 gap-5 lg:col-span-4">
					{#key data}
						<Controls {data} {reload} onOpenWorld={() => onNavigate('world')} />
					{/key}

					<section class="grid gap-2.5 rounded-panel border border-hairline bg-card p-4">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">월드 상태 요약</h2>
							<button
								type="button"
								class="cursor-pointer text-caption font-bold text-accent hover:underline"
								onclick={() => onNavigate('world')}
							>
								전체 보기
							</button>
						</div>
						<p class="text-caption text-ink-2">
							16인 캐릭터 타임라인·일상 장면·에피소드는 전용 화면에서 확인하고 제어할 수 있어요.
						</p>
						<div class="flex flex-wrap gap-1.5">
							{#each ['정지', '실행 중', '재시도', '오류', '대기', '예정'] as label (label)}
								{@const count = data.people.filter((p) => stageOf(p, now) === label).length}
								{#if count > 0}
									<span class="rounded-full bg-tile px-2.5 py-1 text-micro font-bold text-ink-2 tnum">
										{label} {count}
									</span>
								{/if}
							{/each}
						</div>
					</section>
				</aside>
			</div>
		{:else if !error}
			<p class="py-16 text-center text-caption text-ink-3">운영 현황을 불러오는 중…</p>
		{/if}
	</main>
</div>
