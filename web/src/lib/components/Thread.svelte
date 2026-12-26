<script lang="ts">
import { ChevronLeft, Clock3, Info, Mail } from '@lucide/svelte';
import { onDestroy, onMount, tick } from 'svelte';
import { fly } from 'svelte/transition';
import ComposeSheet from '#lib/components/ComposeSheet.svelte';
import Notebook from '#lib/components/Notebook.svelte';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { shouldPersistDraft } from '#lib/domain/drafts.ts';
import { readDraft } from '#lib/drafts.ts';
import { formatLocalTime } from '#lib/penpal.ts';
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
let there = $state(false);
let version = 0;

$effect(() => {
	hasDraft = Boolean(readDraft(accountId, id));
});

function presentPopover(el: HTMLDivElement): () => void {
	const stopFollowing = followFrame(el);
	el.showPopover();
	return stopFollowing;
}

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

function dayLabel(date: string, timeZone?: string): string {
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: timeZone || undefined,
			month: 'short',
			day: 'numeric',
			weekday: 'short'
		}).format(new Date(date));
	} catch {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			weekday: 'short'
		}).format(new Date(date));
	}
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
	<header class="relative flex min-h-14 shrink-0 items-center gap-1 border-b border-hairline bg-card px-2 py-1.5">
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
			class="flex min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-tile px-1 py-1 text-left transition-colors hover:bg-tile"
			onclick={() => onOpenProfile?.()}
			disabled={!onOpenProfile}
		>
			<Photo
				photo={{ src: `/api/avatars/${id}` }}
				fallback={name}
				alt=""
				class="size-9 shrink-0 rounded-full border border-hairline"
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
			<Info size={18} strokeWidth={2} aria-hidden="true" />
		</button>

		{#if infoOpen}
			<div popover="manual" class="popover-layer" {@attach presentPopover}>
				<div class="popover-layer-area">
					<div
						bind:this={popoverCard}
						role="tooltip"
						in:fly={{ y: -6, duration: motionDuration(160), opacity: 0 }}
						out:fly={{ y: -6, duration: motionDuration(130), opacity: 0 }}
						class="pointer-events-auto mt-14 mr-2 ml-auto w-56 rounded-panel border border-hairline bg-card px-3 py-2.5 text-micro leading-relaxed text-ink-2 shadow-toast"
					>
						<div class="flex items-center gap-1.5 font-bold text-ink-1">
							<Clock3 size={13} class="text-accent" aria-hidden="true" />
							<span>{thread?.state === 'scheduled' || thread?.state === 'sending' ? '답장 기다리는 중' : '답장 리듬'}</span>
						</div>
						<p class="mt-1">{paceText}</p>
					</div>
				</div>
			</div>
		{/if}
	</header>

	<div class="flex shrink-0 items-center justify-end border-b border-hairline bg-card px-3 py-1">
		<button
			type="button"
			class="min-h-8 cursor-pointer rounded-full px-2.5 text-micro font-bold text-accent hover:bg-accent-soft"
			aria-pressed={there}
			onclick={() => {
				there = !there;
			}}
		>
			{there ? '내 시각으로 보기' : '상대 시각으로 보기'}
		</button>
	</div>

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-x-hidden overflow-y-auto px-3 pt-3 pb-4">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		{#if thread}
			{#each thread.letters as letter, idx (letter.id)}
				{@const isMe = letter.from === 'user'}
				{@const currentDay = dayLabel(letter.sent, there ? zone : undefined)}
				{@const prevDay = idx > 0 ? dayLabel(thread.letters[idx - 1].sent, there ? zone : undefined) : ''}
				{#if currentDay !== prevDay}
					<div class="flex items-center justify-center pt-1">
						<span class="rounded-full bg-tile px-3 py-0.5 text-micro font-semibold text-ink-3 tnum">
							{currentDay}
						</span>
					</div>
				{/if}

				<article
					class="grid min-w-0 gap-2.5 rounded-panel border p-3.5 {isMe
						? 'ml-3 border-accent/20 bg-accent-soft'
						: 'border-hairline border-l-[3px] border-l-accent bg-card'}"
				>
					<header class="flex min-w-0 flex-wrap items-center justify-between gap-2 border-b border-hairline pb-2">
						<div class="flex min-w-0 items-center gap-2">
							{#if !isMe}
								<Photo
									photo={{ src: `/api/avatars/${id}` }}
									fallback={name}
									alt=""
									class="size-6 shrink-0 rounded-full border border-hairline"
								/>
							{/if}
							<strong class="truncate text-caption font-bold text-ink-1">
								{isMe ? '나' : name}
							</strong>
						</div>
						<span class="inline-flex shrink-0 items-center gap-1.5 text-micro text-ink-3 tnum">
							<time datetime={letter.sent}>{local(letter.sent, there ? zone : undefined)}</time>
							{#if isMe}
								<span class="rounded-full px-1.5 py-0.5 font-bold {letter.read ? 'bg-ok-bg text-ok-ink' : 'bg-tile text-ink-2'}">
									{letter.read ? '읽음' : '보냄'}
								</span>
							{:else if !letter.read}
								<span class="rounded-full bg-accent-soft px-1.5 py-0.5 font-bold text-accent">
									새 편지
								</span>
							{/if}
						</span>
					</header>

					<div class="grid min-w-0 gap-2">
						{#each letter.body as paragraph, i}
							<p
								lang={language === 'ja' ? 'ja' : language === 'en' ? 'en' : undefined}
								class="pp-letter-font text-sm leading-7 text-ink-1 [overflow-wrap:anywhere]"
							>
								{#each paragraph as sentence, j}{#each letter.notes.filter((n) => n.paragraph === i + 1 && n.sentence === j + 1) as mark (mark.id)}<button
											type="button"
											class="relative mr-1 inline-flex min-h-7 min-w-7 cursor-pointer items-center justify-center rounded-full align-middle after:absolute after:-inset-2 {mark.kind === 'nuance' ? 'text-info-ink hover:bg-info-bg' : 'text-accent hover:bg-accent-soft'}"
											aria-label={mark.kind === 'nuance' ? '어감 노트' : '표현 노트'}
											onclick={() => {
												selectedNote = mark.id;
											}}
										><span class="size-2 rounded-full {mark.kind === 'nuance' ? 'bg-info-ink' : 'bg-accent'}" aria-hidden="true"></span></button>{/each}{sentence}{' '}{/each}
							</p>
						{/each}
					</div>

					{#if letter.photos.length}
						<div class="grid grid-cols-2 gap-2">
							{#each letter.photos as photo (photo)}
								<button
									type="button"
									class="cursor-pointer overflow-hidden rounded-tile"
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

	<div class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]">
		{#if hasDraft}
			<p class="mb-1.5 text-center text-micro font-semibold text-accent">
				작성 중이던 초안이 저장되어 있어요
			</p>
		{/if}
		<button
			type="button"
			class="flex min-h-11 w-full cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-4 text-sm font-bold text-on-accent transition-colors hover:bg-accent-hover"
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
	onDraftChange={(next) => {
		hasDraft = shouldPersistDraft(next);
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
