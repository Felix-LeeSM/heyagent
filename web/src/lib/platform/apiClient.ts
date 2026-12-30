import type {
	Account,
	CreateVocabInput,
	InboxThread,
	NoteEntry,
	NoticeItem,
	Penpal,
	ProfileData,
	ThreadDetail
} from '#lib/domain/mail.ts';
import type {
	AdminCall,
	AdminPersonaDetail,
	AdminReport,
	DryRunResult,
	ModelRoutes,
	PersonaOverridePatch,
	SeasonDigest,
	WorldAnchors
} from '#lib/domain/operator.ts';
import { ApiError, type HttpTransport, httpRequest } from './http.ts';

export { ApiError };

export type AdminSettingsInput = {
	limit: number;
	models: string[];
	modelRoutes?: ModelRoutes;
	paused: boolean;
};

export function createApiClient(request: HttpTransport = httpRequest) {
	return {
		auth: {
			getSession: () => request<Account>('session'),
			previewCode: (code: string) =>
				request<{ recovery: boolean }>('auth/codes/preview', 'POST', { code }),
			startRegistration: (code: string) =>
				request<{ publicKey: PublicKeyCredentialCreationOptionsJSON }>(
					'auth/register/start',
					'POST',
					{ code }
				),
			startLogin: () =>
				request<{ publicKey: PublicKeyCredentialRequestOptionsJSON }>('auth/login/start', 'POST'),
			finishPasskey: (credential: ReturnType<PublicKeyCredential['toJSON']>) =>
				request<void>('auth/finish', 'POST', credential),
			logout: () => request<void>('auth/logout', 'POST')
		},
		mail: {
			listPeople: () => request<Penpal[]>('people'),
			setFavourite: (personaId: string, favourite: boolean) =>
				request<void>(
					`people/${encodeURIComponent(personaId)}/favourite`,
					favourite ? 'PUT' : 'DELETE'
				),
			listInbox: () => request<InboxThread[]>('inbox'),
			getThread: (personaId: string) =>
				request<ThreadDetail>(`threads/${encodeURIComponent(personaId)}`),
			searchWorks: (personaId: string, letterId: string) =>
				request<{ text: string; suggestions: string } | undefined>(
					`threads/${encodeURIComponent(personaId)}/search/${encodeURIComponent(letterId)}`,
					'POST'
				),
			markThreadRead: (personaId: string, letterId: string) =>
				request<void>(
					`threads/${encodeURIComponent(personaId)}/read/${encodeURIComponent(letterId)}`,
					'PUT'
				),
			sendLetter: (personaId: string, text: string, photos: Blob[]) => {
				const body = new FormData();
				body.set('text', new Blob([text], { type: 'text/plain' }), 'letter.txt');
				for (const blob of photos) {
					body.append('photos', blob, 'attachment.jpg');
				}
				return request<void>(`threads/${encodeURIComponent(personaId)}`, 'POST', body);
			}
		},
		notes: {
			listSaved: () => request<NoteEntry[]>('notes'),
			getById: (noteId: string) => request<NoteEntry>(`notes/${encodeURIComponent(noteId)}`),
			create: (input: CreateVocabInput) => request<NoteEntry>('notes', 'POST', input),
			explain: (noteId: string) =>
				request<NoteEntry>(`notes/${encodeURIComponent(noteId)}/explain`, 'POST'),
			setSaved: (noteId: string, saved: boolean) =>
				request<void>(`notes/${encodeURIComponent(noteId)}`, saved ? 'PUT' : 'DELETE')
		},
		profile: {
			get: () => request<Partial<ProfileData> | null>('profile'),
			update: (profile: ProfileData) => request<ProfileData>('profile', 'PUT', profile)
		},
		notifications: {
			list: () => request<{ items: NoticeItem[]; unread: number }>('notifications'),
			markRead: (id: string) => request<void>(`notifications/${encodeURIComponent(id)}`, 'PUT'),
			markAllRead: () => request<void>('notifications/read-all', 'PUT')
		},
		admin: {
			getWorldStatus: () => request<AdminReport>('admin/world-status'),
			getPersonaDetail: (personaId: string) =>
				request<AdminPersonaDetail>(`admin/personas/${encodeURIComponent(personaId)}`),
			listLlmCalls: () => request<AdminCall[]>('admin/llm-calls'),
			issueInvite: () => request<{ code: string }>('admin/invites', 'POST'),
			issueRecoveryCode: (user: string) =>
				request<{ code: string }>('admin/recovery-codes', 'POST', { user }),
			updateSettings: (settings: AdminSettingsInput) =>
				request<void>('admin/settings', 'PATCH', settings),
			retryReplyJob: (jobId: string) =>
				request<void>(`admin/reply-jobs/${encodeURIComponent(jobId)}/retry`, 'POST'),
			abandonReplyJob: (jobId: string) =>
				request<void>(`admin/reply-jobs/${encodeURIComponent(jobId)}/abandon`, 'POST'),
			setPersonaPaused: (personaId: string, paused: boolean) =>
				request<void>(`admin/world/${encodeURIComponent(personaId)}/pause`, 'PATCH', { paused }),
			triggerPersonaTick: (personaId: string, options?: { clearBackoff?: boolean }) =>
				request<void>(
					`admin/world/${encodeURIComponent(personaId)}/tick`,
					'POST',
					options?.clearBackoff ? { clearBackoff: true } : undefined
				),
			updateWorldScene: (
				personaId: string,
				input: { headline: string; goal: string | null; anchors: WorldAnchors }
			) => request<void>(`admin/world/${encodeURIComponent(personaId)}/scene`, 'PATCH', input),
			updateSeasonDigests: (personaId: string, digests: SeasonDigest[]) =>
				request<void>(`admin/world/${encodeURIComponent(personaId)}/seasons`, 'PUT', { digests }),
			updateEpisode: (
				personaId: string,
				seq: number,
				input: { text: string; milestone: string | null; keywords: string[] }
			) =>
				request<void>(
					`admin/world/${encodeURIComponent(personaId)}/episodes/${encodeURIComponent(String(seq))}`,
					'PATCH',
					input
				),
			deleteEpisode: (personaId: string, seq: number) =>
				request<void>(
					`admin/world/${encodeURIComponent(personaId)}/episodes/${encodeURIComponent(String(seq))}`,
					'DELETE'
				),
			savePersonaOverride: (personaId: string, patch: PersonaOverridePatch) =>
				request<AdminPersonaDetail>(
					`admin/personas/${encodeURIComponent(personaId)}/override`,
					'PUT',
					patch
				),
			resetPersonaOverride: (personaId: string) =>
				request<void>(`admin/personas/${encodeURIComponent(personaId)}/override`, 'DELETE'),
			dryRunPersonaReply: (
				personaId: string,
				input: { stage: 1 | 2 | 3; letter: string; override?: PersonaOverridePatch }
			) =>
				request<DryRunResult>(
					`admin/personas/${encodeURIComponent(personaId)}/dry-run`,
					'POST',
					input
				)
		}
	};
}

export const apiClient = createApiClient();
export type ApiClient = ReturnType<typeof createApiClient>;
