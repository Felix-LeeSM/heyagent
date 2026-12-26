<script lang="ts">
import { Bookmark, Trash2 } from '@lucide/svelte';
import { onMount } from 'svelte';
import BottomSheet from '#lib/components/sheets/BottomSheet.svelte';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

type Entry = {
	id: string;
	persona: string;
	language?: string;
	kind: string;
	original: string;
	context?: string;
	suggestion: string;
	alternative: string;
	tone: string;
	explanation: string;
	saved: boolean;
};

interface Props {
	target?: string;
	personaNames?: Record<string, string>;
	close?: () => void;
}

let { target, personaNames = {}, close }: Props = $props();

let saved = $state<Entry[]>([]);
let entry = $state<Entry>();
let sheetOpen = $state(false);
let heading = $state<HTMLHeadingElement>();
let busy = $state(false);
let error = $state('');
let version = 0;

function langAttr(language?: string): 'ja' | 'en' | undefined {
	return language === 'ja' || language === 'en' ? language : undefined;
}

function langBadge(language?: string): string {
	return language === 'ja' ? 'JA' : language === 'en' ? 'EN' : '';
}

function labelOf(personaId: string): string {
	return personaNames[personaId] || '펜팔';
}

async function loadSaved(): Promise<void> {
	const req = ++version;
	try {
		const list = (await api<Entry[]>('notes')) ?? [];
		if (req === version) {
			saved = list;
		}
	} catch {
		if (req === version) {
			error = '노트를 불러오지 못했어요.';
		}
	}
}

async function loadTarget(noteId: string): Promise<void> {
	const req = ++version;
	try {
		const loaded = await api<Entry>(`notes/${noteId}`);
		if (req === version) {
			entry = loaded;
		}
	} catch {
		if (req === version) {
			error = '노트를 불러오지 못했어요.';
		}
	}
}

$effect(() => {
	if (target) {
		sheetOpen = true;
		error = '';
		entry = undefined;
		void loadTarget(target);
	} else if (close) {
		sheetOpen = false;
	}
});

onMount(() => {
	if (!target && !close) {
		void loadSaved();
	}
});

async function toggle(note: Entry): Promise<void> {
	if (busy) {
		return;
	}
	busy = true;
	error = '';
	const nextSaved = !note.saved;
	try {
		await api(`notes/${note.id}`, note.saved ? 'DELETE' : 'PUT');
		note.saved = nextSaved;
		toast.show(nextSaved ? '표현 노트에 저장했어요' : '표현 노트에서 뺐어요');
		if (!target) {
			await loadSaved();
		}
	} catch {
		error = '보관함을 변경하지 못했어요.';
	} finally {
		busy = false;
	}
}

async function removeSaved(note: Entry): Promise<void> {
	if (busy) {
		return;
	}
	busy = true;
	error = '';
	try {
		await api(`notes/${note.id}`, 'DELETE');
		saved = saved.filter((item) => item.id !== note.id);
		toast.show('표현 노트에서 뺐어요');
	} catch {
		error = '보관함을 변경하지 못했어요.';
	} finally {
		busy = false;
	}
}

function handleClose(): void {
	if (busy) {
		return;
	}
	sheetOpen = false;
	error = '';
	close?.();
}
</script>

