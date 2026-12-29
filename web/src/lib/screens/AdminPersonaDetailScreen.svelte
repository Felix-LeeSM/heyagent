<script lang="ts">
import {
	AlertTriangle,
	ArrowLeft,
	ChevronLeft,
	ChevronRight,
	Globe2,
	Pause,
	Play,
	RotateCcw,
	UserRound,
	Zap
} from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { languageName } from '#lib/domain/mail.ts';
import { personaLabel, stageOf } from '#lib/domain/operator.ts';
import { adminPathFor } from '#lib/domain/routes.ts';
import AdminPersonaSheetTab from '#lib/screens/AdminPersonaSheetTab.svelte';
import AdminPersonaWorldTab from '#lib/screens/AdminPersonaWorldTab.svelte';
import OperatorHeader from '#lib/screens/OperatorHeader.svelte';
import { createPersonaDetailState } from '#lib/state/personaDetail.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	initialPersonaId?: string;
	onLogout: () => void;
}

let { initialPersonaId = '', onLogout }: Props = $props();

const ctrl = createPersonaDetailState({
	notify: (message) => toast.show(message)
});

let activeTab = $state<'world' | 'persona'>('world');

const now = $derived(ctrl.report ? Date.parse(ctrl.report.time) : 0);
const personStage = $derived(ctrl.worldPerson ? stageOf(ctrl.worldPerson, now) : '');
const needsRetry = $derived(personStage === '재시도' || personStage === '오류');
const canRunAi = $derived(
	Boolean(
		ctrl.report &&
			ctrl.callsLoaded &&
			!ctrl.report.paused &&
			ctrl.report.workerEnabled &&
			ctrl.report.limit > 0 &&
			ctrl.gauge.spent + ctrl.gauge.held < ctrl.report.limit
	)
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

$effect(() => {
	if (ctrl.people.length === 0) {
		return;
	}
	const target = initialPersonaId || ctrl.people[0].id;
	if (target && target !== ctrl.selectedId) {
		void ctrl.select(target);
	}
});

onMount(() => {
	void ctrl.loadRoster(initialPersonaId);
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader
		active="persona"
		title={ctrl.detail ? ctrl.detail.profile.name : '펜팔 관리'}
		busy={ctrl.busy}
		onReload={() => void ctrl.loadRoster(ctrl.selectedId || initialPersonaId)}
		{onLogout}
	/>

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if ctrl.error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{ctrl.error}
			</p>
		{/if}

		{#if ctrl.report && !ctrl.callsLoaded}
			<p role="status" class="rounded-panel border border-confirm-ink/25 bg-confirm-bg px-4 py-3 text-caption font-semibold text-confirm-ink">
				예산 사용량을 불러오지 못해 AI 실행 버튼이 잠겨 있어요. 새로고침해 주세요.
			</p>
		{/if}

		{#if ctrl.detail}
			{@const d = ctrl.detail}
			{@const p = d.profile}
			{@const wp = ctrl.worldPerson}
			{@const lang = languageName(p.language) || p.language}

			<section class="grid gap-4 rounded-panel border border-hairline bg-card p-4 sm:p-5">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<Button
						href={adminPathFor('world')}
						variant="ghost"
						size="sm"
						class="min-h-9 cursor-pointer rounded-tile text-ink-2 hover:bg-tile hover:text-ink-1"
					>
						<ArrowLeft size={15} aria-hidden="true" />
						<span>목록으로</span>
					</Button>

					<div class="flex items-center gap-1.5">
						<span class="text-micro text-ink-3 tnum">
							{ctrl.selectedIndex >= 0 ? ctrl.selectedIndex + 1 : 1} / {ctrl.people.length}
						</span>
						<Button
							href={ctrl.prevPerson ? adminPathFor('persona', ctrl.prevPerson.id) : undefined}
							variant="outline"
							size="sm"
							disabled={!ctrl.prevPerson}
							aria-label="이전 펜팔"
							class="min-h-9 rounded-tile px-2.5"
						>
							<ChevronLeft size={15} aria-hidden="true" />
							<span class="hidden sm:inline">이전</span>
						</Button>
						<Button
							href={ctrl.nextPerson ? adminPathFor('persona', ctrl.nextPerson.id) : undefined}
							variant="outline"
							size="sm"
							disabled={!ctrl.nextPerson}
							aria-label="다음 펜팔"
							class="min-h-9 rounded-tile px-2.5"
						>
							<span class="hidden sm:inline">다음</span>
							<ChevronRight size={15} aria-hidden="true" />
						</Button>
					</div>
				</div>

				<div class="flex flex-wrap items-start justify-between gap-4">
					<div class="flex min-w-0 items-center gap-3.5">
						<Photo
							photo={{ src: `/api/avatars/${d.id}` }}
							fallback={p.name}
							alt=""
							class="size-14 shrink-0 rounded-panel border border-hairline"
						/>
						<div class="grid min-w-0 gap-1">
							<div class="flex flex-wrap items-center gap-2">
								<h2 class="text-xl font-bold text-ink-1">{wp ? personaLabel(wp) : p.name}</h2>
								<span class="text-caption text-ink-3">{p.handle}</span>
								{#if personStage}
									<Badge tone={stageTone(personStage)} class="text-micro">{personStage}</Badge>
								{/if}
								<Badge tone="neutral" class="text-micro">{lang}</Badge>
								{#if d.overridden}
									<Badge tone="warn" class="text-micro">YAML 오버라이드됨</Badge>
								{/if}
							</div>
							<p class="text-caption text-ink-2">
								{p.city}, {p.country} · {d.base.educationAndWork} · {p.zone}
							</p>
						</div>
					</div>

					{#if wp}
						<div class="flex flex-wrap items-center gap-2">
							{#if needsRetry}
								<Button
									variant="outline"
									size="sm"
									disabled={ctrl.actionBusy || !canRunAi}
									class="min-h-10 cursor-pointer rounded-tile border-confirm-ink/40 bg-confirm-bg text-confirm-ink"
									onclick={() => void ctrl.triggerTick({ clearBackoff: true })}
								>
									<RotateCcw size={14} aria-hidden="true" />
									<span>백오프 해제·재시도</span>
								</Button>
							{/if}
							<Button
								variant="outline"
								size="sm"
								disabled={ctrl.actionBusy}
								class="min-h-10 cursor-pointer rounded-tile"
								onclick={() => void ctrl.togglePause()}
							>
								{#if wp.status === 'paused'}
									<Play size={14} aria-hidden="true" />
									<span>재개</span>
								{:else}
									<Pause size={14} aria-hidden="true" />
									<span>정지</span>
								{/if}
							</Button>
							<Button
								size="sm"
								disabled={ctrl.actionBusy || !canRunAi || wp.status === 'paused'}
								class="min-h-10 cursor-pointer rounded-tile"
								onclick={() => void ctrl.triggerTick()}
							>
								<Zap size={14} aria-hidden="true" />
								<span>지금 하루 갱신</span>
							</Button>
						</div>
					{/if}
				</div>

				{#if wp && (wp.error || wp.status === 'paused')}
					<div
						class="flex flex-wrap items-center gap-2 rounded-tile border px-3.5 py-2.5 text-caption {personStage === '오류'
							? 'border-error-ink/25 bg-error-bg text-error-ink'
							: personStage === '재시도'
								? 'border-confirm-ink/25 bg-confirm-bg text-confirm-ink'
								: 'border-hairline bg-tile text-ink-2'}"
					>
						<AlertTriangle size={15} class="shrink-0" aria-hidden="true" />
						<span class="font-semibold">
							{wp.status === 'paused'
								? '개별 정지 상태 · 재개하기 전까지 자동/수동 틱에서 제외됩니다.'
								: `최근 실패 코드: ${wp.error}`}
						</span>
					</div>
				{/if}

				<div role="tablist" aria-label="펜팔 상세 보기" class="flex flex-wrap items-center gap-1 border-t border-hairline pt-3">
					<Button
						variant="unstyled"
						size="none"
						role="tab"
						aria-selected={activeTab === 'world'}
						class="inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-tile px-3.5 text-sm font-semibold transition-colors {activeTab === 'world'
							? 'bg-accent-soft text-accent'
							: 'text-ink-2 hover:bg-tile hover:text-ink-1'}"
						onclick={() => {
							activeTab = 'world';
						}}
					>
						<Globe2 size={15} aria-hidden="true" />
						<span>일상 · 기억</span>
					</Button>
					<Button
						variant="unstyled"
						size="none"
						role="tab"
						aria-selected={activeTab === 'persona'}
						class="inline-flex min-h-10 cursor-pointer items-center gap-1.5 rounded-tile px-3.5 text-sm font-semibold transition-colors {activeTab === 'persona'
							? 'bg-accent-soft text-accent'
							: 'text-ink-2 hover:bg-tile hover:text-ink-1'}"
						onclick={() => {
							activeTab = 'persona';
						}}
					>
						<UserRound size={15} aria-hidden="true" />
						<span>페르소나 설정</span>
					</Button>
				</div>
			</section>

			{#if activeTab === 'world'}
				{#if wp}
					<AdminPersonaWorldTab
						person={wp}
						{now}
						actionBusy={ctrl.actionBusy}
						onUpdateScene={(input) => ctrl.updateScene(input)}
						onUpdateSeasons={(digests) => ctrl.updateSeasons(digests)}
						onUpdateEpisode={(seq, input) => ctrl.updateEpisode(seq, input)}
						onDeleteEpisode={(seq) => ctrl.deleteEpisode(seq)}
					/>
				{:else}
					<p class="rounded-panel border border-hairline bg-card px-4 py-10 text-center text-caption text-ink-3">
						이 캐릭터의 공용 일상 상태를 불러오지 못했어요.
					</p>
				{/if}
			{:else}
				<AdminPersonaSheetTab
					detail={d}
					actionBusy={ctrl.actionBusy}
					{canRunAi}
					onSaveOverride={(patch) => ctrl.saveOverride(patch)}
					onResetOverride={() => ctrl.resetOverride()}
					onDryRun={(input) => ctrl.dryRunReply(input)}
				/>
			{/if}
		{:else if !ctrl.error}
			<p class="py-16 text-center text-caption text-ink-3">페르소나 설정을 불러오는 중…</p>
		{/if}
	</main>
</div>
