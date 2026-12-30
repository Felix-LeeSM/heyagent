import type { CreateVocabInput, NoteEntry } from '#lib/domain/mail.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';

export type NotesDeps = {
	client: ApiClient;
	notify: (message: string) => void;
};

export function createNotesState(deps: Partial<NotesDeps> = {}) {
	const resolved: NotesDeps = {
		client: deps.client ?? apiClient,
		notify: deps.notify ?? (() => undefined)
	};
	let saved = $state<NoteEntry[]>([]);
	let entry = $state<NoteEntry>();
	let busy = $state(false);
	let explaining = $state(false);
	let error = $state('');
	let version = 0;

	function upsertSaved(note: NoteEntry): void {
		const idx = saved.findIndex((item) => item.id === note.id);
		saved = idx >= 0 ? saved.map((item) => (item.id === note.id ? note : item)) : [note, ...saved];
	}

	async function loadSaved(): Promise<void> {
		const req = ++version;
		try {
			const list = (await resolved.client.notes.listSaved()) ?? [];
			if (req === version) {
				saved = list;
			}
		} catch {
			if (req === version) {
				error = '노트를 불러오지 못했어요.';
			}
		}
	}

	async function loadTarget(noteId: string): Promise<void> {
		const req = ++version;
		error = '';
		entry = undefined;
		try {
			const loaded = await resolved.client.notes.getById(noteId);
			if (req === version) {
				entry = loaded;
			}
		} catch {
			if (req === version) {
				error = '노트를 불러오지 못했어요.';
			}
		}
	}

	async function createVocab(input: CreateVocabInput): Promise<NoteEntry | undefined> {
		if (busy || explaining) {
			return undefined;
		}
		busy = true;
		error = '';
		try {
			const created = await resolved.client.notes.create(input);
			entry = created;
			upsertSaved(created);
			resolved.notify('표현 노트에 저장했어요');
			return created;
		} catch {
			error = '표현을 저장하지 못했어요.';
			resolved.notify('표현을 저장하지 못했어요.');
			return undefined;
		} finally {
			busy = false;
		}
	}

	async function explain(note: NoteEntry): Promise<void> {
		if (busy || explaining) {
			return;
		}
		explaining = true;
		error = '';
		try {
			const updated = await resolved.client.notes.explain(note.id);
			if (entry?.id === note.id) {
				entry = updated;
			}
			upsertSaved(updated);
			resolved.notify('AI 풀이를 채웠어요');
		} catch {
			error = '풀이를 불러오지 못했어요. 잠시 뒤 다시 시도해 주세요.';
		} finally {
			explaining = false;
		}
	}

	function replaceSaved(note: NoteEntry, nextSaved: boolean): void {
		const updated = { ...note, saved: nextSaved };
		if (entry?.id === note.id && (nextSaved || note.kind !== 'vocab')) {
			entry = updated;
		}
		saved =
			!nextSaved && note.kind === 'vocab'
				? saved.filter((item) => item.id !== note.id)
				: saved.map((item) => (item.id === note.id ? updated : item));
	}

	async function toggle(note: NoteEntry, reloadList: boolean): Promise<boolean> {
		if (busy || explaining) {
			return false;
		}
		busy = true;
		error = '';
		const nextSaved = !note.saved;
		try {
			await resolved.client.notes.setSaved(note.id, nextSaved);
			replaceSaved(note, nextSaved);
			resolved.notify(nextSaved ? '표현 노트에 저장했어요' : '표현 노트에서 뺐어요');
			if (reloadList) {
				await loadSaved();
			}
			return true;
		} catch {
			error = '보관함을 변경하지 못했어요.';
			return false;
		} finally {
			busy = false;
		}
	}

	async function removeSaved(note: NoteEntry): Promise<void> {
		if (busy || explaining) {
			return;
		}
		busy = true;
		error = '';
		try {
			await resolved.client.notes.setSaved(note.id, false);
			saved = saved.filter((item) => item.id !== note.id);
			resolved.notify('표현 노트에서 뺐어요');
		} catch {
			error = '보관함을 변경하지 못했어요.';
		} finally {
			busy = false;
		}
	}

	return {
		get saved() {
			return saved;
		},
		get entry() {
			return entry;
		},
		set entry(v: NoteEntry | undefined) {
			entry = v;
		},
		get busy() {
			return busy;
		},
		get explaining() {
			return explaining;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		loadSaved,
		loadTarget,
		createVocab,
		explain,
		toggle,
		removeSaved
	};
}
