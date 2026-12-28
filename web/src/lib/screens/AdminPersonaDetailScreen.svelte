<script lang="ts">
import { BookOpen, Camera, Lock, MessageSquareText, ShieldCheck, UserRound } from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { langAttr, languageName } from '#lib/domain/mail.ts';
import {
	personaGenderLabel,
	personaLabel,
	photoCadenceLabel,
	replyTempoLabel,
	scheduleProfileLabel
} from '#lib/domain/operator.ts';
import { adminPathFor } from '#lib/domain/routes.ts';
import OperatorHeader from '#lib/screens/OperatorHeader.svelte';
import { createPersonaDetailState } from '#lib/state/personaDetail.svelte.ts';

interface Props {
	initialPersonaId?: string;
	onLogout: () => void;
}

let { initialPersonaId = '', onLogout }: Props = $props();

const ctrl = createPersonaDetailState();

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
		title="페르소나 설정"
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

		{#if ctrl.people.length > 0}
			<section aria-label="펜팔 선택" class="flex flex-wrap gap-1.5 rounded-panel border border-hairline bg-card p-3">
				{#each ctrl.people as person (person.id)}
					{@const active = ctrl.selectedId === person.id}
					<Button
						href={adminPathFor('persona', person.id)}
						variant={active ? 'default' : 'outline'}
						size="sm"
						aria-current={active ? 'page' : undefined}
						class="min-h-9 rounded-full px-3 text-caption"
					>
						<span>{personaLabel(person)}</span>
					</Button>
				{/each}
			</section>
		{/if}

		{#if ctrl.detail}
			{@const d = ctrl.detail}
			{@const p = d.profile}
			{@const lang = languageName(p.language) || p.language}
			{@const nativeLang = langAttr(p.language)}
			{@const aboutNativeLines = p.aboutNative
				? p.aboutNative
						.split(/\n+/)
						.map((line) => line.trim())
						.filter(Boolean)
				: []}
			{@const aboutLines = p.about
				? p.about
						.split(/\n+/)
						.map((line) => line.trim())
						.filter(Boolean)
				: []}

			<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
				<div class="grid min-w-0 gap-5 lg:col-span-7">
					<Card variant="bordered" class="gap-4 rounded-panel p-5">
						<div class="flex min-w-0 flex-wrap items-center gap-4">
							<Photo
								photo={{ src: `/api/avatars/${d.id}` }}
								fallback={p.name}
								alt=""
								class="size-20 shrink-0 rounded-panel border border-hairline"
							/>
							<div class="grid min-w-0 flex-1 gap-1">
								<div class="flex flex-wrap items-baseline gap-2">
									<h2 class="text-xl font-bold text-ink-1">{p.name}</h2>
									<span class="text-caption text-ink-3">{p.handle}</span>
									<Badge tone="neutral" class="text-micro">{d.id}</Badge>
								</div>
								<p class="text-caption text-ink-2">
									{p.age}세 · {personaGenderLabel(p.gender)} · {p.city}, {p.country} · {lang}
								</p>
								<p class="text-micro text-ink-3 tnum">
									고향 {p.hometown} · 생년월일 {p.birthDate} · 시차 기준 {p.zone} · 거리 {p.distanceKm.toLocaleString('en-US')}km · 버전 v{d.version} ({d.asOf})
								</p>
							</div>
						</div>

						{#if p.quote}
							<blockquote
								lang={nativeLang}
								class="pp-letter-font m-0 rounded-tile border-l-2 border-accent bg-accent-soft px-3.5 py-2.5 text-sm leading-relaxed text-ink-1"
							>
								“{p.quote}”
							</blockquote>
						{/if}

						<div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
							<div class="rounded-tile bg-tile p-3">
								<p class="text-micro font-bold text-ink-3">답장 간격</p>
								<p class="mt-0.5 text-caption font-semibold text-ink-1">{p.paceLabel || replyTempoLabel(p.replyTempo)}</p>
							</div>
							<div class="rounded-tile bg-tile p-3">
								<p class="text-micro font-bold text-ink-3">생활 유형</p>
								<p class="mt-0.5 text-caption font-semibold text-ink-1">{scheduleProfileLabel(p.scheduleProfile)}</p>
							</div>
							<div class="rounded-tile bg-tile p-3">
								<p class="text-micro font-bold text-ink-3">사진 빈도</p>
								<p class="mt-0.5 text-caption font-semibold text-ink-1">{photoCadenceLabel(p.photoCadence)}</p>
							</div>
						</div>

						{#if p.traits.length > 0}
							<div class="grid gap-1.5">
								<p class="text-micro font-bold text-ink-3">내부 성향 메모 (사용자 화면 비노출)</p>
								<div class="flex flex-wrap gap-1.5">
									{#each p.traits as trait, idx (`${trait}-${idx}`)}
										<Badge tone="neutral" class="text-micro">{trait}</Badge>
									{/each}
								</div>
							</div>
						{/if}

						<div class="grid gap-3 border-t border-hairline pt-4 sm:grid-cols-2">
							<div class="grid gap-1.5">
								<p class="text-micro font-bold text-ink-3">관심사</p>
								<div class="flex flex-wrap gap-1.5">
									{#each p.interests as item, idx (`${item}-${idx}`)}
										<Badge tone="ok" class="text-micro">{item}</Badge>
									{/each}
								</div>
							</div>
							<div class="grid gap-1.5">
								<p class="text-micro font-bold text-ink-3">비관심사</p>
								<div class="flex flex-wrap gap-1.5">
									{#each p.dislikes as item, idx (`${item}-${idx}`)}
										<Badge tone="outline" class="text-micro">{item}</Badge>
									{/each}
								</div>
							</div>
						</div>
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<UserRound size={17} class="text-accent" aria-hidden="true" />
							<span>자기소개 · 동네 이야기</span>
						</h3>
						{#if aboutNativeLines.length > 0}
							<div class="grid gap-2">
								<p class="text-micro font-bold text-ink-3">원어 자기소개</p>
								{#each aboutNativeLines as line, idx (idx)}
									<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1">{line}</p>
								{/each}
							</div>
						{/if}
						{#if aboutLines.length > 0}
							<div class="grid gap-2 rounded-tile bg-tile p-3.5">
								<p class="text-micro font-bold text-ink-3">한국어 자기소개</p>
								{#each aboutLines as line, idx (idx)}
									<p class="text-sm leading-relaxed text-ink-2">{line}</p>
								{/each}
							</div>
						{/if}
						<div class="grid gap-1.5 border-t border-hairline pt-3">
							<p class="text-micro font-bold text-ink-3">동네 이야기</p>
							{#if p.hometownNoteNative}
								<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1">{p.hometownNoteNative}</p>
							{/if}
							<p class="text-caption leading-relaxed text-ink-2">{p.hometownNote}</p>
						</div>
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<BookOpen size={17} class="text-accent" aria-hidden="true" />
							<span>배경과 일상</span>
						</h3>
						<dl class="grid gap-3 text-sm">
							<div class="grid gap-0.5">
								<dt class="text-micro font-bold text-ink-3">성장 · 습관</dt>
								<dd class="text-ink-1">{d.base.upbringingAndHabit}</dd>
							</div>
							<div class="grid gap-0.5">
								<dt class="text-micro font-bold text-ink-3">일 · 학업</dt>
								<dd class="text-ink-1">{d.base.educationAndWork}</dd>
							</div>
							<div class="grid gap-0.5">
								<dt class="text-micro font-bold text-ink-3">평일 · 주말 일과</dt>
								<dd class="text-ink-1">{d.base.weekdayAndWeekendRoutine}</dd>
							</div>
							<div class="grid gap-0.5">
								<dt class="text-micro font-bold text-ink-3">소비 습관의 모순</dt>
								<dd class="text-ink-1">{d.base.moneyContradiction.usual} / 예외: {d.base.moneyContradiction.exception}</dd>
							</div>
							<div class="grid gap-0.5">
								<dt class="text-micro font-bold text-ink-3">초기 일상 설정</dt>
								<dd class="text-ink-2">
									근황: {d.initialWorldState.currentStatus} · 목표: {d.initialWorldState.activeGoalNote}
									<br />식사: {d.initialWorldState.anchors.meal} · 이동: {d.initialWorldState.anchors.commute} · 소소한 단서: {d.initialWorldState.anchors.detail}
								</dd>
							</div>
						</dl>

						<div class="grid gap-2 border-t border-hairline pt-3">
							<p class="text-micro font-bold text-ink-3">주변 인물 ({d.base.people.length}명)</p>
							{#each d.base.people as person (person.id)}
								<div class="rounded-tile bg-tile px-3 py-2 text-caption">
									<strong class="text-ink-1">{person.relationship}</strong>
									<p class="mt-0.5 text-ink-2">{person.history}</p>
								</div>
							{/each}
						</div>
					</Card>
				</div>

				<div class="grid min-w-0 gap-5 lg:col-span-5">
					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<MessageSquareText size={17} class="text-accent" aria-hidden="true" />
							<span>말투와 경계선</span>
						</h3>
						<dl class="grid gap-2.5 text-caption">
							<div>
								<dt class="text-micro font-bold text-ink-3">말투 · 친밀도 변화</dt>
								<dd class="mt-0.5 text-ink-1">{d.base.voice.register}</dd>
							</div>
							<div>
								<dt class="text-micro font-bold text-ink-3">문장 길이 · 리듬</dt>
								<dd class="mt-0.5 text-ink-1">{d.base.voice.lengthRhythm}</dd>
							</div>
							<div>
								<dt class="text-micro font-bold text-ink-3">유머 · 이모지 기준</dt>
								<dd class="mt-0.5 text-ink-1">{d.base.voice.humorEmoji}</dd>
							</div>
							<div>
								<dt class="text-micro font-bold text-ink-3">피하는 표현</dt>
								<dd class="mt-1 flex flex-wrap gap-1.5">
									{#each d.base.voice.avoids as avoid, idx (`${avoid}-${idx}`)}
										<Badge tone="outline" class="text-micro">{avoid}</Badge>
									{/each}
								</dd>
							</div>
							<div>
								<dt class="text-micro font-bold text-ink-3">사생활 경계선</dt>
								<dd class="mt-1 grid gap-1.5">
									{#each d.boundaries as boundary, idx (`${boundary}-${idx}`)}
										<p class="rounded-tile bg-tile px-3 py-2 text-ink-2">{boundary}</p>
									{/each}
								</dd>
							</div>
						</dl>
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<Lock size={17} class="text-accent" aria-hidden="true" />
							<span>친밀도별 공개 속내</span>
						</h3>
						<div class="grid gap-2">
							{#each d.trusted as fact (fact.key)}
								<div class="grid gap-1 rounded-tile border border-hairline bg-tile px-3 py-2.5 text-caption">
									<div class="flex flex-wrap items-center gap-1.5">
										<Badge tone="info" class="text-micro">{fact.minToneStage}단계에서 공개</Badge>
										<span class="text-micro text-ink-3">{fact.key}</span>
									</div>
									<p class="text-ink-1">{fact.detail}</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-4 text-center text-caption text-ink-3">
									등록된 속내 설정이 없어요.
								</p>
							{/each}
						</div>
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="text-base font-bold text-ink-1">대표 예시 편지 3통</h3>
						<div class="grid gap-2.5">
							{#each [
								{ label: '평소 일상', text: d.base.voice.sampleLetters.ordinaryDay },
								{ label: '오랜 공백 뒤', text: d.base.voice.sampleLetters.afterLongSilence },
								{ label: '의견 차이 · 경계', text: d.base.voice.sampleLetters.disagreementOrBoundary }
							] as sample (sample.label)}
								<div class="grid gap-1 rounded-tile bg-tile p-3">
									<p class="text-micro font-bold text-ink-3">{sample.label}</p>
									<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1">{sample.text}</p>
								</div>
							{/each}
						</div>
					</Card>

					<Card variant="bordered" class="gap-3 rounded-panel p-5">
						<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
							<Camera size={17} class="text-accent" aria-hidden="true" />
							<span>일상 사진 목록</span>
						</h3>
						<p class="text-micro text-ink-3">아바타 기준: {p.visualBrief}</p>
						<div class="grid gap-2">
							{#each d.photoCatalog as photo (photo.id)}
								<div class="grid gap-1 rounded-tile bg-tile px-3 py-2.5 text-caption">
									<div class="flex flex-wrap items-center gap-1.5">
										<strong class="text-ink-1">{photo.id}</strong>
										{#each photo.tags as tag, idx (`${tag}-${idx}`)}
											<Badge tone="neutral" class="text-micro">{tag}</Badge>
										{/each}
									</div>
									<p class="text-ink-2">{photo.caption}</p>
								</div>
							{/each}
						</div>
					</Card>

					<p class="flex items-start gap-2 rounded-panel border border-hairline bg-tile p-4 text-caption leading-relaxed text-ink-2">
						<ShieldCheck size={16} class="mt-0.5 shrink-0 text-accent" aria-hidden="true" />
						<span>
							이 화면은 정적 페르소나 설정 시트만 표시해요. 실제 사용자 편지 본문, 표현 노트, 관계 기억, 사용자 첨부 사진은 표시하지 않아요.
						</span>
					</p>
				</div>
			</div>
		{:else if !ctrl.error}
			<p class="py-16 text-center text-caption text-ink-3">페르소나 설정을 불러오는 중…</p>
		{/if}
	</main>
</div>
