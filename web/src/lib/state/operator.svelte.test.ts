import { describe, expect, it } from 'vitest';
import { createApiClient } from '#lib/platform/apiClient.ts';
import { createOperatorState } from './operator.svelte.ts';

describe('state/operator', () => {
	it('loads admin status, computes budget gauge, and derives world runtime', async () => {
		const notices: string[] = [];
		const client = createApiClient(<T>(path: string): Promise<T> => {
			if (path === 'admin/world-status') {
				return Promise.resolve({
					languages: { haruka: 'ja' },
					workerEnabled: true,
					time: '2026-12-02T12:00:00Z',
					limit: 1_000_000,
					paused: false,
					models: ['gemini-helium'],
					scheduler: 'active',
					lastActive: '2026-12-02T11:00:00Z',
					people: [
						{
							id: 'haruka',
							name: 'はるか',
							language: 'ja',
							catchup: false,
							status: 'ok',
							headline: '근황',
							goal: null,
							next: '2026-12-04T06:00:00Z',
							retry: null,
							lease: null,
							pending: 0,
							completed: 1,
							episodes: [{ date: '2026-12-02', kind: 'routine_variation', text: '산책' }]
						}
					],
					users: [{ id: '1', name: '테스터', handle: 'tester' }],
					queue: []
				} as T);
			}
			return Promise.resolve([
				{
					id: 'c1',
					time: '2026-12-02T10:00:00Z',
					catchup: false,
					letters: 1,
					purpose: 'reply',
					reason: 'reply_batch',
					status: 'settled',
					persona: 'haruka',
					user: '1',
					name: '테스터',
					handle: 'tester',
					model: 'gemini-helium',
					ref: 1,
					error: null,
					input: 100,
					output: 50,
					thinking: 0,
					cost: 200_000,
					reserved: 250_000,
					latency: 500,
					attempt: 1,
					photos: 0
				}
			] as T);
		});
		const state = createOperatorState({
			client,
			notify: (msg) => notices.push(msg)
		});

		await state.reload();
		expect(state.gauge.spentPct).toBe(20);
		expect(state.activePersonas).toBe(1);
		expect(state.selectedPersona?.id).toBe('haruka');
		expect(state.densityCounts.calm).toBe(1);
		expect(state.runtime?.autoTickRunning).toBe(true);
		expect(notices).toEqual([]);
	});

	it('runs triggerBulkTick with max concurrency 4 and supports cancelBulkTick', async () => {
		const notices: string[] = [];
		let inFlight = 0;
		let maxInFlight = 0;
		const called: string[] = [];
		const resolvers: (() => void)[] = [];
		let cancelAfterFirst = false;

		const client = createApiClient(<T>(path: string): Promise<T> => {
			if (path === 'admin/world-status') {
				return Promise.resolve({
					languages: {},
					workerEnabled: true,
					time: '2026-12-02T12:00:00Z',
					limit: 1_000_000,
					paused: false,
					models: ['gemini-helium'],
					scheduler: 'active',
					lastActive: '2026-12-02T11:00:00Z',
					people: [],
					users: [],
					queue: []
				} as T);
			}
			if (path.startsWith('admin/world/') && path.endsWith('/tick')) {
				const id = path.split('/')[2];
				called.push(id);
				inFlight += 1;
				maxInFlight = Math.max(maxInFlight, inFlight);
				return new Promise<T>((resolve) => {
					resolvers.push(() => {
						inFlight -= 1;
						resolve(undefined as T);
					});
					if (cancelAfterFirst && resolvers.length === 1) {
						state.cancelBulkTick();
					}
				});
			}
			return Promise.resolve([] as T);
		});
		const state = createOperatorState({
			client,
			notify: (msg) => notices.push(msg)
		});

		const flushMicrotasks = async () => {
			for (let i = 0; i < 4; i += 1) {
				await Promise.resolve();
			}
		};

		const ids = ['p1', 'p2', 'p3', 'p4', 'p5', 'p6'];
		const runAll = state.triggerBulkTick(ids, '전체 테스트');
		await flushMicrotasks();
		expect(maxInFlight).toBe(4);
		expect(state.bulkProgress?.total).toBe(6);
		while (resolvers.length > 0) {
			resolvers.shift()?.();
			await flushMicrotasks();
		}
		expect(await runAll).toBe(true);
		expect(called).toEqual(ids);
		expect(state.bulkProgress).toBeNull();
		expect(state.actionBusy).toBe(false);
		expect(notices).toEqual(['전체 테스트: 6명 하루 갱신 완료']);

		called.length = 0;
		notices.length = 0;
		cancelAfterFirst = true;
		const runCancelled = state.triggerBulkTick(ids, '중단 테스트');
		await flushMicrotasks();
		while (resolvers.length > 0) {
			resolvers.shift()?.();
			await flushMicrotasks();
		}
		expect(await runCancelled).toBe(false);
		expect(called.length).toBeLessThan(ids.length);
		expect(state.bulkProgress).toBeNull();
		expect(notices[0]).toContain('(중단됨)');
	});
});
