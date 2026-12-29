<script lang="ts">
import { Image as ImageIcon, Send, X } from '@lucide/svelte';
import { onDestroy } from 'svelte';
import { Button } from '#lib/components/ui/button/index.ts';
import { FileTrigger } from '#lib/components/ui/file-trigger/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { BottomSheet } from '#lib/components/ui/sheet/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import { langAttr } from '#lib/domain/mail.ts';
import {
	COMPOSE_MAX_CHARS,
	COMPOSE_MAX_PHOTOS,
	createComposeState
} from '#lib/state/compose.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	open: boolean;
	id: string;
	name: string;
	accountId?: number;
	subtitle?: string;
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
	loadDraft,
	saveDraft,
	resizeImage,
	sendLetter,
	onClose,
	onSent,
	onDraftChange
}: Props = $props();

const textareaId = $props.id();

const compose = createComposeState({
	loadDraft: (acc, persona) => loadDraft(acc, persona),
	saveDraft: (acc, persona, text) => saveDraft(acc, persona, text),
	resizeImage: (file) => resizeImage(file),
	sendLetter: (acc, persona, text, blobs) => sendLetter(acc, persona, text, blobs),
	notify: (message) => toast.show(message),
	onDraftChange: (saved) => onDraftChange?.(saved),
	onAfterSend: () => onClose(),
	onSent: () => onSent()
});

$effect(() => {
	compose.syncTarget(accountId, id);
});

onDestroy(() => {
	compose.dispose();
});

function handleClose(): void {
	if (compose.busy) {
		return;
	}
	compose.clearError();
	onClose();
}
</script>

<BottomSheet
	{open}
	busy={compose.busy}
	title={`${name}님에게 편지 쓰기`}
	{subtitle}
	closeLabel="편지 쓰기 닫기"
	onClose={handleClose}
>
	<div class="grid gap-1.5">
		<Label for={textareaId} class="sr-only">편지 내용</Label>
		<Textarea
			id={textareaId}
			lang={langAttr(language)}
			rows={6}
			value={compose.text}
			oninput={(e) => {
				compose.updateText(accountId, id, e.currentTarget.value);
			}}
			disabled={compose.busy}
			placeholder="오늘은 어떤 하루를 보냈나요?"
			class="pp-letter-font resize-none rounded-panel border-hairline bg-tile/55 px-3.5 py-3 text-sm leading-relaxed [overflow-wrap:anywhere]"
		/>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<FileTrigger
				accept="image/*"
				multiple
				disabled={compose.busy || compose.photos.length >= COMPOSE_MAX_PHOTOS}
				variant="ghost"
				size="sm"
				class="px-2.5 text-caption font-semibold text-ink-2"
				onFiles={(files) => void compose.addFiles(files)}
			>
				<ImageIcon size={15} strokeWidth={2} aria-hidden="true" />
				<span>사진 첨부 ({compose.photos.length}/{COMPOSE_MAX_PHOTOS})</span>
			</FileTrigger>
			<div class="flex flex-wrap items-center gap-2 text-micro tnum">
				{#if compose.draftSaved}
					<span class="font-semibold text-accent">임시 저장됨</span>
				{/if}
				<span class={compose.count > COMPOSE_MAX_CHARS ? 'font-bold text-error-ink' : 'text-ink-3'}>
					{compose.count} / 2,000자
				</span>
			</div>
		</div>
	</div>

	{#if compose.photos.length > 0}
		<div class="flex flex-wrap gap-2.5">
			{#each compose.photos as photo, i (photo.src)}
				<Button
					variant="unstyled"
					size="none"
					class="relative"
					aria-label={`${i + 1}번째 사진 삭제`}
					disabled={compose.busy}
					onclick={() => compose.removePhoto(photo.src)}
				>
					<Photo {photo} class="size-20 rounded-tile border border-hairline" alt="" />
					<X
						size={18}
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

	{#snippet actions()}
		<Button
			variant="secondary"
			class="min-h-11 rounded-tile border border-hairline px-4 text-sm text-ink-1 hover:bg-hairline"
			disabled={compose.busy}
			onclick={handleClose}
		>
			닫기
		</Button>
		<Button
			class="min-h-11 min-w-0 flex-1 rounded-tile text-sm disabled:bg-tile disabled:text-ink-3 disabled:opacity-100"
			disabled={!compose.canSend}
			onclick={() => void compose.send(accountId, id, name)}
		>
			<Send size={15} strokeWidth={2.2} aria-hidden="true" />
			<span>{compose.busy ? '처리 중…' : '편지 보내기'}</span>
		</Button>
	{/snippet}
</BottomSheet>
