<script lang="ts">
import {
	ArrowUpRight,
	Bell,
	Clock3,
	Image as ImageIcon,
	Mail,
	MailOpen,
	Plane
} from '@lucide/svelte';
import { onMount } from 'svelte';
import { fly } from 'svelte/transition';
import Admin from '#lib/components/Admin.svelte';
import BottomNav from '#lib/components/BottomNav.svelte';
import Landing from '#lib/components/Landing.svelte';
import Login from '#lib/components/Login.svelte';
import Notebook from '#lib/components/Notebook.svelte';
import Notifications from '#lib/components/Notifications.svelte';
import PartnerProfile from '#lib/components/PartnerProfile.svelte';
import Pool from '#lib/components/Pool.svelte';
import Profile from '#lib/components/Profile.svelte';
import Thread from '#lib/components/Thread.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import ToastLayer from '#lib/components/ui/ToastLayer.svelte';
import WorldView from '#lib/components/WorldView.svelte';
import { draftPreviewLine } from '#lib/domain/drafts.ts';
import { clearStoredDrafts, readAccountDrafts } from '#lib/drafts.ts';
import type { Penpal } from '#lib/penpal.ts';
import { type Account, api, passkey } from '#lib/session.ts';
import { motionDuration, prefersReducedMotion } from '#lib/ui/motion.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

type InboxThread = {
	personaId: string;
	name: string;
	preview: string;
	unread: number;
	state: string;
	city?: string;
	language?: string;
	zone?: string;
	distance?: number;
	lastAt?: string;
	due?: string | null;
	hasPhoto?: boolean;
};

const TAB_ORDER = ['우편함', '펜팔 찾기', '표현 노트', '내 프로필'] as const;

let account = $state<Account>();
let authScreen = $state<'landing' | 'login'>('landing');
let landingPreview = $state(false);
let editingProfile = $state(false);
let code = $state('');
let recovery = $state(false);
let ready = $state(false);
let pending = $state(false);
let error = $state('');
let tab = $state('우편함');
let current = $state<Penpal>();
let selected = $state<Penpal>();
let alertsOpen = $state(false);
let unreadNotices = $state(0);
let people = $state<Penpal[]>([]);
let threads = $state<InboxThread[]>([]);
let drafts = $state<Record<string, string>>({});
let myInterests = $state<string[]>([]);
let screenArea = $state<HTMLDivElement>();
let previousTab = $state<string | null>(null);

let activeChatIds = $derived(new Set(threads.map((t) => t.personaId)));
let draftOnlyPeople = $derived(
	people.filter((p) => !activeChatIds.has(p.id) && Boolean(drafts[p.id]))
);
let unreadThreads = $derived(threads.filter((t) => t.unread > 0).length);
let isOperatorView = $derived(
	Boolean(
		account?.admin &&
			!current &&
			!selected &&
			!alertsOpen &&
			!landingPreview &&
			(tab === '운영 현황' || tab === '펜팔들의 하루')
	)
);
let showBottomNav = $derived(
	Boolean(
		account &&
			!current &&
			!selected &&
			!alertsOpen &&
			!landingPreview &&
			!isOperatorView &&
			!(tab === '내 프로필' && editingProfile)
	)
);

const primary =
	'flex min-h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-tile bg-accent px-4 py-3 text-body font-bold text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:opacity-60';

function localClock(zone?: string): string {
	if (!zone) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: zone,
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).format(new Date());
	} catch {
		return '';
	}
}

function arrivalLabel(thread: InboxThread): string {
	if (thread.state === 'scheduled' && thread.due) {
		const formatted = new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(new Date(thread.due));
		return thread.city ? `${thread.city}에서 오는 중 · ${formatted}` : `${formatted} 도착 예정`;
	}
	if (thread.state === 'sending') {
		return '전달 중';
	}
	if (thread.state === 'delayed') {
		return '답장이 평소보다 조금 늦어지고 있어요';
	}
	if (thread.lastAt) {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(new Date(thread.lastAt));
	}
	return '최근 대화';
}

function languageName(lang?: string): string {
	if (lang === 'ja') {
		return '일본어';
	}
	if (lang === 'en') {
		return '영어';
	}
	return '';
}

