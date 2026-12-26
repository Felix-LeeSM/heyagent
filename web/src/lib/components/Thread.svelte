<script lang="ts">
import { ChevronLeft, Info, Mail } from '@lucide/svelte';
import { onDestroy, onMount, tick } from 'svelte';
import { fly } from 'svelte/transition';
import ComposeSheet from '#lib/components/ComposeSheet.svelte';
import Notebook from '#lib/components/Notebook.svelte';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { readDraft } from '#lib/drafts.ts';
import { formatLocalTime, formatTimeDiffFromSeoul } from '#lib/penpal.ts';
import { api } from '#lib/session.ts';
import { motionDuration } from '#lib/ui/motion.ts';
import { followFrame } from '#lib/ui/topLayerFrame.ts';

type Mark = { id: string; kind?: string; paragraph: number; sentence: number };
type Letter = {
	id: string;
	from: string;
	sent: string;
	read: string | null;
	body: string[][];
	photos: string[];
	notes: Mark[];
};
type ThreadData = { state: string; due: string | null; letters: Letter[] };

interface Props {
	id: string;
	name: string;
	zone: string;
	accountId?: number;
	city?: string;
	distance?: number;
	pace?: string;
	language?: string;
	close: () => void;
	onOpenProfile?: () => void;
	onDraftChange?: () => void;
}

let {
	id,
	name,
	zone,
	accountId = 0,
	city = '',
	distance = 0,
	pace = '',
	language = '',
	close,
	onOpenProfile,
	onDraftChange
}: Props = $props();

let thread = $state<ThreadData>();
let selectedNote = $state<string>();
let viewing = $state('');
let writing = $state(false);
let hasDraft = $state(false);
let error = $state('');
let infoOpen = $state(false);
let infoBtn = $state<HTMLButtonElement>();
let popoverCard = $state<HTMLDivElement>();
let tappedTimeId = $state<string | null>(null);
let hoveredTimeId = $state<string | null>(null);
let focusedTimeId = $state<string | null>(null);
let timeHideTimer: ReturnType<typeof setTimeout> | null = null;
let scrollEl = $state<HTMLDivElement>();
let version = 0;

$effect(() => {
	hasDraft = Boolean(readDraft(accountId, id));
});

function presentPopover(el: HTMLDivElement): () => void {
	const stopFollowing = followFrame(el);
	el.showPopover();
	return stopFollowing;
}

const isWaiting = $derived(thread?.state === 'scheduled' || thread?.state === 'sending');
const timeDiff = $derived(formatTimeDiffFromSeoul(zone));
const metaLine = $derived(
	[city, distance ? `${distance.toLocaleString()}km` : '', formatLocalTime(zone)]
		.filter(Boolean)
		.join(' · ')
);
const paceText = $derived(
	pace
		? pace.startsWith('보통 ')
			? `${pace} 걸려요.`
			: `보통 ${pace} 걸려요.`
		: '반나절에서 며칠 뒤에 도착해요.'
);

function isFinePointer(): boolean {
	return (
		typeof window !== 'undefined' && window.matchMedia('(hover: hover) and (pointer: fine)').matches
	);
}

function local(date: string, timeZone?: string): string {
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: timeZone || undefined,
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(new Date(date));
	} catch {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(new Date(date));
	}
}

function partnerLocalLabel(date: string): string {
	const formatted = local(date, zone);
	const prefix = city ? `${city} 현지 ` : '현지 ';
	return `${prefix}${formatted}${timeDiff ? ` (${timeDiff})` : ''}`;
}

function dayLabel(date: string): string {
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			weekday: 'short'
		}).format(new Date(date));
	} catch {
		return '';
	}
}

function handleTimeClick(letterId: string): void {
	if (isFinePointer()) {
		return;
	}
	if (timeHideTimer) {
		clearTimeout(timeHideTimer);
		timeHideTimer = null;
	}
	if (tappedTimeId === letterId) {
		tappedTimeId = null;
		return;
	}
	tappedTimeId = letterId;
	timeHideTimer = setTimeout(() => {
		if (tappedTimeId === letterId) {
			tappedTimeId = null;
		}
		timeHideTimer = null;
	}, 2800);
}

function joinSpace(text: string): string {
	if (language === 'ja') {
		return /[〜~…]$/.test(text.trimEnd()) ? ' ' : '';
	}
	return ' ';
}

