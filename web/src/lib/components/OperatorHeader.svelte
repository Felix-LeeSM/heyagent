<script lang="ts">
import { ArrowLeft, Globe2, LayoutDashboard, LogOut, RefreshCw, ShieldCheck } from '@lucide/svelte';

interface Props {
	active: 'dashboard' | 'world';
	title: string;
	busy?: boolean;
	onBack: () => void;
	onNavigate: (view: 'dashboard' | 'world') => void;
	onReload?: () => void;
	onLogout: () => void;
}

let { active, title, busy = false, onBack, onNavigate, onReload, onLogout }: Props = $props();
</script>

<header class="border-b border-hairline bg-card">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-2 px-4 py-3 sm:px-6">
		<div class="flex min-w-0 flex-wrap items-center gap-2">
			<button
				type="button"
				class="inline-flex min-h-10 shrink-0 cursor-pointer items-center gap-1 rounded-tile border border-hairline bg-tile px-3 text-caption font-bold text-ink-1 transition-colors hover:bg-hairline"
				onclick={onBack}
			>
				<ArrowLeft size={15} strokeWidth={2.2} aria-hidden="true" />
				<span>우편함으로</span>
			</button>
			<div class="flex min-w-0 items-center gap-2">
				<h1 class="truncate text-lg font-bold tracking-tight text-ink-1" {title}>{title}</h1>
				<span class="inline-flex shrink-0 items-center gap-1 rounded-full bg-tile px-2.5 py-0.5 text-micro font-bold text-ink-2">
					<ShieldCheck size={12} strokeWidth={2.2} aria-hidden="true" />
					<span>운영자 전용</span>
				</span>
			</div>
		</div>

		<nav aria-label="운영 화면 이동" class="flex flex-wrap items-center gap-1.5">
			<button
				type="button"
				aria-current={active === 'dashboard' ? 'page' : undefined}
				class="inline-flex min-h-10 shrink-0 cursor-pointer items-center gap-1.5 rounded-tile px-3 text-caption font-bold transition-colors {active === 'dashboard'
					? 'bg-accent text-on-accent'
					: 'border border-hairline bg-card text-ink-2 hover:bg-tile hover:text-ink-1'}"
				onclick={() => onNavigate('dashboard')}
			>
				<LayoutDashboard size={15} strokeWidth={2} aria-hidden="true" />
				<span>운영 대시보드</span>
			</button>
			<button
				type="button"
				aria-current={active === 'world' ? 'page' : undefined}
				class="inline-flex min-h-10 shrink-0 cursor-pointer items-center gap-1.5 rounded-tile px-3 text-caption font-bold transition-colors {active === 'world'
					? 'bg-accent text-on-accent'
					: 'border border-hairline bg-card text-ink-2 hover:bg-tile hover:text-ink-1'}"
				onclick={() => onNavigate('world')}
			>
				<Globe2 size={15} strokeWidth={2} aria-hidden="true" />
				<span>펜팔들의 하루</span>
			</button>
			{#if onReload}
				<button
					type="button"
					disabled={busy}
					class="inline-flex min-h-10 shrink-0 cursor-pointer items-center gap-1 rounded-tile border border-hairline bg-card px-3 text-caption font-bold text-ink-2 transition-colors hover:bg-tile hover:text-ink-1 disabled:opacity-50"
					onclick={onReload}
				>
					<RefreshCw size={14} strokeWidth={2} aria-hidden="true" />
					<span>새로고침</span>
				</button>
			{/if}
			<button
				type="button"
				class="inline-flex min-h-10 shrink-0 cursor-pointer items-center gap-1 rounded-tile border border-hairline bg-card px-3 text-caption font-bold text-confirm-ink transition-colors hover:bg-confirm-bg"
				onclick={onLogout}
			>
				<LogOut size={14} strokeWidth={2} aria-hidden="true" />
				<span>로그아웃</span>
			</button>
		</nav>
	</div>
</header>
