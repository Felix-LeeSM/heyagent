<script lang="ts">
import { BellOff, CheckCheck, ChevronLeft, Clock, Mail } from '@lucide/svelte';
import { onMount } from 'svelte';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

type AlertItem = {
	id: string;
	read: boolean;
	kind: string;
	persona: string | null;
	created: string;
};

interface Props {
	personaNames?: Record<string, string>;
	onBack: () => void;
	onOpenThread?: (personaId: string) => void;
	onChange?: (unread: number) => void;
}

let { personaNames = {}, onBack, onOpenThread, onChange }: Props = $props();

let items = $state<AlertItem[]>([]);
let unreadCount = $state(0);
let filter = $state<'all' | 'unread'>('all');
let busy = $state(false);
let loading = $state(true);
let error = $state('');

const visibleItems = $derived(filter === 'unread' ? items.filter((item) => !item.read) : items);

function formatDate(iso: string): string {
	return new Intl.DateTimeFormat('ko-KR', {
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit'
	}).format(new Date(iso));
}

async function load(): Promise<void> {
	error = '';
	try {
		const res = await api<{ items: AlertItem[]; unread: number }>('notifications');
		items = res.items ?? [];
		unreadCount = res.unread ?? 0;
		onChange?.(unreadCount);
	} catch {
		error = '알림을 불러오지 못했어요.';
	} finally {
		loading = false;
	}
}

onMount(() => {
	void load();
});

async function selectItem(item: AlertItem): Promise<void> {
	if (busy) {
		return;
	}
	if (!item.read) {
		busy = true;
		try {
			await api(`notifications/${encodeURIComponent(item.id)}`, 'PUT');
			await load();
		} catch {
			error = '읽음 표시를 하지 못했어요.';
		} finally {
			busy = false;
		}
	}
	if (item.persona && onOpenThread) {
		onOpenThread(item.persona);
	}
}

async function markAllRead(): Promise<void> {
	if (busy || unreadCount === 0) {
		return;
	}
	busy = true;
	error = '';
	try {
		await api('notifications/read-all', 'PUT');
		await load();
		toast.show('모든 알림을 읽음으로 표시했어요');
	} catch {
		error = '모두 읽음 처리를 완료하지 못했어요.';
	} finally {
		busy = false;
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
	<header class="flex min-h-13 shrink-0 items-center justify-between gap-2 border-b border-hairline bg-card px-2 py-1.5">
		<div class="flex min-w-0 items-center gap-1">
			<button
				type="button"
				class="icon-btn shrink-0"
				aria-label="이전 화면으로"
				onclick={onBack}
			>
				<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
			</button>
			<h1 class="truncate text-body font-bold text-ink-1">알림</h1>
		</div>
		<span class="mr-2 shrink-0 text-micro font-semibold text-ink-3 tnum">
			{unreadCount > 0 ? `읽지 않음 ${unreadCount}건` : `전체 ${items.length}건`}
		</span>
	</header>

	<div class="min-h-0 flex-1 overflow-y-auto">
		<div class="flex items-center gap-1.5 border-b border-hairline bg-card px-3 py-2" role="group" aria-label="알림 필터">
			<button
				type="button"
				class="min-h-8 cursor-pointer rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {filter === 'all'
					? 'bg-day-active-bg text-day-active-fg'
					: 'bg-tile text-ink-2 hover:text-ink-1'}"
				aria-pressed={filter === 'all'}
				onclick={() => {
					filter = 'all';
				}}
			>
				전체 <span class="tnum">{items.length}</span>
			</button>
			<button
				type="button"
				class="min-h-8 cursor-pointer rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {filter === 'unread'
					? 'bg-day-active-bg text-day-active-fg'
					: 'bg-tile text-ink-2 hover:text-ink-1'}"
				aria-pressed={filter === 'unread'}
				onclick={() => {
					filter = 'unread';
				}}
			>
				읽지 않음 <span class="tnum">{unreadCount}</span>
			</button>
		</div>

		<div class="grid grid-cols-[minmax(0,1fr)] content-start gap-2 px-3 pt-3 pb-4">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption text-error-ink">{error}</p>
		{/if}
		{#if loading}
			<p class="py-10 text-center text-caption text-ink-3">불러오는 중…</p>
		{:else if !error && visibleItems.length === 0}
			<div class="flex flex-col items-center rounded-panel border border-hairline bg-card px-4 py-12 text-center">
				<BellOff size={24} strokeWidth={1.8} class="text-ink-3" aria-hidden="true" />
				<p class="mt-2 text-sm font-bold text-ink-1">
					{filter === 'unread' ? '읽지 않은 알림이 없어요' : '아직 알림이 없어요'}
				</p>
				<p class="mt-1 text-caption text-ink-3">
					새 답장이 도착하거나 조금 늦어지면 여기에 모아 둘게요.
				</p>
			</div>
		{:else}
			{#each visibleItems as item (item.id)}
				{@const delivered = item.kind === 'delivered'}
				<button
					type="button"
					class="flex w-full min-w-0 cursor-pointer items-start gap-3 rounded-panel border p-3.5 text-left transition-colors {item.read
						? 'border-hairline bg-card hover:bg-tile'
						: 'border-accent/25 bg-card hover:bg-tile/70'}"
					disabled={busy}
					onclick={() => selectItem(item)}
				>
					<span
						class="relative flex size-9 shrink-0 items-center justify-center rounded-full {delivered
							? 'bg-ok-bg text-ok-ink'
							: 'bg-info-bg text-info-ink'}"
						aria-hidden="true"
					>
						{#if delivered}
							<Mail size={16} strokeWidth={2.1} aria-hidden="true" />
						{:else}
							<Clock size={16} strokeWidth={2.1} aria-hidden="true" />
						{/if}
						{#if !item.read}
							<span class="absolute -top-0.5 -right-0.5 size-2.5 rounded-full border-2 border-card bg-accent"></span>
						{/if}
					</span>
					<div class="grid min-w-0 flex-1 gap-0.5">
						<div class="flex min-w-0 items-start justify-between gap-2">
							<p class="min-w-0 text-caption leading-snug text-ink-1 [overflow-wrap:anywhere] {item.read ? 'font-semibold' : 'font-bold'}">
								{item.persona ? `${personaNames[item.persona] ?? item.persona}님의 ` : ''}{delivered ? '답장이 도착했어요' : '답장이 평소보다 조금 늦어지고 있어요'}
							</p>
							<span class="shrink-0 text-micro text-ink-3 tnum">{formatDate(item.created)}</span>
						</div>
						<p class="text-caption text-ink-2">
							{item.read ? '읽음' : '새 알림'}
						</p>
					</div>
				</button>
			{/each}
		{/if}
		</div>
	</div>

	<div
		role="group"
		aria-label="알림 하단 작업"
		class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		<button
			type="button"
			class="inline-flex min-h-11 w-full cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-4 text-sm font-bold whitespace-nowrap text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:bg-tile disabled:text-ink-3"
			disabled={busy || unreadCount === 0}
			onclick={markAllRead}
		>
			<CheckCheck size={15} strokeWidth={2.2} aria-hidden="true" />
			<span>모두 읽음</span>
		</button>
	</div>
</div>
