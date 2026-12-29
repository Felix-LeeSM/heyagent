<script lang="ts">
import {
	BookOpen,
	Camera,
	Check,
	CookingPot,
	History,
	Pencil,
	Plus,
	ShieldCheck,
	Sparkles,
	Trash2,
	X
} from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import {
	cyclePercent,
	dedupeWorldEvents,
	densityMeta,
	filterWorldEvents,
	formatDateTime,
	type SeasonDigest,
	WORK_CATEGORY_OPTIONS,
	type WorldAnchors,
	type WorldEpisode,
	type WorldPerson,
	workCategoryLabel,
	workSourceLabel,
	workStatusOf
} from '#lib/domain/operator.ts';

interface Props {
	person: WorldPerson;
	now: number;
	actionBusy: boolean;
	onUpdateScene: (input: {
		headline: string;
		goal: string | null;
		anchors: WorldAnchors;
	}) => Promise<boolean>;
	onUpdateSeasons: (digests: SeasonDigest[]) => Promise<boolean>;
	onUpdateEpisode: (
		seq: number,
		input: { text: string; milestone: string | null; keywords: string[] }
	) => Promise<boolean>;
	onDeleteEpisode: (seq: number) => Promise<boolean>;
}

let {
	person,
	now,
	actionBusy,
	onUpdateScene,
	onUpdateSeasons,
	onUpdateEpisode,
	onDeleteEpisode
}: Props = $props();

const cyclePct = $derived(cyclePercent(person, now));
const isPhotoGoal = $derived(/렌즈|전시|사진|카메라/.test(person.goal || ''));
const seasonDigests = $derived(person.seasonDigests ?? []);
const dedupedEvents = $derived(dedupeWorldEvents(person.events ?? []));

let workCategoryFilter = $state('all');
let workStatusFilter = $state('all');
const visibleEvents = $derived(
	filterWorldEvents(dedupedEvents, workCategoryFilter, workStatusFilter)
);

let editingScene = $state(false);
let sceneDraft = $state({ headline: '', goal: '', meal: '', commute: '', detail: '' });

let addingSeason = $state(false);
let newSeason = $state({ season: '', summary: '' });
let editingSeasonIdx = $state<number | null>(null);
let seasonDraft = $state({ season: '', summary: '' });

let editingEpisodeSeq = $state<number | null>(null);
let episodeDraft = $state({ text: '', milestone: '', keywords: '' });

$effect(() => {
	// Reset inline edit drafts when navigating to a different persona.
	if (person.id) {
		editingScene = false;
		addingSeason = false;
		editingSeasonIdx = null;
		editingEpisodeSeq = null;
		workCategoryFilter = 'all';
		workStatusFilter = 'all';
	}
});

function parseKeywords(raw: string): string[] {
	return raw
		.split(',')
		.map((s) => s.trim())
		.filter(Boolean);
}

function startSceneEdit(): void {
	sceneDraft = {
		headline: person.headline,
		goal: person.goal ?? '',
		meal: person.anchors?.meal ?? '',
		commute: person.anchors?.commute ?? '',
		detail: person.anchors?.detail ?? ''
	};
	editingScene = true;
}

async function saveScene(): Promise<void> {
	const ok = await onUpdateScene({
		headline: sceneDraft.headline.trim(),
		goal: sceneDraft.goal.trim() || null,
		anchors: {
			meal: sceneDraft.meal.trim(),
			commute: sceneDraft.commute.trim(),
			detail: sceneDraft.detail.trim()
		}
	});
	if (ok) {
		editingScene = false;
	}
}

async function addSeason(): Promise<void> {
	const next = [
		{ season: newSeason.season.trim(), summary: newSeason.summary.trim() },
		...seasonDigests
	];
	const ok = await onUpdateSeasons(next);
	if (ok) {
		newSeason = { season: '', summary: '' };
		addingSeason = false;
	}
}

function startSeasonEdit(idx: number, item: SeasonDigest): void {
	editingSeasonIdx = idx;
	seasonDraft = { season: item.season, summary: item.summary };
}

async function saveSeason(idx: number): Promise<void> {
	const next = seasonDigests.map((item, i) =>
		i === idx ? { season: seasonDraft.season.trim(), summary: seasonDraft.summary.trim() } : item
	);
	const ok = await onUpdateSeasons(next);
	if (ok) {
		editingSeasonIdx = null;
	}
}

async function deleteSeason(idx: number): Promise<void> {
	const next = seasonDigests.filter((_, i) => i !== idx);
	await onUpdateSeasons(next);
}

