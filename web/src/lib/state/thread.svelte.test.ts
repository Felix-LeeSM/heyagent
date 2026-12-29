import { describe, expect, it } from 'vitest';
import { createApiClient } from '#lib/platform/apiClient.ts';
import type { DraftStorage } from '#lib/platform/draftStorage.ts';
import { createThreadState } from './thread.svelte.ts';

function memoryStorage(): DraftStorage {
	const map = new Map<string, string>();
	return {
		get length() {
			return map.size;
		},
		key: (i) => Array.from(map.keys())[i] ?? null,
		getItem: (k) => map.get(k) ?? null,
		setItem: (k, v) => {
			map.set(k, v);
		},
		removeItem: (k) => {
			map.delete(k);
		}
	};
}

describe('state/thread', () => {
	it('loads thread, marks unread persona reply read, and clears draft on send', async () => {
		let readMarkedFor = '';
		const storage = memoryStorage();
		const client = createApiClient(<T>(path: string, method = 'GET'): Promise<T> => {
			if (path === 'threads/haruka' && method === 'GET') {
				return Promise.resolve({
					state: 'delivered',
					due: null,
					letters: [
						{
							id: '10',
							from: 'persona',
							sent: '2026-12-02T12:15:00Z',
							read: null,
							body: [['こんにちは']],
							photos: [],
							notes: []
						}
					]
				} as T);
			}
			if (path.startsWith('threads/haruka/read/') && method === 'PUT') {
				readMarkedFor = path;
			}
			return Promise.resolve(undefined as T);
		});
		const state = createThreadState({
			client,
			nowIso: () => '2026-12-02T12:15:00Z',
			storage
		});

		expect(state.saveDraft(1, 'haruka', '초안 본문')).toBe(true);
		expect(state.hasDraft).toBe(true);
		expect(await state.load('haruka')).toBe(true);
		expect(readMarkedFor).toBe('threads/haruka/read/10');
		expect(state.partnerLocalLabel('2026-12-02T12:15:00Z', 'Europe/London', 'London')).toContain(
			'(-9시간)'
		);
		const sent = await state.sendLetter(1, 'haruka', '새 편지', []);
		expect(sent.ok).toBe(true);
		expect(state.hasDraft).toBe(false);
	});

	it('preserves active persona hasDraft when removing or saving another persona draft', () => {
		const storage = memoryStorage();
		const state = createThreadState({
			nowIso: () => '2026-12-02T12:15:00Z',
			storage
		});

		state.saveDraft(1, 'haruka', '하루카 초안');
		state.saveDraft(1, 'ben', 'Ben draft');
		expect(state.loadDraft(1, 'ben')).toBe('Ben draft');
		expect(state.hasDraft).toBe(true);

		state.removeDraft(1, 'haruka');
		expect(state.hasDraft).toBe(true);
		expect(storage.getItem('heyagent:draft:1:haruka')).toBeNull();
		expect(storage.getItem('heyagent:draft:1:ben')).toBe('Ben draft');

		state.saveDraft(1, 'haruka', '하루카 새 초안');
		state.removeDraft(1, 'ben');
		expect(state.hasDraft).toBe(false);
	});
});
