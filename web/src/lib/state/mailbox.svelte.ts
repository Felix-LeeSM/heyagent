import { draftPreviewLine } from '#lib/domain/drafts.ts';
import {
	type Account,
	cityTimeLine,
	formatArrivalLabel,
	type InboxThread,
	type Penpal
} from '#lib/domain/mail.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';
import {
	clearStoredDrafts,
	type DraftStorage,
	readAccountDrafts
} from '#lib/platform/draftStorage.ts';
import { passkey } from '#lib/platform/passkey.ts';

export type MailboxDeps = {
	client: ApiClient;
	passkey: (code: string) => Promise<Account>;
	nowIso: () => string;
	takeInvite: () => string;
	isFileProtocol: () => boolean;
	storage?: DraftStorage | null;
	notify: (message: string) => void;
};

export type InboxCardView = {
	thread: InboxThread;
	isUnread: boolean;
	hasDraft: boolean;
	isWaiting: boolean;
	isDelayed: boolean;
	cityTime: string;
	arrivalText: string;
	previewLang: 'ja' | 'en' | undefined;
};

export type DraftCardView = {
	person: Penpal;
	draftPreview: string;
	cityTime: string;
};

export function createMailboxState(deps: Partial<MailboxDeps> = {}) {
	const client = deps.client ?? apiClient;
	const resolved: MailboxDeps = {
		client,
		passkey: deps.passkey ?? ((code) => passkey(code, client.auth)),
		nowIso: deps.nowIso ?? (() => new Date().toISOString()),
		takeInvite:
			deps.takeInvite ??
			(() => (typeof window === 'undefined' ? '' : (window.takeInvite?.() ?? ''))),
		isFileProtocol:
			deps.isFileProtocol ??
			(() => typeof location !== 'undefined' && location.protocol === 'file:'),
		storage: deps.storage,
		notify: deps.notify ?? (() => undefined)
	};

	let account = $state<Account>();
	let editingProfile = $state(false);
	let code = $state('');
	let recovery = $state(false);
	let ready = $state(false);
	let loaded = $state(false);
	let loading = $state(false);
	let rerunRequested = false;
	let pending = $state(false);
	let error = $state('');
	let unreadNotices = $state(0);
	let people = $state<Penpal[]>([]);
	let threads = $state<InboxThread[]>([]);
	let drafts = $state<Record<string, string>>({});
	let myInterests = $state<string[]>([]);
	let saving = $state(false);
	let clockIso = $state(resolved.nowIso());

	const activeChatIds = $derived(new Set(threads.map((t) => t.personaId)));
	const draftCards = $derived<DraftCardView[]>(
		people
			.filter((p) => !activeChatIds.has(p.id) && Boolean(drafts[p.id]))
			.map((person) => ({
				person,
				draftPreview: draftPreviewLine(drafts[person.id] ?? ''),
				cityTime: cityTimeLine(person.language, person.city, person.zone, clockIso, person.country)
			}))
	);
	const inboxCards = $derived<InboxCardView[]>(
		threads.map((thread) => ({
			thread,
			isUnread: thread.unread > 0,
			hasDraft: Boolean(drafts[thread.personaId]),
			isWaiting: thread.state === 'sending' || thread.state === 'scheduled',
			isDelayed: thread.state === 'delayed',
			cityTime: cityTimeLine(thread.language, thread.city, thread.zone, clockIso, thread.country),
			arrivalText: formatArrivalLabel(thread),
			previewLang: thread.language === 'ja' ? 'ja' : thread.language === 'en' ? 'en' : undefined
		}))
	);
	const unreadThreads = $derived(threads.filter((t) => t.unread > 0).length);
	const personaNames = $derived(Object.fromEntries(people.map((p) => [p.id, p.name])));

	function findPerson(id: string): Penpal | undefined {
		return people.find((p) => p.id === id);
	}

	function refreshDrafts(): void {
		drafts = account ? readAccountDrafts(account.id, resolved.storage) : {};
	}

	async function loadAlertsCount(): Promise<void> {
		try {
			const res = await resolved.client.notifications.list();
			unreadNotices = res?.unread ?? 0;
		} catch {
			unreadNotices = 0;
		}
	}

	async function loadMyInterests(): Promise<void> {
		try {
			const res = await resolved.client.profile.get();
			myInterests = res?.interests ?? [];
		} catch {
			myInterests = [];
		}
	}

	async function load(): Promise<void> {
		if (loading) {
			return;
		}
		loading = true;
		error = '';
		try {
			const [list, mail] = await Promise.all([
				resolved.client.mail.listPeople(),
				resolved.client.mail.listInbox()
			]);
			clockIso = resolved.nowIso();
			people = list ?? [];
			threads = mail ?? [];
			loaded = true;
			refreshDrafts();
			void loadAlertsCount();
			void loadMyInterests();
		} catch {
			error = '우편함을 불러오지 못했어요. 잠시 후 다시 열어 주세요.';
		} finally {
			loading = false;
			const shouldRerun = rerunRequested && Boolean(account);
			rerunRequested = false;
			if (shouldRerun) {
				void load();
			}
		}
	}

	async function refresh(): Promise<void> {
		if (loading) {
			rerunRequested = true;
			return;
		}
		await load();
	}

	async function init(): Promise<void> {
		code = resolved.takeInvite();
		try {
			if (resolved.isFileProtocol()) {
				return;
			}
			if (code) {
				const info = await resolved.client.auth.previewCode(code);
				recovery = info.recovery;
			} else {
				account = await resolved.client.auth.getSession();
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
			const info = await resolved.client.auth.previewCode(trimmed);
			code = trimmed;
			recovery = info.recovery;
			return '';
		} catch {
			return '코드를 확인할 수 없어요. 새 링크를 요청해 주세요.';
		} finally {
			pending = false;
		}
	}

	async function login(): Promise<boolean> {
		pending = true;
		error = '';
		try {
			account = await resolved.passkey(code);
			code = '';
			recovery = false;
			await load();
			resolved.notify('우편함을 열었어요');
			return true;
		} catch {
			error = '패스키를 확인하지 못했어요. 기기에서 다시 시도해 주세요.';
			return false;
		} finally {
			pending = false;
		}
	}

	async function logout(): Promise<boolean> {
		try {
			await resolved.client.auth.logout();
			clearStoredDrafts(account?.id, resolved.storage);
			account = undefined;
			people = [];
			threads = [];
			drafts = {};
			myInterests = [];
			unreadNotices = 0;
			editingProfile = false;
			loaded = false;
			rerunRequested = false;
			code = '';
			recovery = false;
			error = '';
			resolved.notify('로그아웃했어요');
			return true;
		} catch {
			error = '로그아웃을 완료하지 못했어요.';
			return false;
		}
	}

	async function toggleFavourite(person: Penpal): Promise<void> {
		if (saving) {
			return;
		}
		saving = true;
		const desired = !person.favourite;
		try {
			await resolved.client.mail.setFavourite(person.id, desired);
			people = people.map((item) =>
				item.id === person.id ? { ...item, favourite: desired } : item
			);
			resolved.notify(desired ? '즐겨찾기에 담았어요' : '즐겨찾기에서 뺐어요');
		} catch {
			resolved.notify('즐겨찾기를 변경하지 못했어요.');
		} finally {
			saving = false;
		}
	}

	return {
		get account() {
			return account;
		},
		get editingProfile() {
			return editingProfile;
		},
		set editingProfile(v: boolean) {
			editingProfile = v;
		},
		get code() {
			return code;
		},
		set code(v: string) {
			code = v;
		},
		get recovery() {
			return recovery;
		},
		set recovery(v: boolean) {
			recovery = v;
		},
		get ready() {
			return ready;
		},
		get loaded() {
			return loaded;
		},
		get loading() {
			return loading;
		},
		get pending() {
			return pending;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		get unreadNotices() {
			return unreadNotices;
		},
		set unreadNotices(v: number) {
			unreadNotices = v;
		},
		get people() {
			return people;
		},
		get threads() {
			return threads;
		},
		get drafts() {
			return drafts;
		},
		get myInterests() {
			return myInterests;
		},
		get saving() {
			return saving;
		},
		get clockIso() {
			return clockIso;
		},
		get activeChatIds() {
			return activeChatIds;
		},
		get draftCards() {
			return draftCards;
		},
		get inboxCards() {
			return inboxCards;
		},
		get unreadThreads() {
			return unreadThreads;
		},
		get personaNames() {
			return personaNames;
		},
		findPerson,
		init,
		load,
		refresh,
		loadAlertsCount,
		refreshDrafts,
		previewManualCode,
		login,
		logout,
		toggleFavourite
	};
}