async function load(): Promise<void> {
	const request = ++version;
	try {
		const result = await api<ThreadData>(`threads/${id}`);
		if (request !== version) {
			return;
		}
		thread = result;
		thread.letters ??= [];
		await tick();
		if (request !== version) {
			return;
		}
		if (scrollEl) {
			scrollEl.scrollTop = scrollEl.scrollHeight;
		}
		const last = thread.letters.at(-1);
		if (last && thread.letters.some((letter) => letter.from === 'persona' && !letter.read)) {
			await api(`threads/${id}/read/${last.id}`, 'PUT');
		}
	} catch {
		if (request !== version) {
			return;
		}
		error = '편지를 불러오지 못했어요. 잠시 뒤 다시 열어 주세요.';
	}
}

onMount(() => {
	void load();
});

onDestroy(() => {
	version++;
	if (timeHideTimer) {
		clearTimeout(timeHideTimer);
	}
});
</script>

<svelte:window
	onkeydown={(e) => {
		if (infoOpen && e.key === 'Escape') {
			e.stopPropagation();
			infoOpen = false;
		}
	}}
	onpointerdown={(e) => {
		if (
			infoOpen &&
			!(
				e.target instanceof Node &&
				(infoBtn?.contains(e.target) || popoverCard?.contains(e.target))
			)
		) {
			infoOpen = false;
		}
	}}
