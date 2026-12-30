<script lang="ts">
import { Bookmark, Plus, Trash2 } from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { BottomSheet } from '#lib/components/ui/sheet/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import {
	langAttr,
	langCodeBadge,
	type NoteEntry,
	normalizeManualWord,
	noteKindBadge
} from '#lib/domain/mail.ts';
import NoteDetailSheet from '#lib/screens/NoteDetailSheet.svelte';
import TabHeader from '#lib/screens/TabHeader.svelte';
import { createNotesState } from '#lib/state/notes.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	personaNames?: Record<string, string>;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
}

let { personaNames = {}, unreadNotices = 0, onOpenAlerts }: Props = $props();

const notes = createNotesState({
	notify: (message) => toast.show(message)
});

const emptyForm = () => ({
	lang: 'ja' as 'ja' | 'en',
	text: '',
	meaning: '',
	example: '',
	memo: '',
	error: ''
});
let sheetOpen = $state(false);
let addOpen = $state(false);
let addForm = $state(emptyForm());
let heading = $state<HTMLHeadingElement>();

function labelOf(personaId: string): string {
	return personaId ? personaNames[personaId] || '펜팔' : '직접 추가';
}

onMount(() => {
	void notes.loadSaved();
});

function openDetail(note: NoteEntry): void {
	notes.error = '';
	notes.entry = note;
	sheetOpen = true;
}

function closeSheet(): void {
	if (!notes.busy && !notes.explaining) {
		sheetOpen = false;
		notes.error = '';
	}
}