$effect(() => {
	const next = showBottomNav ? tab : null;
	const prev = previousTab;
	previousTab = next;
	if (!prev || !next || prev === next || !screenArea || prefersReducedMotion()) {
		return;
	}
	const fromIdx = TAB_ORDER.indexOf(prev as (typeof TAB_ORDER)[number]);
	const toIdx = TAB_ORDER.indexOf(next as (typeof TAB_ORDER)[number]);
	if (fromIdx < 0 || toIdx < 0) {
		return;
	}
	const direction = Math.sign(toIdx - fromIdx);
	const animation = screenArea.animate(
		[
			{ transform: `translateX(${direction * 22}px)`, opacity: 0.45 },
			{ transform: 'translateX(0)', opacity: 1 }
		],
		{ duration: 245, easing: 'cubic-bezier(0.215, 0.61, 0.355, 1)' }
	);
	return () => animation.cancel();
});

async function loadAlertsCount(): Promise<void> {
	try {
		const res = await api<{ unread: number }>('notifications');
		unreadNotices = res?.unread ?? 0;
	} catch {
		unreadNotices = 0;
	}
}

async function loadMyInterests(): Promise<void> {
	try {
		const res = await api<{ interests?: string[] } | null>('profile');
		myInterests = res?.interests ?? [];
	} catch {
		myInterests = [];
	}
}

function refreshDrafts(): void {
	drafts = account ? readAccountDrafts(account.id) : {};
}

async function load(): Promise<void> {
	try {
		const [list, mail] = await Promise.all([api<Penpal[]>('people'), api<InboxThread[]>('inbox')]);
		people = list ?? [];
		threads = mail ?? [];
		refreshDrafts();
		void loadAlertsCount();
		void loadMyInterests();
	} catch {
		error = '우편함을 불러오지 못했어요. 잠시 후 다시 열어 주세요.';
	}
}

onMount(() => {
	code = window.takeInvite?.() ?? '';
	if (code) {
		authScreen = 'login';
	}
	void init();
});

async function init(): Promise<void> {
	try {
		if (location.protocol === 'file:') {
			return;
		}
		if (code) {
			const info = await api<{ recovery: boolean }>('auth/codes/preview', 'POST', { code });
			recovery = info.recovery;
		} else {
			account = await api<Account>('session');
			await load();
		}
	} catch {
		if (code) {
			code = '';
			error = '링크를 확인할 수 없어요. 새 초대를 요청해 주세요.';
		}
	} finally {
		ready = true;
	}
}

async function previewManualCode(trimmed: string): Promise<string> {
	pending = true;
	error = '';
	try {
		const info = await api<{ recovery: boolean }>('auth/codes/preview', 'POST', { code: trimmed });
		code = trimmed;
		recovery = info.recovery;
		authScreen = 'login';
		return '';
	} catch {
		return '코드를 확인할 수 없어요. 새 링크를 요청해 주세요.';
	} finally {
		pending = false;
	}
}

async function login(): Promise<void> {
	pending = true;
	error = '';
	try {
		account = await passkey(code);
		code = '';
		recovery = false;
		tab = '우편함';
		await load();
		toast.show('우편함을 열었어요');
	} catch {
		error = '패스키를 확인하지 못했어요. 기기에서 다시 시도해 주세요.';
	} finally {
		pending = false;
	}
}

async function logout(): Promise<void> {
	try {
		await api('auth/logout', 'POST');
		clearStoredDrafts(account?.id);
		account = undefined;
		people = [];
		threads = [];
		drafts = {};
		myInterests = [];
		unreadNotices = 0;
		current = undefined;
		selected = undefined;
		alertsOpen = false;
		landingPreview = false;
		editingProfile = false;
		code = '';
		recovery = false;
		error = '';
		tab = '우편함';
		authScreen = 'login';
		toast.show('로그아웃했어요');
	} catch {
		error = '로그아웃을 완료하지 못했어요.';
	}
}

let saving = $state(false);
async function favourite(p: Penpal): Promise<void> {
	if (saving) {
		return;
	}
	saving = true;
	const desired = !p.favourite;
	try {
		await api(`people/${encodeURIComponent(p.id)}/favourite`, p.favourite ? 'DELETE' : 'PUT');
		p.favourite = desired;
		toast.show(desired ? '즐겨찾기에 담았어요' : '즐겨찾기에서 뺐어요');
	} catch {
		toast.show('즐겨찾기를 변경하지 못했어요.');
	} finally {
		saving = false;
	}
}

