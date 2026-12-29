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

	it('preserves active persona hasDraft across inactive save/remove and delayed send completion', async () => {
		let releaseSend!: () => void;
		const storage = memoryStorage();
		const client = createApiClient(<T>(path: string, method = 'GET'): Promise<T> => {
			if (path === 'threads/haruka' && method === 'POST') {
				return new Promise<T>((resolve) => {
					releaseSend = () => resolve(undefined as T);
				});
			}
			return Promise.resolve(undefined as T);
		});
		const state = createThreadState({
			client,
			nowIso: () => '2026-12-02T12:15:00Z',
			storage
		});

		state.saveDraft(1, 'haruka', '하루카 초안');
		state.saveDraft(1, 'ben', 'Ben draft');
		expect(state.loadDraft(1, 'haruka')).toBe('하루카 초안');
		const sending = state.sendLetter(1, 'haruka', '전송 중', []);

		// 전송 중 ben으로 전환한 뒤 비활성 haruka 초안 저장/삭제 및 지연 전송 완료가 ben의 hasDraft를 덮지 않아야 한다.
		expect(state.loadDraft(1, 'ben')).toBe('Ben draft');
		expect(state.hasDraft).toBe(true);
		state.saveDraft(1, 'haruka', '');
		expect(state.hasDraft).toBe(true);
		state.saveDraft(1, 'haruka', '하루카 임시');
		state.removeDraft(1, 'haruka');
		expect(state.hasDraft).toBe(true);
		expect(storage.getItem('heyagent:draft:1:haruka')).toBeNull();
		expect(storage.getItem('heyagent:draft:1:ben')).toBe('Ben draft');

		state.saveDraft(1, 'haruka', '하루카 다시 저장');
		releaseSend();
		expect((await sending).ok).toBe(true);
		expect(state.hasDraft).toBe(true);
		expect(storage.getItem('heyagent:draft:1:haruka')).toBeNull();
		expect(storage.getItem('heyagent:draft:1:ben')).toBe('Ben draft');

		// ben 초안이 없는 상태에서 비활성 haruka 초안을 저장해도 hasDraft는 false를 유지해야 한다.
		state.removeDraft(1, 'ben');
		expect(state.hasDraft).toBe(false);
		state.saveDraft(1, 'haruka', '하루카 새 초안');
		expect(state.hasDraft).toBe(false);
	});
});