async function submitAdd(): Promise<void> {
	const text = normalizeManualWord(addForm.text);
	if (!text) {
		addForm.error = '저장할 표현을 1~120자 사이 한 줄로 입력해 주세요.';
		return;
	}
	const created = await notes.createVocab({
		language: addForm.lang,
		text,
		suggestion: addForm.meaning.trim(),
		example: addForm.example.trim(),
		explanation: addForm.memo.trim()
	});
	if (!created) {
		addForm.error = notes.error || '표현을 저장하지 못했어요.';
		return;
	}
	addForm = emptyForm();
	addOpen = false;
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<TabHeader title="표현 노트" bind:heading focusable {unreadNotices} {onOpenAlerts} />

	<div class="flex shrink-0 items-center justify-between gap-2 border-b border-hairline bg-card px-4 py-2 lg:px-6">
		<span class="text-micro font-semibold text-ink-3 tnum">저장한 표현 {notes.saved.length}개</span>
		<Button variant="soft" size="mini" class="min-h-9 rounded-full px-3 text-xs font-bold" onclick={() => { addForm.error = ''; addOpen = true; }}>
			<Plus size={14} strokeWidth={2.2} aria-hidden="true" />
			<span>표현 추가</span>
		</Button>
	</div>

	<div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto px-3 pt-3 pb-4 lg:px-6 lg:py-5">
		{#if notes.error && !sheetOpen && !addOpen}
			<p role="alert" class="mx-auto w-full max-w-5xl rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{notes.error}
			</p>
		{/if}

		{#if notes.saved.length === 0}
			<div class="mx-auto my-auto w-full max-w-md py-4">
				<Card variant="bordered" class="flex flex-col items-center px-4 py-12 text-center">
					<Bookmark size={24} strokeWidth={1.8} class="text-ink-3" aria-hidden="true" />
					<p class="mt-2 text-sm font-bold text-ink-1">아직 저장한 표현이 없어요</p>
					<p class="mt-1 text-caption text-ink-3">편지에서 단어를 드래그하거나 위 버튼으로 직접 추가해 보세요.</p>
				</Card>
			</div>
		{:else}
			<div class="mx-auto grid w-full max-w-5xl grid-cols-[minmax(0,1fr)] gap-2.5 lg:grid-cols-2 lg:items-start lg:gap-3">
				{#each notes.saved as note (note.id)}
					{@const meta = noteKindBadge(note.kind)}
					<article class="grid min-w-0 shrink-0 grid-cols-[minmax(0,1fr)] gap-2 rounded-[1.25rem] border border-hairline bg-card p-3.5 text-card-foreground">
						<div class="flex items-start justify-between gap-2">
							<div class="flex min-w-0 flex-wrap items-center gap-1.5">
								<Badge tone={meta.tone}>{meta.label}</Badge>
								<span class="text-micro font-semibold text-ink-3">
									{labelOf(note.persona)}{langCodeBadge(note.language) ? ` · ${langCodeBadge(note.language)}` : ''}
								</span>
							</div>
							<Button
								variant="ghost"
								size="icon"
								class="-mt-2 -mr-2"
								aria-label={`${note.original} 표현 노트에서 제거`}
								disabled={notes.busy || notes.explaining}
								onclick={() => void notes.removeSaved(note)}
							>
								<Trash2 size={15} strokeWidth={2} aria-hidden="true" />
							</Button>
						</div>

						<Button
							variant="unstyled"
							size="none"
							class="grid w-full min-w-0 gap-2 rounded-tile text-left transition-opacity hover:opacity-85"
							onclick={() => openDetail(note)}
						>
							<div class="grid gap-0.5 rounded-tile bg-tile/80 px-2.5 py-2">
								<span class="text-micro font-bold text-ink-3">원문</span>
								<p lang={langAttr(note.language)} class="pp-letter-font text-caption font-medium text-ink-1 [overflow-wrap:anywhere]">
									{note.original}
								</p>
							</div>

							{#if note.kind === 'vocab' && !note.suggestion}
								<p class="px-0.5 text-caption font-semibold text-accent">눌러서 AI 풀이 받기</p>
							{:else}
								<div class="grid gap-0.5 px-0.5">
									<span class="text-micro font-bold text-accent">
										{note.kind === 'correction' ? '다듬은 표현' : '한국어 뜻'}
									</span>
									<p lang={langAttr(note.language)} class="pp-letter-font text-body font-bold text-ink-1 [overflow-wrap:anywhere]">
										{note.suggestion}
									</p>
								</div>
							{/if}

							{#if note.example || (note.context && note.context !== note.original)}
								<div class="grid gap-0.5 border-t border-hairline px-0.5 pt-2">
									<span class="text-micro font-bold text-ink-3">{note.example ? '예문' : '편지 원문 문맥'}</span>
									<p lang={langAttr(note.language)} class="pp-letter-font line-clamp-2 text-micro leading-relaxed text-ink-2 [overflow-wrap:anywhere]">{note.example || note.context}</p>
								</div>
							{/if}
						</Button>
					</article>
				{/each}
			</div>
		{/if}
	</div>
</div>

<BottomSheet open={addOpen} busy={notes.busy} title="표현 직접 추가" closeLabel="표현 추가 닫기" fallbackFocus={heading} onClose={() => { if (!notes.busy) { addOpen = false; addForm.error = ''; } }}>
	<div class="grid gap-3">
		<div class="flex gap-1.5" role="group" aria-label="언어 선택">
			{#each [{ id: 'ja', label: '일본어' }, { id: 'en', label: '영어' }] as opt (opt.id)}
				<Button variant="unstyled" size="none" aria-pressed={addForm.lang === opt.id} class="min-h-11 rounded-full px-3.5 text-xs font-bold {addForm.lang === opt.id ? 'bg-day-active-bg text-day-active-fg' : 'bg-tile text-ink-2'}" onclick={() => { addForm.lang = opt.id as 'ja' | 'en'; }}>{opt.label}</Button>
			{/each}
		</div>
		<div class="grid gap-1"><Label for="vocab-text">표현 *</Label><Input id="vocab-text" bind:value={addForm.text} maxlength={120} placeholder="예: 木漏れ日 / break a leg" /></div>
		<div class="grid gap-1"><Label for="vocab-example">예문 (선택)</Label><Textarea id="vocab-example" bind:value={addForm.example} rows={2} maxlength={300} placeholder="비워 두면 나중에 AI 풀이로 함께 받을 수 있어요." /></div>
		<div class="grid gap-1"><Label for="vocab-meaning">뜻 (선택)</Label><Input id="vocab-meaning" bind:value={addForm.meaning} maxlength={160} placeholder="직접 적거나 나중에 AI 풀이 받기" /></div>
		<div class="grid gap-1"><Label for="vocab-memo">메모 (선택)</Label><Textarea id="vocab-memo" bind:value={addForm.memo} rows={2} maxlength={500} /></div>
		{#if addForm.error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">{addForm.error}</p>
		{/if}
	</div>
	{#snippet actions()}
		<Button variant="secondary" class="min-h-11 rounded-tile border border-hairline px-4 text-sm" disabled={notes.busy} onclick={() => { if (!notes.busy) { addOpen = false; addForm.error = ''; } }}>닫기</Button>
		<Button class="min-h-11 flex-1 rounded-tile text-sm" disabled={notes.busy} onclick={() => void submitAdd()}>저장</Button>
	{/snippet}
</BottomSheet>

<NoteDetailSheet
	open={sheetOpen}
	entry={notes.entry}
	{personaNames}
	busy={notes.busy}
	explaining={notes.explaining}
	error={notes.error}
	fallbackFocus={heading}
	onToggle={(note) => { void notes.toggle(note, true).then((ok) => { if (ok && note.kind === 'vocab') sheetOpen = false; }); }}
	onExplain={(note) => void notes.explain(note)}
	onClose={closeSheet}
/>
