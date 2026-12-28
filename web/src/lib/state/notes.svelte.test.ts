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
});
