<script lang="ts">
import { Check, ChevronLeft, Mail, MapPin, Star } from '@lucide/svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import {
	avatarPhoto,
	formatLocalTime,
	formatPaceText,
	formatPartnerLocation,
	formatTimeDiffFromSeoul,
	langAttr,
	languageName,
	type Penpal,
	splitParagraphs
} from '#lib/domain/mail.ts';

interface Props {
	person: Penpal;
	clockIso: string;
	myInterests?: string[];
	saving?: boolean;
	onBack: () => void;
	onOpenThread: (person: Penpal) => void;
	onToggleFavourite: (person: Penpal) => void;
}

let {
	person,
	clockIso,
	myInterests = [],
	saving = false,
	onBack,
	onOpenThread,
	onToggleFavourite
}: Props = $props();

const languageLabel = $derived(languageName(person.language) || '영어');
const nativeLang = $derived(langAttr(person.language));
const localTime = $derived(formatLocalTime(person.zone, clockIso));
const timeDiff = $derived(formatTimeDiffFromSeoul(person.zone, clockIso));
const sharedSet = $derived(
	new Set(myInterests.map((item) => item.trim().toLowerCase()).filter(Boolean))
);
const locationLine = $derived(formatPartnerLocation(person));
const aboutNativeParagraphs = $derived(splitParagraphs(person.aboutNative));
const aboutKoParagraphs = $derived(splitParagraphs(person.about));
const hasBilingualAbout = $derived(
	aboutNativeParagraphs.length > 0 && aboutKoParagraphs.length > 0
);
const paceSentence = $derived(formatPaceText(person.pace));
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
	<ActionBar class="min-h-13 justify-start gap-1.5 bg-card px-2 py-1.5 lg:px-6">
		<Button variant="ghost" size="icon" aria-label="이전 화면으로" onclick={onBack}>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</Button>
		<h1 class="min-w-0 flex-1 truncate text-body font-bold text-ink-1" title={`${person.name} 프로필`}>
			{person.name} 프로필
		</h1>
	</ActionBar>

	<!-- CSS Grid는 overflow-hidden 직계 카드를 min-height:0으로 압축하므로 flex-col + shrink-0을 유지한다 -->
	<div data-profile-scroll class="flex min-h-0 flex-1 flex-col gap-0 overflow-y-auto pb-5 lg:pb-8">
		<section class="shrink-0 border-b border-hairline bg-accent-soft px-4 pt-5 pb-5 lg:px-6 lg:py-7">
			<div class="mx-auto grid w-full max-w-4xl gap-3">
				<div class="flex min-w-0 items-center gap-3.5">
					<Photo
						photo={avatarPhoto(person.id, '88px')}
						fallback={person.name}
						alt=""
						class="size-22 shrink-0 rounded-panel border border-hairline"
					/>
					<div class="grid min-w-0 flex-1 gap-1">
						<span class="truncate text-lg font-bold text-ink-1" title={person.name}>{person.name}</span>
						{#if person.handle}
							{@const handleText = person.handle.startsWith('@') ? person.handle : `@${person.handle}`}
							<span class="truncate text-caption text-ink-3" title={handleText}>{handleText}</span>
						{/if}
						{#if locationLine}
							<p class="text-caption text-ink-2 [overflow-wrap:anywhere]">{locationLine}</p>
						{/if}
						<p class="text-micro font-semibold text-accent tnum">
							{languageLabel}{localTime ? ` · 지금 ${localTime}` : ''}
						</p>
					</div>
				</div>

				{#if person.quote}
					<blockquote
						lang={nativeLang}
						class="pp-letter-font m-0 border-l-2 border-accent pl-3 text-caption leading-relaxed text-ink-1 [overflow-wrap:anywhere]"
					>
						“{person.quote}”
					</blockquote>
				{/if}
			</div>
		</section>

		<div class="mx-auto grid w-full max-w-4xl shrink-0 gap-3 px-3 pt-3 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)] lg:items-start lg:gap-4 lg:px-6 lg:pt-5">
			{#if hasBilingualAbout}
				<Card variant="bordered" class="shrink-0 gap-3 rounded-panel p-4">
					<h2 class="text-xs font-bold tracking-wide text-ink-3">안녕하세요</h2>
					<div class="grid gap-3">
						{#each aboutNativeParagraphs as para, idx (idx)}
							<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">
								{para}
							</p>
						{/each}
					</div>
					<div class="grid gap-2.5 rounded-tile border border-hairline bg-tile/60 px-3 py-3">
						<p class="text-micro font-bold text-ink-3">한국어 번역</p>
						{#each aboutKoParagraphs as para, idx (idx)}
							<p lang="ko" class="text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
								{para}
							</p>
						{/each}
					</div>
				</Card>
			{:else if aboutNativeParagraphs.length > 0}
				<Card variant="bordered" class="shrink-0 gap-3 rounded-panel p-4">
					<h2 class="text-xs font-bold tracking-wide text-ink-3">안녕하세요</h2>
					<div class="grid gap-3">
						{#each aboutNativeParagraphs as para, idx (idx)}
							<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">
								{para}
							</p>
						{/each}
					</div>
				</Card>
			{:else if aboutKoParagraphs.length > 0}
				<Card variant="bordered" class="shrink-0 gap-3 rounded-panel p-4">
					<h2 class="text-xs font-bold tracking-wide text-ink-3">안녕하세요</h2>
					<div class="grid gap-3">
						{#each aboutKoParagraphs as para, idx (idx)}
							<p class="text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{para}</p>
						{/each}
					</div>
				</Card>
			{/if}

			<Card variant="bordered" class="shrink-0 gap-2 rounded-panel p-4">
				<h2 class="text-xs font-bold tracking-wide text-ink-3">편지 리듬</h2>
				<p class="text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{paceSentence}</p>
			</Card>

			{#if person.interests && person.interests.length > 0}
				<Card variant="bordered" class="shrink-0 gap-2.5 rounded-panel p-4">
					<div class="flex flex-wrap items-center gap-2">
						<h2 class="text-caption font-bold text-ink-1">좋아하는 것들</h2>
						{#if sharedSet.size > 0 && person.interests.some((i) => sharedSet.has(i.trim().toLowerCase()))}
							<Badge tone="ok" class="text-micro">
								<Check size={10} strokeWidth={2.6} aria-hidden="true" />
								<span>공통 관심사</span>
							</Badge>
						{/if}
					</div>
					<div class="flex flex-wrap gap-1.5">
						{#each person.interests as interest (interest)}
							{@const shared = sharedSet.has(interest.trim().toLowerCase())}
							<Badge tone={shared ? 'ok' : 'neutral'} class="px-2.5 py-1 text-caption font-semibold">
								{#if shared}
									<Check size={12} strokeWidth={2.6} aria-hidden="true" />
								{/if}
								<span>{interest}</span>
							</Badge>
						{/each}
					</div>
				</Card>
			{/if}

			<Card variant="bordered" class="shrink-0 gap-0 overflow-hidden rounded-panel p-0">
				<div class="grid gap-2.5 p-4">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<h2 class="text-caption font-bold text-ink-1">제가 사는 {person.city}</h2>
						{#if localTime}
							<span class="text-micro font-semibold text-ink-3 tnum">현지 {localTime}</span>
						{/if}
					</div>

					{#if person.hometownNoteNative}
						<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
							{person.hometownNoteNative}
						</p>
						{#if person.hometownNote}
							<p lang="ko" class="border-l-2 border-hairline pl-2.5 text-caption leading-relaxed text-ink-3 [overflow-wrap:anywhere]">
								{person.hometownNote}
							</p>
						{/if}
					{:else if person.hometownNote}
						<p class="text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">{person.hometownNote}</p>
					{/if}

					<div class="grid gap-1.5 rounded-tile bg-tile px-3 py-2.5">
						<div class="flex min-w-0 items-center gap-2 text-micro text-ink-2">
							<span class="shrink-0 font-bold text-ink-1">한국</span>
							<span class="pp-route-dots h-0 flex-1" aria-hidden="true"></span>
							<MapPin size={12} strokeWidth={2.2} class="shrink-0 text-accent" aria-hidden="true" />
							<span class="pp-route-dots h-0 flex-1" aria-hidden="true"></span>
							<span class="shrink-0 font-bold text-ink-1">{person.city}</span>
						</div>
						<p class="text-center text-micro font-semibold text-ink-2 tnum">
							한국에서 {person.distance ? `${person.distance.toLocaleString()}km` : '—'}{timeDiff ? ` · ${timeDiff}` : ''}
						</p>
					</div>
				</div>
				<div class="pp-airmail-edge w-full" aria-hidden="true"></div>
			</Card>
		</div>
	</div>

	<div
		role="group"
		aria-label="프로필 하단 작업"
		class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))] lg:px-6"
	>
		<div class="mx-auto flex w-full max-w-4xl items-center gap-2">
			<Button
				variant={person.favourite ? 'soft' : 'outline'}
				size="icon"
				class="rounded-tile {person.favourite ? 'border border-accent text-accent' : 'text-ink-1'}"
				aria-label={person.favourite ? '즐겨찾기 해제' : '즐겨찾기'}
				aria-pressed={person.favourite}
				disabled={saving}
				onclick={() => onToggleFavourite(person)}
			>
				<Star size={18} strokeWidth={2} fill={person.favourite ? 'currentColor' : 'none'} aria-hidden="true" />
			</Button>

			<Button class="min-h-11 min-w-0 flex-1 rounded-tile text-sm" onclick={() => onOpenThread(person)}>
				<Mail size={16} strokeWidth={2.2} aria-hidden="true" class="shrink-0" />
				<span>편지함 열기</span>
			</Button>
		</div>
	</div>
</div>
