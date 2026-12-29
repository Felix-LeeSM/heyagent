<script lang="ts">
import { Image as ImageIcon, Mail, Maximize2, Minimize2, Send, X } from '@lucide/svelte';
import { onDestroy } from 'svelte';
import { Button } from '#lib/components/ui/button/index.ts';
import { FileTrigger } from '#lib/components/ui/file-trigger/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import { langAttr } from '#lib/domain/mail.ts';
import {
	COMPOSE_MAX_CHARS,
	COMPOSE_MAX_PHOTOS,
	createComposeState
} from '#lib/state/compose.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	id: string;
	name: string;
	accountId?: number;
	language?: string;
	loadDraft: (accountId: number, personaId: string) => string;
	saveDraft: (accountId: number, personaId: string, text: string) => boolean;
	resizeImage: (file: File) => Promise<Blob>;
	sendLetter: (
		accountId: number,
		personaId: string,
		text: string,
		blobs: Blob[]
	) => Promise<{ ok: boolean; error: string }>;
	onSent: () => Promise<void>;
	onDraftChange?: (saved: boolean) => void;
}

let {
	id,
	name,
	accountId = 0,
	language = '',
	loadDraft,
	saveDraft,
	resizeImage,
	sendLetter,
	onSent,
	onDraftChange
}: Props = $props();

const textareaId = $props.id();
let expanded = $state(false);

const compose = createComposeState({
	loadDraft: (acc, persona) => loadDraft(acc, persona),
	saveDraft: (acc, persona, text) => saveDraft(acc, persona, text),
	resizeImage: (file) => resizeImage(file),
	sendLetter: (acc, persona, text, blobs) => sendLetter(acc, persona, text, blobs),
	notify: (message) => toast.show(message),
	onDraftChange: (saved) => onDraftChange?.(saved),
	onSent: () => onSent()
});

let lastId = '';

$effect(() => {
	if (id !== lastId) {
		lastId = id;
		expanded = false;
	}
	compose.syncTarget(accountId, id);
});

onDestroy(() => {
	compose.dispose();
});

function handleKeydown(event: KeyboardEvent): void {
	if (event.isComposing || event.keyCode === 229) {
		return;
	}
	if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
		event.preventDefault();
		void compose.send(accountId, id, name);
	}
}
</script>

<section
	aria-label="편지 쓰기"
	class="shrink-0 border-t border-hairline bg-card px-6 py-4"
>
	<div class="mx-auto grid w-full max-w-2xl grid-cols-[minmax(0,1fr)] gap-2.5">
		<div class="flex min-w-0 items-center justify-between gap-2">
			<div class="flex min-w-0 items-center gap-2">
				<Mail size={15} strokeWidth={2.1} aria-hidden="true" class="shrink-0 text-accent" />
				<span class="truncate text-caption font-bold text-ink-1">{name}님에게 편지 쓰기</span>
				{#if compose.draftSaved}
					<span class="shrink-0 rounded-full bg-accent-soft px-2 py-0.5 text-micro font-semibold text-accent">
						임시 저장됨
					</span>
				{/if}
			</div>
			<Button
				variant="ghost"
				size="sm"
				class="-mr-2.5 shrink-0 gap-1.5 px-2.5 text-micro font-semibold text-ink-2 hover:text-ink-1"
				onclick={() => {
					expanded = !expanded;
				}}
			>
				{#if expanded}
					<Minimize2 size={13} strokeWidth={2} aria-hidden="true" />
					<span>기본 크기</span>
				{:else}
					<Maximize2 size={13} strokeWidth={2} aria-hidden="true" />
					<span>크게 쓰기</span>
				{/if}
			</Button>
		</div>

		<Label for={textareaId} class="sr-only">편지 내용</Label>
		<Textarea
			id={textareaId}
			lang={langAttr(language)}
			rows={expanded ? 10 : 4}
			value={compose.text}
			oninput={(e) => {
				compose.updateText(accountId, id, e.currentTarget.value);
			}}
			onkeydown={handleKeydown}
			disabled={compose.busy}
			placeholder="오늘은 어떤 하루를 보냈나요?"
			class="pp-letter-font resize-none rounded-panel border-hairline bg-tile/45 px-4 py-3 text-sm leading-relaxed [overflow-wrap:anywhere] focus-visible:bg-card {expanded
				? 'min-h-60 max-h-[45dvh]'
				: 'min-h-28 max-h-48'}"
		/>

		{#if compose.photos.length > 0}
			<div class="flex flex-wrap gap-2">
				{#each compose.photos as photo, i (photo.src)}
					<Button
						variant="unstyled"
						size="none"
						class="relative"
						aria-label={`${i + 1}번째 사진 삭제`}
						disabled={compose.busy}
						onclick={() => compose.removePhoto(photo.src)}
					>
						<Photo {photo} class="size-16 rounded-tile border border-hairline" alt="" />
						<X
							size={16}
							class="absolute top-1 right-1 rounded-full bg-card p-0.5 text-ink-1 shadow-toast"
							aria-hidden="true"
						/>
					</Button>
				{/each}
			</div>
		{/if}

		{#if compose.error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{compose.error}
			</p>
		{/if}

		<div class="flex flex-wrap items-center justify-between gap-3">
			<FileTrigger
				accept="image/*"
				multiple
				disabled={compose.busy || compose.photos.length >= COMPOSE_MAX_PHOTOS}
				variant="ghost"
				size="sm"
				class="-ml-2.5 px-2.5 text-caption font-semibold text-ink-2"
				onFiles={(files) => void compose.addFiles(files)}
			>
				<ImageIcon size={15} strokeWidth={2} aria-hidden="true" />
				<span>사진 첨부 ({compose.photos.length}/{COMPOSE_MAX_PHOTOS})</span>
			</FileTrigger>

			<div class="flex items-center gap-3">
				<span
					class="text-micro tnum {compose.count > COMPOSE_MAX_CHARS
						? 'font-bold text-error-ink'
						: 'text-ink-3'}"
				>
					{compose.count} / 2,000자
				</span>
				<span class="hidden text-micro text-ink-3 xl:inline">⌘/Ctrl + Enter</span>
				<Button
					class="min-h-10 rounded-tile px-5 text-sm disabled:bg-tile disabled:text-ink-3 disabled:opacity-100"
					disabled={!compose.canSend}
					onclick={() => void compose.send(accountId, id, name)}
				>
					<Send size={15} strokeWidth={2.2} aria-hidden="true" />
					<span>{compose.busy ? '처리 중…' : '편지 보내기'}</span>
				</Button>
			</div>
		</div>
	</div>
</section>
