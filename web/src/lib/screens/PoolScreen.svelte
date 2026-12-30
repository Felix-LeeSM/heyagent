<script lang="ts">
import { LayoutGrid, List } from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import {
	avatarPhoto,
	filterPoolPeople,
	formatCountryCity,
	formatLocalTime,
	langAttr,
	type Penpal,
	POOL_PAGE_SIZE,
	paginateItems
} from '#lib/domain/mail.ts';
import TabHeader from '#lib/screens/TabHeader.svelte';

interface Props {
	people: Penpal[];
	activeChatIds: Set<string>;
	clockIso: string;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	onSelect: (person: Penpal) => void;
}

let {
	people,
	activeChatIds,
	clockIso,
	unreadNotices = 0,
	onOpenAlerts,
	onSelect
}: Props = $props();

let language = $state<'all' | 'ja' | 'en'>('all');
let layout = $state<'list' | 'grid'>('list');
let currentPage = $state(1);
let scrollEl = $state<HTMLDivElement>();

const filtered = $derived(filterPoolPeople(people, language));
const paged = $derived(paginateItems(filtered, currentPage, POOL_PAGE_SIZE));
const pageNumbers = $derived(Array.from({ length: paged.totalPages }, (_, i) => i + 1));

function goToPage(page: number): void {
	currentPage = page;
	if (scrollEl) {
		scrollEl.scrollTop = 0;
	}
}

