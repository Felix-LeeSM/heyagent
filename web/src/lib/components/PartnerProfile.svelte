<script lang="ts">
import { Check, ChevronLeft, Mail, MapPin, Star } from '@lucide/svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { formatLocalTime, formatTimeDiffFromSeoul, type Penpal } from '#lib/penpal.ts';

interface Props {
	person: Penpal;
	myInterests?: string[];
	saving?: boolean;
	onBack: () => void;
	onOpenThread: (person: Penpal) => void;
	onToggleFavourite: (person: Penpal) => void;
}

let {
	person,
	myInterests = [],
	saving = false,
	onBack,
	onOpenThread,
	onToggleFavourite
}: Props = $props();

const genderLabel = $derived(
	person.gender === 'female' ? '여성' : person.gender === 'male' ? '남성' : ''
);
const languageLabel = $derived(person.language === 'ja' ? '일본어' : '영어');
const localTime = $derived(formatLocalTime(person.zone));
const timeDiff = $derived(formatTimeDiffFromSeoul(person.zone));
const sharedSet = $derived(
	new Set(myInterests.map((item) => item.trim().toLowerCase()).filter(Boolean))
);
const locationLine = $derived(
	[
		person.age ? `${person.age}` : '',
		genderLabel,
		[person.city, person.country].filter(Boolean).join(', ')
	]
		.filter(Boolean)
		.join(' · ')
);
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<header class="flex min-h-13 shrink-0 items-center gap-1.5 border-b border-hairline bg-card px-2 py-1.5">
		<button
			type="button"
			class="icon-btn shrink-0"
			aria-label="이전 화면으로"
			onclick={onBack}
		>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</button>
		<h1 class="min-w-0 flex-1 truncate text-body font-bold text-ink-1" title={`${person.name} 프로필`}>
			{person.name} 프로필
		</h1>
	</header>

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-2.5 overflow-y-auto px-3 pt-3 pb-4">
		<section class="grid grid-cols-[minmax(0,1fr)] gap-3 rounded-panel border border-hairline bg-card p-3.5">
			<div class="flex min-w-0 items-center gap-3.5">
				<Photo
					photo={{ src: `/api/avatars/${person.id}` }}
					fallback={person.name}
					alt=""
					class="size-20 shrink-0 rounded-full border border-hairline"
				/>
				<div class="grid min-w-0 flex-1 gap-1">
					<div class="flex min-w-0 flex-wrap items-baseline gap-1.5">
						<span class="truncate text-lg font-bold text-ink-1" title={person.name}>{person.name}</span>
						{#if person.handle}
							{@const handleText = person.handle.startsWith('@') ? person.handle : `@${person.handle}`}
							<span class="truncate text-caption text-ink-3" title={handleText}>{handleText}</span>
						{/if}
					</div>
					{#if locationLine}
						<p class="text-caption text-ink-2 [overflow-wrap:anywhere]">{locationLine}</p>
					{/if}
					{#if person.traits.length > 0}
						<div class="flex flex-wrap items-center gap-1 pt-0.5">
							{#each person.traits as trait (trait)}
								<span class="rounded-full bg-tile px-2 py-0.5 text-micro font-semibold text-ink-2">
									{trait}
								</span>
							{/each}
						</div>
					{/if}
				</div>
			</div>

			{#if person.quote}
				<p
					lang={person.language === 'ja' ? 'ja' : 'en'}
					class="pp-letter-font rounded-tile bg-accent-soft px-3 py-2 text-caption leading-relaxed text-ink-1 [overflow-wrap:anywhere]"
				>
					“{person.quote}”
				</p>
			{/if}
		</section>

		{#if person.about}
			<section class="grid gap-1.5 rounded-panel border border-hairline bg-card p-3.5">
				<h2 class="text-caption font-bold text-ink-1">자기소개</h2>
				<p class="text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
					{person.about}
				</p>
			</section>
		{/if}

		<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
			<h2 class="text-caption font-bold text-ink-1">한눈에 보기</h2>
			<div class="grid grid-cols-3 gap-2">
				<div class="min-w-0 rounded-tile bg-tile p-2.5">
					<p class="text-micro font-bold text-ink-3">출신</p>
					<p class="mt-0.5 break-keep text-caption font-bold text-ink-1 [overflow-wrap:anywhere]">
						{person.hometown || person.city}
					</p>
				</div>
				<div class="min-w-0 rounded-tile bg-tile p-2.5">
					<p class="text-micro font-bold text-ink-3">시간대</p>
					<p class="mt-0.5 break-keep text-caption font-bold text-ink-1 tnum">
						{timeDiff || localTime || '—'}
					</p>
				</div>
				<div class="min-w-0 rounded-tile bg-tile p-2.5">
					<p class="text-micro font-bold text-ink-3">답장 리듬</p>
					<p class="mt-0.5 break-keep text-caption font-bold text-ink-1 [overflow-wrap:anywhere]">
						{person.pace || '천천히'}
					</p>
				</div>
			</div>
		</section>

		<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
			<h2 class="text-caption font-bold text-ink-1">언어</h2>
			<div class="flex flex-wrap gap-1.5">
				<span class="inline-flex items-center gap-1.5 rounded-full bg-tile px-2.5 py-1 text-caption">
					<span class="font-bold text-ink-1">{languageLabel}</span>
					<span class="inline-flex items-center gap-0.5" aria-hidden="true">
						<span class="size-1.5 rounded-full bg-accent"></span>
						<span class="size-1.5 rounded-full bg-accent"></span>
						<span class="size-1.5 rounded-full bg-accent"></span>
					</span>
					<span class="text-micro text-ink-3">모국어</span>
					<span class="sr-only">3단계 중 3단계 (모국어)</span>
				</span>
			</div>
		</section>

		{#if person.interests && person.interests.length > 0}
			<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
				<div class="flex flex-wrap items-center gap-2">
					<h2 class="text-caption font-bold text-ink-1">관심사</h2>
					{#if sharedSet.size > 0 && person.interests.some((i) => sharedSet.has(i.trim().toLowerCase()))}
						<span class="inline-flex items-center gap-0.5 rounded-full bg-ok-bg px-2 py-0.5 text-micro font-bold text-ok-ink">
							<Check size={10} strokeWidth={2.6} aria-hidden="true" />
							<span>공통 관심사</span>
						</span>
					{/if}
				</div>
				<div class="flex flex-wrap gap-1.5">
					{#each person.interests as interest (interest)}
						{@const shared = sharedSet.has(interest.trim().toLowerCase())}
						<span
							class="inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-caption font-semibold {shared
								? 'bg-ok-bg text-ok-ink'
								: 'bg-tile text-ink-2'}"
						>
							{#if shared}
								<Check size={12} strokeWidth={2.6} aria-hidden="true" />
							{/if}
							<span>{interest}</span>
						</span>
					{/each}
				</div>
			</section>
		{/if}

		<section class="overflow-hidden rounded-panel border border-hairline bg-card">
			<div class="grid gap-2.5 p-3.5">
				<div class="flex items-center justify-between gap-2">
					<h2 class="text-caption font-bold text-ink-1">{person.country || person.city} 소개</h2>
					{#if localTime}
						<span class="rounded-full bg-tile px-2 py-0.5 text-micro font-bold text-ink-2 tnum">
							{localTime}
						</span>
					{/if}
				</div>
				{#if person.hometownNote}
					<p class="text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
						{person.hometownNote}
					</p>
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
		</section>
	</div>

	<div
		role="group"
		aria-label="프로필 하단 작업"
		class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		<button
			type="button"
			class="inline-flex size-11 shrink-0 cursor-pointer items-center justify-center rounded-tile border transition-colors disabled:opacity-50 {person.favourite
				? 'border-accent bg-accent-soft text-accent'
				: 'border-hairline bg-card text-ink-1 hover:bg-tile'}"
			aria-label={person.favourite ? '즐겨찾기 해제' : '즐겨찾기'}
			aria-pressed={person.favourite}
			disabled={saving}
			onclick={() => onToggleFavourite(person)}
		>
			<Star
				size={18}
				strokeWidth={2}
				fill={person.favourite ? 'currentColor' : 'none'}
				aria-hidden="true"
			/>
		</button>

		<button
			type="button"
			class="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-3 text-sm font-bold whitespace-nowrap text-on-accent transition-colors hover:bg-accent-hover"
			onclick={() => onOpenThread(person)}
		>
			<Mail size={16} strokeWidth={2.2} aria-hidden="true" class="shrink-0" />
			<span>편지함 열기</span>
		</button>
	</div>
</div>
