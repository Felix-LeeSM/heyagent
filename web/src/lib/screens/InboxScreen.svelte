<script lang="ts">
import { ArrowUpRight, Clock3, Image as ImageIcon, Mail, MailOpen, Plane } from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { avatarPhoto, type Penpal } from '#lib/domain/mail.ts';
import TabHeader from '#lib/screens/TabHeader.svelte';
import type { DraftCardView, InboxCardView } from '#lib/state/mailbox.svelte.ts';

interface Props {
	error: string;
	unreadNotices: number;
	inboxCards: InboxCardView[];
	draftCards: DraftCardView[];
	onOpenAlerts: () => void;
	onOpenPool: () => void;
	onSelectPersona: (person: Penpal) => void;
	onSelectThread: (personaId: string) => void;
}

let {
	error,
	unreadNotices,
	inboxCards,
	draftCards,
	onOpenAlerts,
	onOpenPool,
	onSelectPersona,
	onSelectThread
}: Props = $props();
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<TabHeader title="우편함" {unreadNotices} {onOpenAlerts} />

	{#if inboxCards.length > 0 || draftCards.length > 0}
		<div class="flex shrink-0 items-center justify-between border-b border-hairline bg-card px-4 py-2">
			<span class="text-micro font-semibold text-ink-3 tnum">펜팔 {inboxCards.length}명</span>
		</div>
	{/if}

	<div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto px-3 pt-3 pb-4">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg p-3 text-sm text-error-ink">{error}</p>
		{/if}

		{#if !inboxCards.length && !draftCards.length && !error}
			<div class="my-auto py-4">
				<Card variant="bordered" class="gap-0 rounded-panel px-5 py-12 text-center shadow-xs">
					<span class="mx-auto mb-4 grid size-14 place-items-center rounded-full bg-accent-soft text-accent" aria-hidden="true">
						<Mail size={26} strokeWidth={1.9} />
					</span>
					<h2 class="text-lg font-bold text-ink-1">첫 편지를 보내 볼까요?</h2>
					<p class="mt-2 mb-6 text-sm leading-relaxed text-ink-2">
						나와 취향이 맞는 펜팔을 찾아보세요. 답장은 상대의 생활 리듬과 거리에 따라 몇 시간에서 며칠 뒤에 도착해요.
					</p>
					<Button class="min-h-12 w-full rounded-tile text-body font-semibold" onclick={onOpenPool}>
						<span>펜팔 찾기</span>
						<ArrowUpRight size={17} aria-hidden="true" />
					</Button>
				</Card>
			</div>
		{:else}
			<section class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3" aria-label="편지 목록">
				{#each draftCards as card (card.person.id)}
					<Button
						variant="unstyled"
						size="none"
						class="group grid w-full min-w-0 grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel border border-dashed border-accent/40 bg-card text-left shadow-xs transition-colors hover:bg-accent-soft"
						onclick={() => onSelectPersona(card.person)}
					>
						<span class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 px-4 py-3">
							<span class="grid min-w-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2.5">
								<Photo
									photo={avatarPhoto(card.person.id, '40px')}
									fallback={card.person.name}
									alt=""
									class="row-span-2 size-10 rounded-full"
								/>
								<span class="truncate text-base font-bold text-ink-1" title={card.person.name}>{card.person.name}</span>
								<span class="col-span-2 col-start-2 row-start-2 text-xs break-keep text-ink-2 [overflow-wrap:anywhere]">
									{card.cityTime || '펜팔'}
								</span>
								<Badge tone="accent" class="col-start-3 row-start-1 text-micro leading-none">작성 중</Badge>
							</span>
							<span class="pp-letter-font truncate text-body text-ink-2" title={card.draftPreview}>
								{card.draftPreview}
							</span>
						</span>
					</Button>
				{/each}
				{#each inboxCards as card (card.thread.personaId)}
					<Button
						variant="unstyled"
						size="none"
						class="group grid w-full min-w-0 grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel bg-card text-left shadow-xs transition-colors hover:bg-accent-soft"
						onclick={() => onSelectThread(card.thread.personaId)}
					>
						{#if card.isUnread}
							<span class="pp-airmail-edge [--info-ink:color-mix(in_srgb,var(--accent)_50%,transparent)]" aria-hidden="true"></span>
						{/if}
						<span class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2.5 px-4 py-3">
							<span class="grid min-w-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2.5">
								<Photo
									photo={avatarPhoto(card.thread.personaId, '40px')}
									fallback={card.thread.name}
									alt=""
									class="row-span-2 size-10 rounded-full"
								/>
								<span class="truncate text-base font-bold text-ink-1" title={card.thread.name}>{card.thread.name}</span>
								<span class="col-span-2 col-start-2 row-start-2 text-xs break-keep text-ink-2 [overflow-wrap:anywhere]">
									{card.cityTime || '펜팔'}
								</span>
								<span class="col-start-3 row-start-1 flex shrink-0 items-center gap-1 text-xs font-bold {card.isUnread ? 'text-accent' : card.isDelayed ? 'text-confirm-ink' : 'text-ink-2'}">
									{#if card.isUnread}
										<Mail size={15} aria-hidden="true" />
										<span>새 편지</span>
										<Badge tone="accent" class="bg-accent px-1.5 text-micro leading-none text-on-accent tnum">{card.thread.unread}</Badge>
									{:else if card.isDelayed}
										<Clock3 size={14} aria-hidden="true" />
										<span>조금 지연</span>
									{:else if card.isWaiting}
										<Clock3 size={14} aria-hidden="true" />
										<span>답장 대기</span>
									{:else}
										<MailOpen size={15} aria-hidden="true" />
										<span>읽음</span>
									{/if}
								</span>
							</span>
							<span class="flex min-w-0 items-center gap-1.5 text-body {card.isUnread ? 'text-ink-1' : 'text-ink-2'}">
								{#if card.thread.hasPhoto}
									<ImageIcon size={15} class="shrink-0" aria-hidden="true" />
								{/if}
								<span lang={card.previewLang} class="pp-letter-font truncate" title={card.thread.preview || '사진 편지'}>
									{card.thread.preview || '사진 편지'}
								</span>
							</span>
							<span class="flex min-w-0 flex-wrap items-center gap-2 text-micro text-ink-2 tnum">
								<span class="inline-flex shrink-0 items-center gap-2">
									<Plane size={12} class="shrink-0 rotate-45" aria-hidden="true" />
									{#if card.thread.distance}
										<span>{card.thread.distance.toLocaleString()}km</span>
									{/if}
								</span>
								<span class="pp-route-dots min-w-4 flex-1" aria-hidden="true"></span>
								{#if card.hasDraft}
									<Badge tone="accent" class="px-1.5 text-micro">초안 저장됨</Badge>
								{/if}
								<span class="min-w-0 [overflow-wrap:anywhere]">{card.arrivalText}</span>
							</span>
						</span>
					</Button>
				{/each}
			</section>
		{/if}
	</div>
</div>
