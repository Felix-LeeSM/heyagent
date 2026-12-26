<script lang="ts">
import { onMount } from 'svelte';
import { fly } from 'svelte/transition';
import ToastLayer from '#lib/components/ui/ToastLayer.svelte';
import WorldView from '#lib/components/WorldView.svelte';
import { clearStoredDrafts } from '#lib/drafts.ts';
import type { Account } from '#lib/session.ts';
import { api } from '#lib/session.ts';
import { motionDuration } from '#lib/ui/motion.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

let account = $state<Account>();
let ready = $state(false);
let error = $state('');

async function loadSession(): Promise<void> {
	try {
		account = await api<Account>('session');
	} catch {
		account = undefined;
	} finally {
		ready = true;
	}
}

async function logout(): Promise<void> {
	try {
		await api('auth/logout', 'POST');
		clearStoredDrafts(account?.id);
		location.replace('/');
	} catch {
		error = '로그아웃을 완료하지 못했어요.';
	}
}

onMount(() => {
	void loadSession();
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1" data-tone="T1">
	{#if toast.text}
		<ToastLayer raiseKey={toast.seq}>
			<div class="flex justify-center px-4 pt-[calc(12px+env(safe-area-inset-top))]">
				<div
					role="status"
					aria-live="polite"
					class="pointer-events-auto rounded-full bg-toast-card-bg px-4 py-2 text-caption font-semibold text-toast-card-ink shadow-toast"
					in:fly={{ y: -12, duration: motionDuration(180), opacity: 0 }}
					out:fly={{ y: -12, duration: motionDuration(150), opacity: 0 }}
				>
					{toast.text}
				</div>
			</div>
		</ToastLayer>
	{/if}

	{#if !ready}
		<p class="py-20 text-center text-caption text-ink-3">확인하는 중…</p>
	{:else if account?.admin}
		{#if error}
			<p role="alert" class="mx-auto mt-4 max-w-6xl rounded-tile bg-error-bg px-4 py-2 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}
		<WorldView
			onBack={() => location.assign('/')}
			onNavigate={(view) => location.assign(view === 'world' ? '/admin/world' : '/admin')}
			onLogout={logout}
		/>
	{:else}
		<main class="mx-auto grid max-w-md gap-4 px-4 py-20 text-center">
			<h1 class="text-xl font-bold text-ink-1">운영자 전용 화면이에요</h1>
			<p class="text-sm text-ink-2">관리자 계정으로 로그인한 뒤 다시 열어 주세요.</p>
			<a
				href="/"
				class="mx-auto inline-flex min-h-11 items-center justify-center rounded-tile bg-accent px-5 text-sm font-bold text-on-accent hover:bg-accent-hover"
			>
				홈으로 돌아가기
			</a>
		</main>
	{/if}
</div>