function startEpisodeEdit(ep: WorldEpisode): void {
	if (!ep.seq) {
		return;
	}
	editingEpisodeSeq = ep.seq;
	episodeDraft = {
		text: ep.text,
		milestone: ep.milestone ?? '',
		keywords: (ep.keywords ?? []).join(', ')
	};
}

async function saveEpisode(seq: number): Promise<void> {
	const ok = await onUpdateEpisode(seq, {
		text: episodeDraft.text.trim(),
		milestone: episodeDraft.milestone.trim() || null,
		keywords: parseKeywords(episodeDraft.keywords)
	});
	if (ok) {
		editingEpisodeSeq = null;
	}
}
</script>

<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)]">
	<section class="grid min-w-0 gap-5">
		<article class="grid min-w-0 grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel border border-hairline bg-card text-card-foreground">
			<div class="relative isolate overflow-hidden bg-accent px-5 py-6 text-on-accent sm:px-7">
				<svg aria-hidden="true" viewBox="0 0 240 120" class="absolute right-0 bottom-0 -z-10 h-32 opacity-40 max-sm:opacity-20">
					<circle cx="167" cy="41" r="24" fill="var(--confirm-bg)"></circle>
					<path d="M0 120L88 43l20 -1 44 36 56 -13 32 10v45" fill="var(--hairline)"></path>
					<path d="M0 88Q50 60 130 86T240 82V120H0" fill="var(--accent-hover)"></path>
					<path d="M0 117Q54 87 126 96T240 76V120H0" fill="var(--ink-1)"></path>
				</svg>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<p class="text-caption font-semibold opacity-90">진행 중인 목표</p>
					<Badge tone="outline" class="border-transparent bg-card/20 text-micro text-on-accent">단기 기억</Badge>
				</div>
				<h3 class="mt-2 flex items-start gap-2 text-xl font-bold [overflow-wrap:anywhere]">
					{#if isPhotoGoal}
						<Camera size={21} class="mt-0.5 shrink-0" aria-hidden="true" />
					{:else}
						<CookingPot size={21} class="mt-0.5 shrink-0" aria-hidden="true" />
					{/if}
					<span>{person.goal || '아직 설정된 장기 목표가 없어요'}</span>
				</h3>
				<div class="mt-4 flex flex-wrap items-center gap-3 text-xs font-bold">
					<div class="h-1.5 w-44 max-w-2/3 overflow-hidden rounded-full bg-card/25">
						<div class="h-full w-(--w) rounded-full bg-card" style="--w: {cyclePct}%"></div>
					</div>
					<span class="tnum">84시간 주기 {cyclePct}%</span>
				</div>
			</div>

			<div class="grid gap-3 p-5 text-body leading-relaxed sm:px-7">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h3 class="text-base font-bold text-ink-1">오늘의 장면</h3>
					{#if !editingScene}
						<Button
							variant="outline"
							size="sm"
							disabled={actionBusy}
							class="min-h-8 cursor-pointer rounded-tile px-2.5 text-micro"
							onclick={startSceneEdit}
						>
							<Pencil size={12} aria-hidden="true" />
							<span>편집</span>
						</Button>
					{/if}
				</div>

				{#if editingScene}
					<div class="grid gap-2.5 rounded-tile bg-tile p-3.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">현재 근황 (25자 이내)</span>
							<Input aria-label="현재 근황" maxlength={25} class="min-h-10 bg-card text-caption" bind:value={sceneDraft.headline} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">진행 중인 목표</span>
							<Input aria-label="진행 중인 목표" maxlength={80} class="min-h-10 bg-card text-caption" bind:value={sceneDraft.goal} />
						</label>
						<div class="grid gap-2 sm:grid-cols-3">
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">식사</span>
								<Input aria-label="식사" maxlength={40} class="min-h-10 bg-card text-caption" bind:value={sceneDraft.meal} />
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">출근길</span>
								<Input aria-label="출근길" maxlength={40} class="min-h-10 bg-card text-caption" bind:value={sceneDraft.commute} />
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">일상 단서</span>
								<Input aria-label="일상 단서" maxlength={40} class="min-h-10 bg-card text-caption" bind:value={sceneDraft.detail} />
							</label>
						</div>
						<div class="flex flex-wrap justify-end gap-1.5 pt-1">
							<Button variant="outline" size="sm" class="min-h-9 rounded-tile bg-card" onclick={() => { editingScene = false; }}>
								<X size={13} aria-hidden="true" />
								<span>취소</span>
							</Button>
							<Button size="sm" disabled={actionBusy} class="min-h-9 rounded-tile" onclick={() => void saveScene()}>
								<Check size={13} aria-hidden="true" />
								<span>저장</span>
							</Button>
						</div>
					</div>
				{:else}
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
				{/if}

				<div class="mt-1 flex flex-wrap items-center gap-2 border-t border-hairline pt-3 text-micro text-ink-3 tnum">
					<Badge tone="neutral" class="px-2.5 py-1 text-micro font-semibold">관람 예정 {person.pending}건</Badge>
					<Badge tone="neutral" class="px-2.5 py-1 text-micro font-semibold">완료 {person.completed}건</Badge>
					<span>다음 갱신: {person.catchup && !person.retry ? '휴면 복귀 요약 대기' : formatDateTime(person.retry || person.next)}</span>
				</div>
			</div>
		</article>

		<Card variant="bordered" class="gap-3 rounded-panel p-5 sm:px-7">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<History size={18} class="text-accent" aria-hidden="true" />
					<h3 class="text-base font-bold text-ink-1">계절별 연대기</h3>
					<Badge tone="info" class="text-micro">장기 기억 · {seasonDigests.length}/4</Badge>
				</div>
				{#if !addingSeason && seasonDigests.length < 4}
					<Button
						variant="outline"
						size="sm"
						disabled={actionBusy}
						class="min-h-8 cursor-pointer rounded-tile px-2.5 text-micro"
						onclick={() => {
							newSeason = { season: '', summary: '' };
							addingSeason = true;
						}}
					>
						<Plus size={12} aria-hidden="true" />
						<span>계절 요약 추가</span>
					</Button>
				{/if}
			</div>
			<p class="text-micro text-ink-3">
				다음 월드 틱과 답장 프롬프트에 장기 맥락으로 주입되는 공용 계절 요약입니다.
			</p>

			{#if addingSeason}
				<div class="grid gap-2 rounded-tile border border-accent/40 bg-accent-soft/40 p-3 text-caption">
					<Input aria-label="새 계절 이름" placeholder="예: 2026년 겨울" maxlength={40} class="min-h-9 bg-card text-caption" bind:value={newSeason.season} />
					<Textarea aria-label="새 계절 요약" rows={2} maxlength={240} placeholder="이 계절에 있었던 핵심 변화를 1~2문장으로 적어 주세요" class="bg-card text-caption" bind:value={newSeason.summary} />
					<div class="flex flex-wrap justify-end gap-1.5">
						<Button variant="outline" size="sm" class="min-h-8 rounded-tile bg-card text-micro" onclick={() => { addingSeason = false; }}>취소</Button>
						<Button size="sm" disabled={actionBusy} class="min-h-8 rounded-tile text-micro" onclick={() => void addSeason()}>추가</Button>
					</div>
				</div>
			{/if}

			<div class="grid gap-2.5">
				{#each seasonDigests as digest, idx (`${person.id}-season-${idx}`)}
					{#if editingSeasonIdx === idx}
						<div class="grid gap-2 rounded-tile border border-accent/40 bg-tile p-3 text-caption">
							<Input aria-label="계절 이름 수정" maxlength={40} class="min-h-9 bg-card text-caption" bind:value={seasonDraft.season} />
							<Textarea aria-label="계절 요약 수정" rows={2} maxlength={240} class="bg-card text-caption" bind:value={seasonDraft.summary} />
							<div class="flex flex-wrap justify-end gap-1.5">
								<Button variant="outline" size="sm" class="min-h-8 rounded-tile bg-card text-micro" onclick={() => { editingSeasonIdx = null; }}>취소</Button>
								<Button size="sm" disabled={actionBusy} class="min-h-8 rounded-tile text-micro" onclick={() => void saveSeason(idx)}>저장</Button>
							</div>
						</div>
					{:else}
						<div class="grid gap-1.5 rounded-tile bg-tile px-3.5 py-3 text-caption">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<strong class="text-accent [overflow-wrap:anywhere]">{digest.season}</strong>
								<div class="flex items-center gap-1">
									<Button
										variant="ghost"
										size="sm"
										disabled={actionBusy}
										aria-label="{digest.season} 수정"
										class="min-h-7 rounded-tile px-2 text-micro text-ink-2 hover:bg-card"
										onclick={() => startSeasonEdit(idx, digest)}
									>
										<Pencil size={12} aria-hidden="true" />
										<span>수정</span>
									</Button>
									<Button
										variant="ghost"
										size="sm"
										disabled={actionBusy}
										aria-label="{digest.season} 삭제"
										class="min-h-7 rounded-tile px-2 text-micro text-error-ink hover:bg-error-bg"
										onclick={() => void deleteSeason(idx)}
									>
										<Trash2 size={12} aria-hidden="true" />
										<span>삭제</span>
									</Button>
								</div>
							</div>
							<p class="leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{digest.summary}</p>
						</div>
					{/if}
				{:else}
					<p class="rounded-tile bg-tile px-3 py-5 text-center text-caption text-ink-3">
						아직 축적된 계절 요약이 없어요.
					</p>
				{/each}
			</div>
		</Card>
	</section>

	<section class="grid min-w-0 gap-5">
		<Card variant="bordered" class="rounded-panel p-5 sm:px-7">
			<div class="mb-4 flex flex-wrap items-center justify-between gap-2">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<BookOpen size={18} class="text-accent" aria-hidden="true" />
					<span>지나온 시간 (최근 에피소드)</span>
				</h3>
				<Badge tone="neutral" class="text-micro">단기·중기 회상</Badge>
			</div>
			<ol class="ml-1 max-h-[30rem] overflow-y-auto pr-1">
				{#each person.episodes ?? [] as ep, idx (`${person.id}-${ep.seq ?? ep.date}-${idx}`)}
					{@const meta = densityMeta(ep.kind)}
					<li class="relative ml-1 border-l border-hairline pl-5 pb-4 last:pb-0">
						<span class="absolute top-1.5 -left-1 size-2 rounded-full {idx === 0 ? 'bg-accent' : 'bg-hairline'}" aria-hidden="true"></span>
						{#if ep.seq && editingEpisodeSeq === ep.seq}
							<div class="grid gap-2 rounded-tile border border-accent/40 bg-tile p-3 text-caption">
								<Textarea aria-label="에피소드 내용" rows={2} maxlength={300} class="bg-card text-caption" bind:value={episodeDraft.text} />
								<Input aria-label="중요 사건 메모" maxlength={100} placeholder="중요 사건 (선택)" class="min-h-9 bg-card text-caption" bind:value={episodeDraft.milestone} />
								<Input aria-label="회상 키워드" placeholder="키워드 (쉼표 구분)" class="min-h-9 bg-card text-caption" bind:value={episodeDraft.keywords} />
								<div class="flex flex-wrap justify-end gap-1.5">
									<Button variant="outline" size="sm" class="min-h-8 rounded-tile bg-card text-micro" onclick={() => { editingEpisodeSeq = null; }}>취소</Button>
									<Button size="sm" disabled={actionBusy} class="min-h-8 rounded-tile text-micro" onclick={() => void saveEpisode(ep.seq!)}>저장</Button>
								</div>
							</div>
						{:else}
							<div class="flex flex-wrap items-center justify-between gap-2">
								<div class="flex flex-wrap items-center gap-1.5">
									<span class="text-xs font-semibold text-accent tnum">{ep.date}</span>
									<Badge tone={meta.tone} class="px-1.5 text-micro">{meta.label}</Badge>
								</div>
								{#if ep.seq}
									<div class="flex items-center gap-0.5">
										<Button
											variant="ghost"
											size="sm"
											disabled={actionBusy}
											aria-label="{ep.date} 에피소드 수정"
											class="min-h-7 rounded-tile px-1.5 text-micro text-ink-3 hover:bg-tile hover:text-ink-1"
											onclick={() => startEpisodeEdit(ep)}
										>
											<Pencil size={12} aria-hidden="true" />
										</Button>
										<Button
											variant="ghost"
											size="sm"
											disabled={actionBusy}
											aria-label="{ep.date} 에피소드 삭제"
											class="min-h-7 rounded-tile px-1.5 text-micro text-error-ink hover:bg-error-bg"
											onclick={() => void onDeleteEpisode(ep.seq!)}
										>
											<Trash2 size={12} aria-hidden="true" />
										</Button>
									</div>
								{/if}
							</div>
							<p class="mt-1 text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{ep.text}</p>
							{#if ep.milestone}
								<p class="mt-1.5 rounded-tile border border-accent/25 bg-accent-soft px-2.5 py-1.5 text-micro font-semibold text-accent [overflow-wrap:anywhere]">
									중요 사건 · {ep.milestone}
								</p>
							{/if}
							{#if (ep.keywords ?? []).length > 0}
								<div class="mt-1.5 flex flex-wrap gap-1">
									{#each ep.keywords ?? [] as kw (`${ep.seq ?? idx}-${kw}`)}
										<span class="rounded-full bg-tile px-2 py-0.5 text-micro text-ink-3">#{kw}</span>
									{/each}
								</div>
							{/if}
						{/if}
					</li>
				{:else}
					<li class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
						아직 생성된 공용 에피소드가 없어요.
					</li>
				{/each}
			</ol>
		</Card>

		<Card variant="bordered" class="gap-3 rounded-panel p-5 sm:px-7">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<Sparkles size={18} class="text-accent" aria-hidden="true" />
					<span>추천받은 작품·행사</span>
					<Badge tone="neutral" class="text-micro tnum">{dedupedEvents.length}건</Badge>
				</h3>
				<div class="flex flex-wrap items-center gap-2">
					<div class="flex flex-wrap gap-1" role="group" aria-label="매체 분류 필터">
						{#each [{ id: 'all', label: '전체' }, ...WORK_CATEGORY_OPTIONS] as chip (chip.id)}
							<Button
								variant="outline"
								size="sm"
								aria-pressed={workCategoryFilter === chip.id}
								class="min-h-9 cursor-pointer rounded-full px-2.5 text-micro {workCategoryFilter === chip.id
									? 'border-accent bg-accent-soft text-accent hover:bg-accent-soft'
									: 'bg-card text-ink-2 hover:bg-tile'}"
								onclick={() => {
									workCategoryFilter = chip.id;
								}}
							>
								{chip.label}
							</Button>
						{/each}
					</div>
					<div class="w-28">
						<NativeSelect
							aria-label="감상 상태 필터"
							class="min-h-9 bg-tile text-micro font-semibold"
							bind:value={workStatusFilter}
						>
							<option value="all">상태 전체</option>
							<option value="scheduled">감상 예정</option>
							<option value="watched">감상 완료</option>
						</NativeSelect>
					</div>
				</div>
			</div>

			<div class="overflow-x-auto">
				<table class="w-full min-w-[34rem] border-collapse text-left text-caption">
					<thead>
						<tr class="border-b border-hairline text-micro font-bold text-ink-3">
							<th class="py-2 pr-3 whitespace-nowrap">분류</th>
							<th class="px-2 py-2">작품</th>
							<th class="px-2 py-2 whitespace-nowrap">상태</th>
							<th class="px-2 py-2 whitespace-nowrap">출처</th>
							<th class="py-2 pl-3 text-right whitespace-nowrap">날짜</th>
						</tr>
					</thead>
					<tbody>
						{#each visibleEvents as ev (ev.workId)}
							{@const done = workStatusOf(ev.kind) === 'watched'}
							<tr class="border-b border-hairline last:border-b-0 hover:bg-tile/50">
								<td class="py-2.5 pr-3 text-micro font-semibold text-accent whitespace-nowrap">
									{workCategoryLabel(ev.category)}
								</td>
								<td class="px-2 py-2.5 [overflow-wrap:anywhere]">
									<div class="font-bold text-ink-1">{ev.title || ev.workId}</div>
									{#if ev.review}
										<p class="mt-1 text-caption leading-relaxed text-ink-2">감상평 · {ev.review}</p>
									{/if}
									{#if ev.eventPeriod || ev.summary}
										<p class="mt-0.5 text-micro leading-snug text-ink-3">
											{#if ev.eventPeriod}{ev.eventPeriod}{ev.summary ? ' · ' : ''}{/if}{ev.summary ?? ''}
										</p>
									{/if}
								</td>
								<td class="px-2 py-2.5 whitespace-nowrap">
									<Badge tone={done ? 'ok' : 'info'} class="px-1.5 text-micro">
										{done ? '감상 완료' : '감상 예정'}
									</Badge>
								</td>
								<td class="px-2 py-2.5 text-micro text-ink-3 whitespace-nowrap">
									{workSourceLabel(ev.source)}
								</td>
								<td class="py-2.5 pl-3 text-right text-micro text-ink-3 whitespace-nowrap tnum">
									{ev.date}
								</td>
							</tr>
						{:else}
							<tr>
								<td colspan={5} class="py-6 text-center text-caption text-ink-3">
									{dedupedEvents.length === 0
										? '아직 기록된 작품·행사가 없어요.'
										: '조건에 맞는 추천 작품이 없어요.'}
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
				이 화면은 모든 사용자에게 공통으로 적용되는 캐릭터의 <strong>공용 기억</strong>(오늘의 장면, 에피소드, 계절별 연대기, 추천받은 작품·행사)만 표시·편집합니다.
				사용자 1:1 개인 기억, 편지 본문, 표현 노트, 사용자 첨부 사진은 제외됩니다.
			</span>
		</p>
	</section>
</div>
