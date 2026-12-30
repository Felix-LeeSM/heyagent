import { describe, expect, it } from 'vitest';
import type { NoteEntry } from '#lib/domain/mail.ts';
import { createApiClient } from '#lib/platform/apiClient.ts';
import { createNotesState } from './notes.svelte.ts';

function makeNote(overrides: Partial<NoteEntry> = {}): NoteEntry {
	return {
		id: 'n1',
		persona: 'haruka',
		original: '帰りにポストの影を撮った。',
		suggestion: '帰りにポストの影だけ撮った。',
		alternative: '',
		tone: 'casual',
		explanation: '자연스러운 일상 표현',
		kind: 'nuance',
		saved: false,
		...overrides
	};
}

describe('state/notes', () => {
	it('updates entry and saved list immutably without mutating the input note', async () => {
		const notices: string[] = [];
		const initial = makeNote();
		const client = createApiClient(<T>(path: string, method = 'GET'): Promise<T> => {
			if (path === 'notes' && method === 'GET') {
				return Promise.resolve([initial] as T);
			}
			if (path === 'notes/n1' && method === 'GET') {
				return Promise.resolve(initial as T);
			}
			if (path === 'notes/n1' && method === 'PUT') {
				return Promise.resolve(undefined as T);
			}
			return Promise.reject(new Error(`unexpected ${method} ${path}`));
		});
		const state = createNotesState({
			client,
			notify: (msg) => notices.push(msg)
		});

		await state.loadSaved();
		await state.loadTarget('n1');
		const inputRef = state.entry as NoteEntry;

		await state.toggle(inputRef, false);

		expect(initial.saved).toBe(false);
		expect(inputRef.saved).toBe(false);
		expect(state.entry?.saved).toBe(true);
		expect(state.saved[0]?.saved).toBe(true);
		expect(notices).toEqual(['표현 노트에 저장했어요']);
	});

	it('creates vocab notes and populates AI explanations', async () => {
		const notices: string[] = [];
		const created = makeNote({
			id: 'v1',
			persona: '',
			kind: 'vocab',
			original: '木漏れ日',
			suggestion: '',
			explanation: '',
			saved: true
		});
		const explained = {
			...created,
			suggestion: '햇살',
			example: '木漏れ日がきれいです。',
			explanation: '설명'
		};
		let fail = false;
		const client = createApiClient(
			<T>(path: string, method = 'GET'): Promise<T> =>
				path === 'notes' && method === 'POST'
					? Promise.resolve(created as T)
					: path === 'notes/v1/explain' && method === 'POST'
						? fail
							? Promise.reject(new Error('unavailable'))
							: Promise.resolve(explained as T)
						: Promise.reject(new Error(`unexpected ${method} ${path}`))
		);
		const state = createNotesState({ client, notify: (msg) => notices.push(msg) });
		expect(await state.createVocab({ language: 'ja', text: '木漏れ日' })).toEqual(created);
		expect(state.saved).toHaveLength(1);
		fail = true;
		await state.explain(created);
		expect(state.error).toContain('풀이');
		fail = false;
		await state.explain(created);
		expect(state.entry?.suggestion).toBe('햇살');
		expect(state.saved[0]?.example).toContain('木漏れ日');
		expect(notices).toEqual(['표현 노트에 저장했어요', 'AI 풀이를 채웠어요']);
	});
});
