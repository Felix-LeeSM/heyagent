<script lang="ts">
import {
	ArrowLeft,
	Globe2,
	LayoutDashboard,
	LogOut,
	RefreshCw,
	ShieldCheck,
	UserRound
} from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';

interface Props {
	active: 'dashboard' | 'world' | 'persona';
	title: string;
	busy?: boolean;
	onReload?: () => void;
	onLogout: () => void;
}

let { active, title, busy = false, onReload, onLogout }: Props = $props();
</script>

<header class="sticky top-0 z-20 border-b border-hairline bg-card/95 backdrop-blur-xs">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-2.5 sm:px-6">
		<div class="flex min-w-0 flex-wrap items-center gap-2.5">
			<Button href="/inbox" variant="ghost" size="sm" class="min-h-9 cursor-pointer rounded-tile text-ink-2 hover:bg-tile hover:text-ink-1">
				<ArrowLeft size={15} strokeWidth={2.2} aria-hidden="true" />
				<span>우편함으로</span>
			</Button>
			<div class="flex min-w-0 items-center gap-2">
				<h1 class="truncate text-lg font-bold tracking-tight text-ink-1" {title}>{title}</h1>
				<Badge tone="neutral" class="px-2 text-micro">
					<ShieldCheck size={12} strokeWidth={2.2} aria-hidden="true" />
					<span>운영자 전용</span>
				</Badge>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<nav aria-label="운영 화면 이동" class="inline-flex flex-wrap items-center gap-0.5 rounded-tile bg-tile p-1">
				<Button
					href="/admin"
					variant="unstyled"
					size="none"
					aria-current={active === 'dashboard' ? 'page' : undefined}
					class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-lg px-3 text-caption font-semibold transition-colors {active === 'dashboard'
						? 'bg-card text-ink-1 shadow-xs'
						: 'text-ink-2 hover:text-ink-1'}"
				>
					<LayoutDashboard size={14} strokeWidth={2} aria-hidden="true" />
					<span>운영 대시보드</span>
				</Button>
				<Button
					href="/admin/world"
					variant="unstyled"
					size="none"
					aria-current={active === 'world' ? 'page' : undefined}
					class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-lg px-3 text-caption font-semibold transition-colors {active === 'world'
						? 'bg-card text-ink-1 shadow-xs'
						: 'text-ink-2 hover:text-ink-1'}"
				>
					<Globe2 size={14} strokeWidth={2} aria-hidden="true" />
					<span>펜팔들의 하루</span>
				</Button>
				<Button
					href="/admin/persona"
					variant="unstyled"
					size="none"
					aria-current={active === 'persona' ? 'page' : undefined}
					class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-lg px-3 text-caption font-semibold transition-colors {active === 'persona'
						? 'bg-card text-ink-1 shadow-xs'
						: 'text-ink-2 hover:text-ink-1'}"
				>
					<UserRound size={14} strokeWidth={2} aria-hidden="true" />
					<span>페르소나 설정</span>
				</Button>
			</nav>
			<div class="flex items-center gap-1.5">
				{#if onReload}
					<Button variant="outline" size="sm" disabled={busy} aria-label="새로고침" class="min-h-9 cursor-pointer rounded-tile text-ink-2 hover:bg-tile" onclick={onReload}>
						<RefreshCw size={14} strokeWidth={2} aria-hidden="true" />
						<span>새로고침</span>
					</Button>
				{/if}
				<Button variant="outline" size="sm" class="min-h-9 cursor-pointer rounded-tile text-confirm-ink hover:bg-confirm-bg" onclick={onLogout}>
					<LogOut size={14} strokeWidth={2} aria-hidden="true" />
					<span>로그아웃</span>
				</Button>
			</div>
		</div>
	</div>
</header>