const langOptions = [
	{ id: 'all', label: '전체' },
	{ id: 'ja', label: '일본어' },
	{ id: 'en', label: '영어' }
] as const;
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
	<TabHeader title="펜팔 찾기" {unreadNotices} {onOpenAlerts} />

	<div bind:this={scrollEl} class="min-h-0 flex-1 overflow-y-auto">
		<div class="border-b border-hairline bg-card px-3 py-2 lg:px-6">
			<div class="mx-auto flex w-full max-w-2xl flex-wrap items-center justify-between gap-2">
				<div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="언어 필터">
					{#each langOptions as option (option.id)}
						<Button
							variant="unstyled"
							size="none"
							class="min-h-9 rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {language === option.id
								? 'bg-day-active-bg text-day-active-fg'
								: 'bg-tile text-ink-2 hover:text-ink-1'}"
							aria-pressed={language === option.id}
							onclick={() => {
								language = option.id;
								goToPage(1);
							}}
						>
							{option.label}
						</Button>
					{/each}
				</div>

				<div class="flex shrink-0 items-center gap-1.5">
					<span class="text-micro font-semibold text-ink-3 tnum">{filtered.length}명</span>
					<div class="inline-flex shrink-0 rounded-full border border-hairline bg-tile/60 p-0.5" role="group" aria-label="목록 보기 방식">
						<Button
							variant="unstyled"
							size="none"
							class="inline-flex min-h-7 min-w-7 items-center justify-center rounded-full px-1.5 text-xs font-bold transition-colors {layout === 'list'
								? 'bg-day-active-bg text-day-active-fg'
								: 'text-ink-3 hover:text-ink-1'}"
							aria-label="리스트 보기"
							aria-pressed={layout === 'list'}
							onclick={() => {
								layout = 'list';
							}}
						>
							<List size={14} strokeWidth={2.2} aria-hidden="true" />
						</Button>
						<Button
							variant="unstyled"
							size="none"
							class="inline-flex min-h-7 min-w-7 items-center justify-center rounded-full px-1.5 text-xs font-bold transition-colors {layout === 'grid'
								? 'bg-day-active-bg text-day-active-fg'
								: 'text-ink-3 hover:text-ink-1'}"
							aria-label="2열 보기"
							aria-pressed={layout === 'grid'}
							onclick={() => {
								layout = 'grid';
							}}
						>
							<LayoutGrid size={14} strokeWidth={2.2} aria-hidden="true" />
						</Button>
					</div>
				</div>
			</div>
		</div>

		<div class="mx-auto w-full max-w-2xl px-3 pt-3 pb-4 lg:px-6 lg:py-5">
			{#if filtered.length === 0}
				<Card variant="bordered" class="mx-auto max-w-md px-4 py-10 text-center">
					<p class="text-sm font-bold text-ink-1">조건에 맞는 펜팔이 없어요.</p>
					<p class="text-caption text-ink-3">다른 언어를 선택해 보세요.</p>
					<Button
						variant="soft"
						size="mini"
						class="mx-auto mt-1"
						onclick={() => {
							language = 'all';
							goToPage(1);
						}}
					>
						전체 보기
					</Button>
				</Card>
			{:else if layout === 'list'}
				<div class="flex flex-col gap-2.5">
					{#each paged.items as person (person.id)}
						{@const isActive = activeChatIds.has(person.id)}
						{@const time = formatLocalTime(person.zone, clockIso)}
						{@const location = formatCountryCity(person.country, person.city)}
						{@const interests = person.interests ?? []}
						<Button
							variant="unstyled"
							size="none"
							class="flex w-full min-w-0 shrink-0 items-start gap-3 rounded-panel border border-hairline bg-card p-3.5 text-left transition-colors hover:bg-tile"
							onclick={() => onSelect(person)}
						>
							<Photo
								photo={avatarPhoto(person.id, '64px')}
								fallback={person.name}
								alt=""
								class="size-16 shrink-0 rounded-panel border border-hairline"
							/>
							<div class="grid min-w-0 flex-1 gap-1.5">
								<div class="flex min-w-0 flex-wrap items-center justify-between gap-x-2 gap-y-0.5">
									<div class="flex min-w-0 flex-wrap items-center gap-1.5">
										<span class="min-w-0 text-body font-bold text-ink-1 [overflow-wrap:anywhere]">{person.name}</span>
										{#if isActive}
											<Badge tone="accent" class="text-micro">편지 중</Badge>
										{/if}
									</div>
									<span class="shrink-0 text-micro text-ink-3 tnum">
										{location}{time ? ` · ${time}` : ''}
									</span>
								</div>

								{#if person.quote}
									<p
										lang={langAttr(person.language)}
										class="pp-letter-font line-clamp-2 text-caption leading-snug text-ink-2 [overflow-wrap:anywhere]"
									>
										{person.quote}
									</p>
								{/if}

								{#if interests.length > 0}
									<div class="flex flex-wrap items-center gap-1">
										{#each interests.slice(0, 3) as interest (interest)}
											<Badge tone="neutral" class="px-2 text-micro font-medium text-ink-2">
												{interest}
											</Badge>
										{/each}
									</div>
								{/if}
							</div>
						</Button>
					{/each}
				</div>
			{:else}
				<div class="grid grid-cols-2 gap-2.5 lg:gap-3">
					{#each paged.items as person (person.id)}
						{@const isActive = activeChatIds.has(person.id)}
						{@const time = formatLocalTime(person.zone, clockIso)}
						{@const location = formatCountryCity(person.country, person.city)}
						{@const interests = person.interests ?? []}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-w-0 flex-col gap-0 overflow-hidden rounded-panel border border-hairline bg-card p-0 text-left transition-opacity hover:opacity-92"
							onclick={() => onSelect(person)}
						>
							<div class="relative w-full">
								<Photo
									photo={avatarPhoto(person.id, '180px')}
									fallback={person.name}
									alt=""
									class="aspect-square w-full"
								/>
								{#if isActive}
									<Badge tone="accent" class="absolute bottom-2 left-2 text-micro">
										편지 중
									</Badge>
								{/if}
							</div>
							<div class="grid min-w-0 flex-1 content-start gap-1 p-2.5">
								<div class="flex min-w-0 items-center justify-between gap-1">
									<span class="truncate text-sm font-bold text-ink-1" title={person.name}>{person.name}</span>
									{#if time}
										<span class="shrink-0 text-micro text-ink-3 tnum">{time}</span>
									{/if}
								</div>
								<p class="truncate text-micro text-ink-3 tnum" title={`${location}${person.distance ? ` · ${person.distance.toLocaleString()}km` : ''}`}>
									{location}{person.distance ? ` · ${person.distance.toLocaleString()}km` : ''}
								</p>
								{#if interests.length > 0}
									<div class="flex flex-wrap items-center gap-1 pt-0.5">
										{#each interests.slice(0, 2) as interest (interest)}
											<Badge tone="neutral" class="px-1.5 text-micro font-medium text-ink-2">
												{interest}
											</Badge>
										{/each}
									</div>
								{/if}
							</div>
						</Button>
					{/each}
				</div>
			{/if}

			{#if paged.totalPages > 1}
				<nav aria-label="펜팔 목록 페이지" class="mt-4 flex flex-wrap items-center justify-center gap-1.5">
					<Button
						variant="secondary"
						class="min-h-11 rounded-tile border border-hairline px-3 text-xs font-bold"
						disabled={paged.page <= 1}
						onclick={() => goToPage(paged.page - 1)}
					>
						이전
					</Button>
					{#each pageNumbers as num (num)}
						<Button
							variant={paged.page === num ? 'default' : 'secondary'}
							class="min-h-11 min-w-11 rounded-tile px-3 text-xs font-bold tnum {paged.page === num ? '' : 'border border-hairline'}"
							aria-current={paged.page === num ? 'page' : undefined}
							onclick={() => goToPage(num)}
						>
							{num}
						</Button>
					{/each}
					<Button
						variant="secondary"
						class="min-h-11 rounded-tile border border-hairline px-3 text-xs font-bold"
						disabled={paged.page >= paged.totalPages}
						onclick={() => goToPage(paged.page + 1)}
					>
						다음
					</Button>
				</nav>
			{/if}
		</div>
	</div>
</div>
