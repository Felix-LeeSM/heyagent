<script lang="ts">
import { Bell, Bookmark, Compass, Mail, ShieldCheck, UserRound } from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { PRIMARY_TABS } from '#lib/domain/routes.ts';

const icons = {
	'/inbox': Mail,
	'/pool': Compass,
	'/notes': Bookmark,
	'/profile': UserRound
} as const;

interface Props {
	activeTab: string | null;
	activePath: string;
	unreadThreads?: number;
	unreadNotices?: number;
	admin?: boolean;
}

let {
	activeTab,
	activePath,
	unreadThreads = 0,
	unreadNotices = 0,
	admin = false
}: Props = $props();

const isNotifications = $derived(activePath === '/notifications');
</script>

<aside
	class="hidden w-60 shrink-0 flex-col border-r border-hairline bg-card select-none lg:flex"
	aria-label="데스크톱 내비게이션"
>
	<div class="border-b border-hairline px-5 py-4">
		<a
			href="/inbox"
			class="pp-serif block text-lg font-bold tracking-wide text-ink-1 transition-colors hover:text-accent"
		>
			heyagent
		</a>
		<p class="mt-0.5 text-micro text-ink-3">천천히 주고받는 AI 펜팔</p>
	</div>

	<nav aria-label="사이드 메뉴" class="flex flex-1 flex-col gap-1 p-3">
		{#each PRIMARY_TABS as item (item.path)}
			{@const isActive = item.label === activeTab}
			{@const Icon = icons[item.path]}
			<Button
				href={item.path}
				variant="unstyled"
				size="none"
				aria-current={isActive ? 'page' : undefined}
				class="flex min-h-11 w-full items-center justify-between gap-2.5 rounded-tile px-3 text-sm font-semibold transition-colors {isActive
					? 'bg-accent-soft text-accent'
					: 'text-ink-2 hover:bg-tile hover:text-ink-1'}"
			>
				<span class="flex min-w-0 items-center gap-2.5">
					<Icon size={18} strokeWidth={isActive ? 2.2 : 1.9} aria-hidden="true" class="shrink-0" />
					<span class="truncate">{item.label}</span>
				</span>
				{#if item.label === '우편함' && unreadThreads > 0}
					<Badge tone="accent" class="bg-accent px-1.5 text-micro leading-none text-on-accent tnum">
						{unreadThreads}
					</Badge>
				{/if}
			</Button>
		{/each}
	</nav>

	<div class="grid gap-1 border-t border-hairline p-3">
		<Button
			href="/notifications"
			variant="unstyled"
			size="none"
			aria-current={isNotifications ? 'page' : undefined}
			class="flex min-h-10 w-full items-center justify-between gap-2.5 rounded-tile px-3 text-caption font-semibold transition-colors {isNotifications
				? 'bg-accent-soft text-accent'
				: 'text-ink-2 hover:bg-tile hover:text-ink-1'}"
		>
			<span class="flex min-w-0 items-center gap-2.5">
				<Bell size={17} strokeWidth={isNotifications ? 2.2 : 1.9} aria-hidden="true" class="shrink-0" />
				<span class="truncate">알림</span>
			</span>
			{#if unreadNotices > 0}
				<Badge tone="accent" class="bg-accent px-1.5 text-micro leading-none text-on-accent tnum">
					{unreadNotices}
				</Badge>
			{/if}
		</Button>

		{#if admin}
			<Button
				href="/admin"
				variant="unstyled"
				size="none"
				class="flex min-h-10 w-full items-center gap-2.5 rounded-tile px-3 text-caption font-semibold text-ink-2 transition-colors hover:bg-tile hover:text-ink-1"
			>
				<ShieldCheck size={17} strokeWidth={1.9} aria-hidden="true" class="shrink-0" />
				<span class="truncate">운영 대시보드</span>
			</Button>
		{/if}
	</div>
</aside>
