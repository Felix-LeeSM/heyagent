<script lang="ts">
import { onMount } from 'svelte';
import { MediaQuery } from 'svelte/reactivity';
import LoadingState from '#lib/components/ui/LoadingState.svelte';
import ToastHost from '#lib/components/ui/ToastHost.svelte';
import {
	isPublicAppPath,
	resolveAppRedirect,
	tabDirection,
	tabForPath,
	threadPath
} from '#lib/domain/routes.ts';
import { apiClient } from '#lib/platform/apiClient.ts';
import { passkey } from '#lib/platform/passkey.ts';
import BottomNav from '#lib/screens/BottomNav.svelte';
import DesktopSidebar from '#lib/screens/DesktopSidebar.svelte';
import InboxScreen from '#lib/screens/InboxScreen.svelte';
import { createMailboxState } from '#lib/state/mailbox.svelte.ts';
import { prefersReducedMotion } from '#lib/ui/motion.ts';
import { toast } from '#lib/ui/toast.svelte.ts';
import { afterNavigate, goto } from '$app/navigation';
import { page } from '$app/state';
import type { LayoutProps } from './$types';
import { setAppContext } from './context.ts';

let { children }: LayoutProps = $props();

const mail = createMailboxState({
	client: apiClient,
	passkey: (code) => passkey(code, apiClient.auth),
	nowIso: () => new Date().toISOString(),
	takeInvite: () => window.takeInvite?.() ?? '',
	isFileProtocol: () => location.protocol === 'file:',
	notify: (message) => toast.show(message)
});

let screenArea = $state<HTMLDivElement>();
let previousTabPath = $state<string | null>(null);
let lastInAppPath: string | null = null;

function goBackOr(fallback: string): void {
	if (lastInAppPath && lastInAppPath !== page.url.pathname) {
		history.back();
		return;
	}
	void goto(fallback);
}

setAppContext({ mail, goBackOr });

const desktop = new MediaQuery('(min-width: 1024px)', false);
const activeTab = $derived(tabForPath(page.url.pathname));
const isThreadRoute = $derived(page.url.pathname.startsWith('/threads/'));
const isPoolDetailRoute = $derived(page.url.pathname.startsWith('/pool/'));
const activeThreadId = $derived(isThreadRoute ? (page.params.personaId ?? '') : '');
const sidebarActiveTab = $derived(
	isThreadRoute ? '우편함' : isPoolDetailRoute ? '펜팔 찾기' : activeTab
);
const showDesktopSidebar = $derived(Boolean(mail.account && !isPublicAppPath(page.url.pathname)));
const redirectTarget = $derived(
	resolveAppRedirect({
		pathname: page.url.pathname,
		ready: mail.ready,
		authenticated: Boolean(mail.account),
		hasInviteCode: Boolean(mail.code)
	})
);
const showBottomNav = $derived(
	Boolean(mail.account && activeTab !== null && !(activeTab === '내 프로필' && mail.editingProfile))
);

afterNavigate(({ from, to }) => {
	const fromPath = from?.url.pathname ?? null;
	const toPath = to?.url.pathname ?? null;
	if (fromPath && fromPath !== toPath) {
		lastInAppPath = fromPath;
	}
	if (fromPath === '/profile' && toPath !== '/profile') {
		mail.editingProfile = false;
	}
	if (
		mail.account &&
		!mail.pending &&
		!mail.loading &&
		fromPath &&
		fromPath !== '/' &&
		toPath &&
		tabForPath(toPath) !== null
	) {
		mail.refreshDrafts();
		void mail.load();
	}
});

$effect(() => {
	if (redirectTarget) {
		void goto(redirectTarget, { replaceState: true });
	}
});

$effect(() => {
	const nextPath = showBottomNav ? page.url.pathname : null;
	const prevPath = previousTabPath;
	previousTabPath = nextPath;
	const direction = tabDirection(prevPath, nextPath);
	if (direction === 0 || desktop.current || !screenArea || prefersReducedMotion()) {
		return;
	}
	const animation = screenArea.animate(
		[
			{ transform: `translateX(${direction * 22}px)`, opacity: 0.45 },
			{ transform: 'translateX(0)', opacity: 1 }
		],
		{ duration: 245, easing: 'cubic-bezier(0.215, 0.61, 0.355, 1)' }
	);
	return () => animation.cancel();
});

onMount(() => {
	void mail.init();
});
</script>

<div class="desk-stage bg-canvas [overflow-wrap:anywhere] [word-break:keep-all]" data-tone="T1">
	<div class="phone-frame" data-modal-frame>
		<div class="app-shell" data-modal-area>
			<ToastHost text={toast.text} seq={toast.seq} raiseKey={toast.seq} />

			<div class="flex min-h-0 flex-1 flex-col overflow-hidden lg:flex-row">
				{#if desktop.current && showDesktopSidebar}
					<DesktopSidebar
						activeTab={sidebarActiveTab}
						activePath={page.url.pathname}
						unreadThreads={mail.unreadThreads}
						unreadNotices={mail.unreadNotices}
						admin={mail.account?.admin}
					/>
				{/if}

				{#if desktop.current && mail.account && isThreadRoute}
					<aside
						aria-label="우편함 목록"
						class="flex min-h-0 w-80 shrink-0 flex-col overflow-hidden border-r border-hairline bg-canvas xl:w-96"
					>
						<InboxScreen
							error={mail.error}
							unreadNotices={mail.unreadNotices}
							inboxCards={mail.inboxCards}
							draftCards={mail.draftCards}
							activePersonaId={activeThreadId}
							compactDesktop
							onOpenAlerts={() => void goto('/notifications')}
							onOpenPool={() => void goto('/pool')}
							onSelectPersona={(person) => void goto(threadPath(person.id))}
							onSelectThread={(personaId) => void goto(threadPath(personaId))}
						/>
					</aside>
				{/if}

				<div bind:this={screenArea} class="flex min-h-0 flex-1 flex-col overflow-hidden">
					{#if redirectTarget || (!mail.ready && !isPublicAppPath(page.url.pathname))}
						<LoadingState branded label="확인하는 중…" />
					{:else}
						{@render children()}
					{/if}
				</div>
			</div>

			{#if !desktop.current && showBottomNav}
				<BottomNav {activeTab} unreadCount={mail.unreadThreads} />
			{/if}
		</div>
	</div>
</div>