{#if !target && !close}
	<div class="mb-3 flex items-center justify-between gap-2">
		<h2 bind:this={heading} tabindex="-1" class="text-lg font-bold tracking-tight text-ink-1">표현 노트</h2>
		<span class="text-micro font-semibold text-ink-3 tnum">{saved.length}개</span>
	</div>

	{#if error && !sheetOpen}
		<p role="alert" class="mb-3 rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}

	{#if saved.length === 0}
		<div class="flex flex-col items-center rounded-panel border border-hairline bg-card px-4 py-12 text-center">
			<Bookmark size={24} strokeWidth={1.8} class="text-ink-3" aria-hidden="true" />
			<p class="mt-2 text-sm font-bold text-ink-1">아직 저장한 표현이 없어요</p>
			<p class="mt-1 text-caption text-ink-3">
				편지 속 문장 앞의 점을 눌러 기억할 표현을 저장해 보세요.
			</p>
		</div>
	{:else}
		<div class="grid grid-cols-[minmax(0,1fr)] gap-2.5">
			{#each saved as note (note.id)}
				<article class="grid min-w-0 gap-2 rounded-panel border border-hairline bg-card p-3.5">
					<div class="flex items-start justify-between gap-2">
						<div class="flex min-w-0 flex-wrap items-center gap-1.5">
							<span class="status-chip {note.kind === 'correction' ? 'need' : 'done'}">
								{note.kind === 'correction' ? '표현 다듬기' : '어감 노트'}
							</span>
							<span class="text-micro font-semibold text-ink-3">
								{labelOf(note.persona)}
							</span>
							{#if langBadge(note.language)}
								<span class="rounded-full bg-tile px-1.5 py-0.5 text-micro font-bold text-ink-2">
									{langBadge(note.language)}
								</span>
							{/if}
						</div>
						<button
							type="button"
							class="icon-btn -mt-2 -mr-2 shrink-0"
							aria-label={`${note.original} 표현 노트에서 제거`}
							disabled={busy}
							onclick={() => removeSaved(note)}
						>
							<Trash2 size={15} strokeWidth={2} aria-hidden="true" />
						</button>
					</div>

					<button
						type="button"
						class="grid w-full min-w-0 cursor-pointer gap-2 rounded-tile text-left transition-opacity hover:opacity-85"
						onclick={() => {
							error = '';
							entry = note;
							sheetOpen = true;
						}}
					>
						<div class="grid gap-0.5 rounded-tile bg-tile px-2.5 py-2">
							<span class="text-micro font-bold text-ink-3">원문</span>
							<p lang={langAttr(note.language)} class="pp-letter-font text-caption font-medium text-ink-1 [overflow-wrap:anywhere]">
								{note.original}
							</p>
						</div>

						<div class="grid gap-0.5">
							<span class="text-micro font-bold text-accent">
								{note.kind === 'correction' ? '다듬은 표현' : '비슷한 뜻'}
							</span>
							<p lang={langAttr(note.language)} class="pp-letter-font text-body font-bold text-ink-1 [overflow-wrap:anywhere]">
								{note.suggestion}
							</p>
						</div>

						{#if note.context && note.context !== note.original}
							<div class="grid gap-0.5 border-t border-hairline pt-2">
								<span class="text-micro font-bold text-ink-3">편지 원문 문맥</span>
								<p lang={langAttr(note.language)} class="pp-letter-font line-clamp-2 text-micro leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
									{note.context}
								</p>
							</div>
						{/if}
					</button>
				</article>
			{/each}
		</div>
	{/if}
{/if}

<BottomSheet
	open={sheetOpen}
	{busy}
	fallbackFocus={heading}
	title={entry ? (entry.kind === 'correction' ? '표현 다듬기' : '어감 노트') : '표현 노트'}
	onClose={handleClose}
>
	{#if entry}
		{@const note = entry}
		<div class="rounded-panel bg-tile p-3">
			<p class="text-micro font-bold text-ink-3">
				{note.kind === 'correction' ? '원문 · 내가 보낸 말' : '원문 · 상대가 쓴 표현'}
			</p>
			<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-body font-medium text-ink-1 [overflow-wrap:anywhere]">
				{note.original}
			</p>
		</div>

		{#if note.context && note.context !== note.original}
			<div class="rounded-panel border border-hairline bg-card p-3">
				<p class="text-micro font-bold text-ink-3">편지 원문 문맥</p>
				<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
					{note.context}
				</p>
			</div>
		{/if}

		<div class="rounded-panel bg-accent-soft p-3">
			<div class="flex flex-wrap items-center justify-between gap-1">
				<p class="text-micro font-bold text-accent">
					{note.kind === 'correction' ? '이렇게 써 볼까요?' : '이런 느낌이에요'}
				</p>
				{#if note.tone}
					<span class="text-micro font-medium text-ink-2">{note.tone}</span>
				{/if}
			</div>
			<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-body font-bold text-ink-1 [overflow-wrap:anywhere]">
				{note.suggestion}
			</p>
			{#if note.alternative}
				<p lang={langAttr(note.language)} class="pp-letter-font mt-1.5 border-t border-hairline pt-1.5 text-caption text-ink-2 [overflow-wrap:anywhere]">
					조금 다른 버전: {note.alternative}
				</p>
			{/if}
		</div>

		<div class="rounded-panel border border-hairline bg-card p-3">
			<p class="text-micro font-bold text-ink-3">메모</p>
			<p class="mt-1 text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
				{note.explanation}
			</p>
		</div>
	{/if}

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}

	{#snippet actions()}
		{#if entry}
			{@const note = entry}
			<button
				type="button"
				class="flex min-h-11 w-full cursor-pointer items-center justify-center rounded-tile px-4 text-sm font-bold transition-colors disabled:opacity-50 {note.saved
					? 'bg-tile text-ink-1 hover:bg-hairline'
					: 'bg-accent text-on-accent hover:bg-accent-hover'}"
				disabled={busy}
				onclick={() => toggle(note)}
			>
				{note.saved ? '보관함에서 삭제' : '표현 저장'}
			</button>
		{/if}
	{/snippet}
</BottomSheet>
