<script lang="ts">
import { Image as ImageIcon, Send, X } from '@lucide/svelte';
import { onDestroy } from 'svelte';
import { downsize } from '#lib/attachments.ts';
import BottomSheet from '#lib/components/sheets/BottomSheet.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { clearDraft, readDraft, writeDraft } from '#lib/drafts.ts';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	open: boolean;
	id: string;
	name: string;
	accountId?: number;
	subtitle?: string;
	language?: string;
	onClose: () => void;
	onSent: () => Promise<void>;
	onDraftChange?: (saved: boolean) => void;
}

let {
	open,
	id,
	name,
	accountId = 0,
	subtitle = '',
	language = '',
	onClose,
	onSent,
	onDraftChange
}: Props = $props();

const textareaId = $props.id();

let text = $state('');
let loadedKey = $state('');
let draftSaved = $state(false);
let photos = $state<{ blob: Blob; src: string }[]>([]);
let error = $state('');
let busy = $state(false);
let count = $derived(Array.from(text).length);

$effect(() => {
	const nextKey = `${accountId}:${id}`;
	if (nextKey !== loadedKey) {
		loadedKey = nextKey;
		text = readDraft(accountId, id);
		draftSaved = Boolean(text);
	}
});

function remove(src: string): void {
	URL.revokeObjectURL(src);
	photos = photos.filter((p) => p.src !== src);
}

function clear(): void {
	for (const p of photos) {
		URL.revokeObjectURL(p.src);
	}
	photos = [];
}

onDestroy(() => {
	clear();
});

function handleClose(): void {
	if (busy) {
		return;
	}
	error = '';
	onClose();
}

async function select(input: HTMLInputElement): Promise<void> {
	const files = Array.from(input.files ?? []);
	input.value = '';
	if (files.length + photos.length > 2) {
		error = '사진은 두 장까지 첨부할 수 있어요.';
		return;
	}
	busy = true;
	error = '';
	try {
		for (const f of files) {
			const blob = await downsize(f);
			photos.push({ blob, src: URL.createObjectURL(blob) });
		}
	} catch {
		error = '사진을 열지 못했어요. 20MB 이하, 가로세로 비율 4대1 이내의 사진을 골라 주세요.';
	} finally {
		busy = false;
	}
}

async function send(): Promise<void> {
	if (busy || count > 2000 || (!text.trim() && !photos.length)) {
		return;
	}
	busy = true;
	error = '';
	const body = new FormData();
	body.set('text', new Blob([text], { type: 'text/plain' }), 'letter.txt');
	for (const p of photos) {
		body.append('photos', p.blob, 'attachment.jpg');
	}
	try {
		await api(`threads/${id}`, 'POST', body);
		clear();
		clearDraft(accountId, id);
		text = '';
		draftSaved = false;
		onDraftChange?.(false);
		onClose();
		toast.show(`${name}님에게 편지를 보냈어요`);
		await onSent();
	} catch {
		error = '전송을 확인하지 못했어요. 우편함을 확인한 뒤 다시 시도해 주세요.';
	} finally {
		busy = false;
	}
}
</script>

<BottomSheet
	{open}
	{busy}
	title={`${name}님에게 편지 쓰기`}
	{subtitle}
	closeLabel="편지 쓰기 닫기"
	onClose={handleClose}
>
	<div class="grid gap-1.5">
		<label for={textareaId} class="sr-only">편지 내용</label>
		<textarea
			id={textareaId}
			lang={language === 'ja' ? 'ja' : language === 'en' ? 'en' : undefined}
			rows="6"
			bind:value={text}
			oninput={(e) => {
				const saved = writeDraft(accountId, id, e.currentTarget.value);
				draftSaved = saved;
				onDraftChange?.(saved);
			}}
			disabled={busy}
			placeholder="오늘은 어떤 하루를 보냈나요?"
			class="pp-letter-font w-full min-w-0 resize-none rounded-panel border border-hairline bg-tile/55 px-3.5 py-3 text-sm leading-relaxed text-ink-1 placeholder:text-ink-3 focus:border-accent focus:outline-none [overflow-wrap:anywhere]"
		></textarea>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<label class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-tile px-2.5 text-caption font-semibold text-ink-2 transition-colors focus-within:ring-2 hover:bg-tile hover:text-ink-1">
				<ImageIcon size={15} strokeWidth={2} aria-hidden="true" />
				<span>사진 첨부 ({photos.length}/2)</span>
				<input
					class="sr-only"
					type="file"
					accept="image/*"
					multiple
					disabled={busy || photos.length >= 2}
					onchange={(e) => select(e.currentTarget)}
				/>
			</label>
			<div class="flex flex-wrap items-center gap-2 text-micro tnum">
				{#if draftSaved}
					<span class="font-semibold text-accent">임시 저장됨</span>
				{/if}
				<span class={count > 2000 ? 'font-bold text-error-ink' : 'text-ink-3'}>
					{count} / 2,000자
				</span>
			</div>
		</div>
	</div>

	{#if photos.length > 0}
		<div class="flex flex-wrap gap-2.5">
			{#each photos as photo, i (photo.src)}
				<button
					type="button"
					class="relative cursor-pointer"
					aria-label={`${i + 1}번째 사진 삭제`}
					disabled={busy}
					onclick={() => remove(photo.src)}
				>
					<Photo {photo} class="size-20 rounded-tile border border-hairline" alt="" />
					<X
						size={18}
						class="absolute top-1 right-1 rounded-full bg-card p-0.5 text-ink-1 shadow-toast"
						aria-hidden="true"
					/>
				</button>
			{/each}
		</div>
	{/if}

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}

	{#snippet actions()}
		<button
			type="button"
			class="inline-flex min-h-11 shrink-0 cursor-pointer items-center justify-center rounded-tile border border-hairline bg-tile px-4 text-sm font-bold text-ink-1 transition-colors hover:bg-hairline disabled:opacity-50"
			disabled={busy}
			onclick={handleClose}
		>
			닫기
		</button>
		<button
			type="button"
			class="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-4 text-sm font-bold text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:bg-tile disabled:text-ink-3"
			disabled={busy || count > 2000 || (!text.trim() && !photos.length)}
			onclick={send}
		>
			<Send size={15} strokeWidth={2.2} aria-hidden="true" />
			<span>{busy ? '처리 중…' : '편지 보내기'}</span>
		</button>
	{/snippet}
</BottomSheet>