function selectTab(next: string): void {
	current = undefined;
	selected = undefined;
	alertsOpen = false;
	landingPreview = false;
	editingProfile = false;
	tab = next;
	void load();
}

let personaNames = $derived(Object.fromEntries(people.map((p) => [p.id, p.name])));

function openThreadById(personaId: string): void {
	const target = people.find((p) => p.id === personaId);
	if (!target) {
		toast.show('상대 정보를 불러오지 못했어요');
		return;
	}
	alertsOpen = false;
	current = target;
}
</script>

{#if isOperatorView}
	<div class="min-h-dvh bg-canvas [overflow-wrap:anywhere] [word-break:keep-all]" data-tone="T1">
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
		{#if tab === '펜팔들의 하루'}
			<WorldView
				onBack={() => {
					tab = '우편함';
					void load();
				}}
				onNavigate={(view) => {
					tab = view === 'world' ? '펜팔들의 하루' : '운영 현황';
				}}
				onLogout={logout}
			/>
		{:else}
			<Admin
				onBack={() => {
					tab = '우편함';
					void load();
				}}
				onNavigate={(view) => {
					tab = view === 'world' ? '펜팔들의 하루' : '운영 현황';
				}}
				onLogout={logout}
			/>
		{/if}
	</div>
{:else}
<div class="desk-stage bg-canvas [overflow-wrap:anywhere] [word-break:keep-all]" data-tone="T1">
	<div class="phone-frame" data-modal-frame>
		<div class="app-shell" data-modal-area>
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

			<div bind:this={screenArea} class="flex min-h-0 flex-1 flex-col overflow-hidden">
				{#if !account}
					{#if code || authScreen === 'login'}
						<Login
							{code}
							{recovery}
							{ready}
							{pending}
							{error}
							onBack={() => {
								code = '';
								recovery = false;
								error = '';
								authScreen = 'landing';
							}}
							onPasskey={login}
							onPreviewCode={previewManualCode}
							onClearCode={() => {
								code = '';
								recovery = false;
								error = '';
							}}
						/>
					{:else}
						<Landing
							{pending}
							{ready}
							{error}
							onStart={() => {
								error = '';
								authScreen = 'login';
							}}
							onLogin={login}
						/>
					{/if}
				{:else if landingPreview}
					<Landing
						preview={true}
						onStart={() => {
							landingPreview = false;
						}}
						onBack={() => {
							landingPreview = false;
						}}
					/>
				{:else if alertsOpen}
					<Notifications
						{personaNames}
						onBack={() => {
							alertsOpen = false;
							void loadAlertsCount();
						}}
						onOpenThread={openThreadById}
						onChange={(count) => {
							unreadNotices = count;
						}}
					/>
				{:else if selected}
					<PartnerProfile
						person={selected}
						{myInterests}
						{saving}
						onBack={() => {
							selected = undefined;
						}}
						onOpenThread={(person) => {
							current = person;
							selected = undefined;
						}}
						onToggleFavourite={favourite}
					/>
				{:else if current}
					<Thread
						id={current.id}
						name={current.name}
						zone={current.zone}
						accountId={account.id}
						city={current.city}
						distance={current.distance}
						pace={current.pace}
						language={current.language}
						onDraftChange={refreshDrafts}
						onOpenProfile={() => {
							selected = current;
						}}
						close={() => {
							current = undefined;
							refreshDrafts();
							void load();
						}}
					/>
				{:else if tab === '표현 노트'}
					<Notebook
						{personaNames}
						{unreadNotices}
						onOpenAlerts={() => {
							alertsOpen = true;
						}}
					/>
				{:else if tab === '내 프로필'}
					<Profile
						admin={account.admin}
						{unreadNotices}
						onOpenAlerts={() => {
							alertsOpen = true;
						}}
						onOpenNotes={() => {
							selectTab('표현 노트');
						}}
						onOpenAdmin={() => {
							current = undefined;
							alertsOpen = false;
							tab = '운영 현황';
						}}
						onOpenWorld={() => {
							current = undefined;
							alertsOpen = false;
							tab = '펜팔들의 하루';
						}}
						onOpenLanding={() => {
							landingPreview = true;
						}}
						onEditingChange={(editing) => {
							editingProfile = editing;
						}}
						onLogout={logout}
					/>
				{:else if tab === '펜팔 찾기'}
					<Pool
						{people}
						{activeChatIds}
						{unreadNotices}
						onOpenAlerts={() => {
							alertsOpen = true;
						}}
						onSelect={(person) => {
							selected = person;
						}}
					/>
				{:else}
					<div class="flex min-h-0 flex-1 flex-col bg-canvas">
						<header class="flex min-h-13 shrink-0 items-center justify-between gap-2 border-b border-hairline bg-card px-4 py-1.5">
							<h1 class="truncate text-lg font-bold tracking-tight text-ink-1">우편함</h1>
							<div class="flex shrink-0 items-center gap-1">
								<span class="text-micro font-semibold text-ink-3 tnum">펜팔 {threads.length}명</span>
								{#if account.admin}
									<button
										type="button"
										class="text-btn text-accent"
										onclick={() => {
											current = undefined;
											alertsOpen = false;
											tab = '운영 현황';
										}}
									>
										관리
									</button>
								{/if}
								<button
									type="button"
									class="icon-btn relative -mr-2 shrink-0"
									aria-label={unreadNotices > 0 ? `알림 (읽지 않음 ${unreadNotices}건)` : '알림'}
									onclick={() => {
										alertsOpen = true;
									}}
								>
									<Bell size={19} strokeWidth={2} aria-hidden="true" />
									{#if unreadNotices > 0}
										<span class="absolute top-2.5 right-2.5 size-2 rounded-full bg-accent ring-2 ring-card" aria-hidden="true"></span>
									{/if}
								</button>
							</div>
						</header>

						<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-2.5 overflow-y-auto px-3 pt-3 pb-4">
							{#if error}
								<p role="alert" class="rounded-tile bg-error-bg p-3 text-sm text-error-ink">{error}</p>
							{/if}

							{#if !threads.length && !draftOnlyPeople.length}
								<div class="rounded-panel border border-hairline bg-card px-5 py-12 text-center shadow-xs">
									<span class="mx-auto mb-4 grid size-14 place-items-center rounded-full bg-accent-soft text-accent" aria-hidden="true">
										<Mail size={26} strokeWidth={1.9} />
									</span>
									<h2 class="text-lg font-bold text-ink-1">첫 편지를 보내 볼까요?</h2>
									<p class="mt-2 mb-6 text-sm leading-relaxed text-ink-2">
										나와 취향이 맞는 펜팔을 찾아보세요. 답장은 상대의 생활 리듬과 거리에 따라 몇 시간에서 며칠 뒤에 도착해요.
									</p>
									<button
										type="button"
										class={primary}
										onclick={() => {
											selectTab('펜팔 찾기');
										}}
									>
										<span>펜팔 찾기</span>
										<ArrowUpRight size={17} aria-hidden="true" />
									</button>
								</div>
							{:else}
								<section class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3" aria-label="편지 목록">
									{#each draftOnlyPeople as person (person.id)}
										{@const draftPreview = draftPreviewLine(drafts[person.id] ?? '')}
										{@const draftCityTime = [
											languageName(person.language),
											[person.city, localClock(person.zone)].filter(Boolean).join(' ')
										]
											.filter(Boolean)
											.join(' · ')}
										<button
											type="button"
											class="group grid min-w-0 cursor-pointer grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel border border-dashed border-accent/40 bg-card text-left shadow-xs transition-colors hover:bg-accent-soft"
											onclick={() => {
												current = person;
											}}
										>
											<span class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 px-4 py-3">
												<span class="grid min-w-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2.5">
													<Photo
														photo={{ src: `/api/avatars/${person.id}` }}
														fallback={person.name}
														alt=""
														class="row-span-2 size-10 rounded-full"
													/>
													<span class="truncate text-base font-bold text-ink-1" title={person.name}>{person.name}</span>
													<span class="col-span-2 col-start-2 row-start-2 text-xs break-keep text-ink-2 [overflow-wrap:anywhere]">
														{draftCityTime || '펜팔'}
													</span>
													<span class="col-start-3 row-start-1 flex shrink-0 items-center gap-1 text-xs font-bold text-accent">
														<span class="rounded-full bg-accent-soft px-2 py-0.5 text-micro leading-none">작성 중</span>
													</span>
												</span>
												<span class="pp-letter-font truncate text-body text-ink-2" title={draftPreview}>
													{draftPreview}
												</span>
											</span>
										</button>
									{/each}
									{#each threads as thread (thread.personaId)}
										{@const isUnread = thread.unread > 0}
										{@const hasDraft = Boolean(drafts[thread.personaId])}
										{@const isWaiting = thread.state === 'sending' || thread.state === 'scheduled'}
										{@const isDelayed = thread.state === 'delayed'}
										{@const cityTime = [
											languageName(thread.language),
											[thread.city, localClock(thread.zone)].filter(Boolean).join(' ')
										]
											.filter(Boolean)
											.join(' · ')}
										{@const previewLang = thread.language === 'ja' ? 'ja' : thread.language === 'en' ? 'en' : undefined}
										<button
											type="button"
											class="group grid min-w-0 cursor-pointer grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel bg-card text-left shadow-xs transition-colors hover:bg-accent-soft"
											onclick={() => {
												current = people.find((p) => p.id === thread.personaId);
											}}
										>
											{#if isUnread}
												<span class="pp-airmail-edge [--info-ink:color-mix(in_srgb,var(--accent)_50%,transparent)]" aria-hidden="true"></span>
											{/if}
											<span class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2.5 px-4 py-3">
												<span class="grid min-w-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2.5">
													<Photo
														photo={{ src: `/api/avatars/${thread.personaId}` }}
														fallback={thread.name}
														alt=""
														class="row-span-2 size-10 rounded-full"
													/>
													<span class="truncate text-base font-bold text-ink-1" title={thread.name}>{thread.name}</span>
													<span class="col-span-2 col-start-2 row-start-2 text-xs break-keep text-ink-2 [overflow-wrap:anywhere]">
														{cityTime || '펜팔'}
													</span>
													<span class="col-start-3 row-start-1 flex shrink-0 items-center gap-1 text-xs font-bold {isUnread ? 'text-accent' : isDelayed ? 'text-confirm-ink' : 'text-ink-2'}">
														{#if isUnread}
															<Mail size={15} aria-hidden="true" />
															<span>새 편지</span>
															<span class="rounded-full bg-accent px-1.5 py-0.5 text-micro leading-none text-on-accent tnum">{thread.unread}</span>
														{:else if isDelayed}
															<Clock3 size={14} aria-hidden="true" />
															<span>조금 지연</span>
														{:else if isWaiting}
															<Clock3 size={14} aria-hidden="true" />
															<span>답장 대기</span>
														{:else}
															<MailOpen size={15} aria-hidden="true" />
															<span>읽음</span>
														{/if}
													</span>
												</span>
												<span class="flex min-w-0 items-center gap-1.5 text-body {isUnread ? 'text-ink-1' : 'text-ink-2'}">
													{#if thread.hasPhoto}
														<ImageIcon size={15} class="shrink-0" aria-hidden="true" />
													{/if}
													<span lang={previewLang} class="pp-letter-font truncate" title={thread.preview || '사진 편지'}>
														{thread.preview || '사진 편지'}
													</span>
												</span>
												<span class="flex min-w-0 flex-wrap items-center gap-2 text-micro text-ink-2 tnum">
													<span class="inline-flex shrink-0 items-center gap-2">
														<Plane size={12} class="shrink-0 rotate-45" aria-hidden="true" />
														{#if thread.distance}
															<span>{thread.distance.toLocaleString()}km</span>
														{/if}
													</span>
													<span class="pp-route-dots min-w-4 flex-1" aria-hidden="true"></span>
													{#if hasDraft}
														<span class="rounded-full bg-accent-soft px-1.5 py-0.5 font-bold text-accent">초안 저장됨</span>
													{/if}
													<span class="min-w-0 [overflow-wrap:anywhere]">{arrivalLabel(thread)}</span>
												</span>
											</span>
										</button>
									{/each}
								</section>
							{/if}
						</div>
					</div>
				{/if}
			</div>

			{#if showBottomNav}
				<BottomNav activeTab={tab} unreadCount={unreadThreads} onSelect={selectTab} />
			{/if}
		</div>
	</div>
</div>
{/if}