/>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<header class="relative flex min-h-14 shrink-0 items-center gap-1.5 border-b border-hairline bg-card px-2 py-1.5">
		<button
			type="button"
			class="icon-btn shrink-0"
			aria-label="돌아가기"
			onclick={close}
		>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</button>

		<button
			type="button"
			class="flex min-w-0 flex-1 cursor-pointer items-center gap-2.5 rounded-tile px-1 py-1 text-left transition-colors hover:bg-tile"
			onclick={() => onOpenProfile?.()}
			disabled={!onOpenProfile}
		>
			<Photo
				photo={{ src: `/api/avatars/${id}` }}
				fallback={name}
				alt=""
				class="size-9 shrink-0 rounded-full"
			/>
			<div class="grid min-w-0 flex-1">
				<span class="truncate text-body font-bold text-ink-1" title={name}>{name}</span>
				<span class="truncate text-micro text-ink-3 tnum" title={metaLine || zone}>
					{metaLine || `현지 시각 ${local(new Date().toISOString(), zone)}`}
				</span>
			</div>
		</button>

		<button
			bind:this={infoBtn}
			type="button"
			class="icon-btn shrink-0"
			aria-label="답장 리듬 안내"
			aria-expanded={infoOpen}
			onblur={() => {
				infoOpen = false;
			}}
			onclick={() => {
				infoOpen = !infoOpen;
			}}
		>
			<Info size={19} strokeWidth={2} aria-hidden="true" />
		</button>

		{#if infoOpen}
			<div popover="manual" class="popover-layer" {@attach presentPopover}>
				<div class="popover-layer-area">
					<div
						bind:this={popoverCard}
						role="tooltip"
						in:fly={{ y: -6, duration: motionDuration(160), opacity: 0 }}
						out:fly={{ y: -6, duration: motionDuration(130), opacity: 0 }}
						class="pointer-events-auto mt-14 mr-2 ml-auto w-52 rounded-panel border border-hairline bg-card px-3 py-2.5 text-micro leading-relaxed text-ink-2 shadow-toast"
					>
						<div class="flex items-center gap-1.5 font-bold text-ink-1">
							<span
								class="size-2 shrink-0 rounded-full {isWaiting ? 'bg-pending' : 'bg-accent'}"
								aria-hidden="true"
							></span>
							<span>{isWaiting ? '답장 기다리는 중' : '편지 도착'}</span>
						</div>
						<p class="mt-0.5 break-keep">{paceText}</p>
					</div>
				</div>
			</div>
		{/if}
	</header>

	<div
		bind:this={scrollEl}
		class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-x-hidden overflow-y-auto px-3 pt-3 pb-4"
	>
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		{#if thread}
			{#each thread.letters as letter, idx (letter.id)}
				{@const isMe = letter.from === 'user'}
				{@const currentDay = dayLabel(letter.sent)}
				{@const prevDay = idx > 0 ? dayLabel(thread.letters[idx - 1].sent) : ''}
				{@const showingLocal =
					tappedTimeId === letter.id ||
					hoveredTimeId === letter.id ||
					focusedTimeId === letter.id}
				{@const defaultTimeLabel = local(letter.sent)}
				{@const langAttr = language === 'ja' ? 'ja' : language === 'en' ? 'en' : undefined}
				{#if currentDay && currentDay !== prevDay}
					<div class="flex items-center justify-center pt-1">
						<span class="rounded-full bg-tile px-3 py-0.5 text-micro font-semibold text-ink-3 tnum">
							{currentDay}
						</span>
					</div>
				{/if}

				<article
					class="w-card min-w-0 border p-3.5 {isMe
						? 'ml-3 border-accent/20 bg-accent-soft/65'
						: 'border-hairline border-l-[3px] border-l-accent bg-card'}"
				>
					<div class="flex min-w-0 flex-wrap items-center justify-between gap-2 border-b border-hairline/80 pb-2">
						<div class="flex min-w-0 items-center gap-2">
							{#if !isMe}
								<Photo
									photo={{ src: `/api/avatars/${id}` }}
									fallback={name}
									alt=""
									class="size-6 shrink-0 rounded-full"
								/>
							{/if}
							<strong class="truncate text-caption font-bold text-ink-1">
								{isMe ? '내가 보낸 편지' : `${name}의 편지`}
							</strong>
						</div>

						{#if isMe}
							<span
								class="inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-micro font-bold tnum {letter.read
									? 'bg-ok-bg text-ok-ink'
									: 'bg-tile text-ink-2'}"
							>
								{#if !letter.read}
									<span class="size-1.5 rounded-full bg-pending" aria-hidden="true"></span>
								{/if}
								<span>{letter.read ? '읽음' : '보냄'}</span>
							</span>
						{:else if !letter.read}
							<span class="inline-flex shrink-0 items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-micro font-bold text-accent tnum">
								새 편지
							</span>
						{/if}
					</div>

					<div class="grid min-w-0 gap-2.5">
						{#each letter.body as paragraph, i}
							<p
								lang={langAttr}
								class="pp-letter-font text-sm leading-7 text-ink-1 [overflow-wrap:anywhere]"
							>
								{#each paragraph as sentence, j}{@const marks = letter.notes.filter((n) => n.paragraph === i + 1 && n.sentence === j + 1)}{@const space = j < paragraph.length - 1 ? joinSpace(sentence) : ''}{#if marks.length > 0}{@const first = marks[0]}<button
											type="button"
											class="inline cursor-pointer rounded-sm text-left text-inherit transition-colors hover:bg-tile/80"
											aria-label={first.kind === 'nuance' ? '어감 노트' : '표현 노트'}
											onclick={() => {
												selectedNote = first.id;
											}}
										><span
											class="{j > 0 ? 'ml-0.5 ' : ''}mr-1 inline-block size-1.5 -translate-y-0.5 rounded-full align-middle {first.kind === 'nuance'
												? 'bg-info-ink'
												: 'bg-accent'}"
											aria-hidden="true"
										></span>{sentence}</button>{#each marks.slice(1) as extra (extra.id)}<button
												type="button"
												class="ml-0.5 inline-flex cursor-pointer items-center justify-center rounded-full p-1 align-middle hover:bg-tile/80"
												aria-label={extra.kind === 'nuance' ? '어감 노트' : '표현 노트'}
												onclick={() => {
													selectedNote = extra.id;
												}}
											><span
												class="inline-block size-1.5 rounded-full {extra.kind === 'nuance'
													? 'bg-info-ink'
													: 'bg-accent'}"
												aria-hidden="true"
											></span></button>{/each}{space}{:else}{sentence}{space}{/if}{/each}
							</p>
						{/each}
					</div>

					{#if letter.photos.length === 1}
						{@const photo = letter.photos[0]}
						<figure class="my-1 overflow-hidden rounded-panel border border-hairline bg-tile/40">
							<button
								type="button"
								class="block w-full cursor-pointer overflow-hidden"
								aria-label="첨부 사진 크게 보기"
								onclick={() => {
									viewing = photo;
								}}
							>
								<Photo
									photo={{ src: `/api/photos/${photo}?size=thumb` }}
									alt="편지에 첨부된 사진"
									class="aspect-4/3 w-full"
								/>
							</button>
							{#if !isMe && city}
								<figcaption class="px-2.5 py-2 text-micro font-medium text-ink-3 tnum">
									{city}에서 보낸 사진
								</figcaption>
							{/if}
						</figure>
					{:else if letter.photos.length > 1}
						<div class="grid grid-cols-2 gap-2">
							{#each letter.photos as photo (photo)}
								<button
									type="button"
									class="cursor-pointer overflow-hidden rounded-tile border border-hairline"
									aria-label="첨부 사진 크게 보기"
									onclick={() => {
										viewing = photo;
									}}
								>
									<Photo
										photo={{ src: `/api/photos/${photo}?size=thumb` }}
										alt="편지에 첨부된 사진"
										class="aspect-4/3 w-full rounded-tile"
									/>
								</button>
							{/each}
						</div>
					{/if}

					{#if defaultTimeLabel}
						<div class="flex justify-end">
							<button
								type="button"
								class="cursor-pointer rounded-full px-1.5 py-0.5 text-micro font-medium transition-colors tnum {showingLocal
									? 'bg-accent-soft text-accent'
									: 'text-ink-3 hover:bg-tile hover:text-ink-2'}"
								aria-label={showingLocal
									? partnerLocalLabel(letter.sent)
									: `${defaultTimeLabel} — ${city || '상대'} 현지 시각 보기`}
								onmouseenter={() => {
									if (isFinePointer()) {
										hoveredTimeId = letter.id;
									}
								}}
								onmouseleave={() => {
									if (hoveredTimeId === letter.id) {
										hoveredTimeId = null;
									}
								}}
								onclick={() => handleTimeClick(letter.id)}
								onfocus={() => {
									focusedTimeId = letter.id;
								}}
								onblur={() => {
									if (focusedTimeId === letter.id) {
										focusedTimeId = null;
									}
								}}
							>
								{showingLocal ? partnerLocalLabel(letter.sent) : defaultTimeLabel}
							</button>
						</div>
					{/if}
				</article>
			{:else}
				<p class="rounded-panel border border-hairline bg-card px-4 py-10 text-center text-sm text-ink-2">
					첫 편지에 오늘의 작은 장면을 담아 보세요.
				</p>
			{/each}

			{#if thread.state !== 'empty' && thread.state !== 'delivered'}
				<p class="rounded-panel bg-accent-soft p-3.5 text-caption font-semibold text-accent">
					{thread.state === 'delayed'
						? '답장이 평소보다 조금 늦어지고 있어요.'
						: thread.due
							? `${local(thread.due)} 도착 예정`
							: '편지를 전달하고 있어요.'}
				</p>
			{/if}
		{/if}
	</div>

	<div
		role="group"
		aria-label="편지함 하단 작업"
		class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		{#if hasDraft}
			<p class="mb-1.5 text-center text-micro font-semibold text-accent">
				작성 중이던 초안이 저장되어 있어요
			</p>
		{/if}
		<button
			type="button"
			class="soft-cta w-full"
			onclick={() => {
				error = '';
				writing = true;
			}}
		>
			<Mail size={16} strokeWidth={2.2} aria-hidden="true" />
			<span>편지 쓰기</span>
		</button>
	</div>
</div>

<ComposeSheet
	open={writing}
	{id}
	{name}
	{accountId}
	subtitle={metaLine}
	{language}
	onDraftChange={(saved) => {
		hasDraft = saved;
		onDraftChange?.();
	}}
	onClose={() => {
		writing = false;
	}}
	onSent={load}
/>

<ModalDialog
	open={!!viewing}
	label="첨부 사진"
	placement="center"
	onClose={() => {
		viewing = '';
	}}
>
	<div class="grid max-h-[90dvh] w-full max-w-lg min-w-0 grid-cols-[minmax(0,1fr)] gap-3 overflow-auto rounded-panel bg-card p-3">
		{#if viewing}
			<Photo
				photo={{ src: `/api/photos/${viewing}?size=full` }}
				alt="첨부 사진"
				class="h-[65dvh] w-full rounded-tile object-contain!"
			/>
		{/if}
		<button
			type="button"
			class="min-h-11 cursor-pointer font-semibold text-accent"
			onclick={() => {
				viewing = '';
			}}
		>
			닫기
		</button>
	</div>
</ModalDialog>

<Notebook
	target={selectedNote}
	personaNames={{ [id]: name }}
	close={() => {
		selectedNote = undefined;
	}}
/>
