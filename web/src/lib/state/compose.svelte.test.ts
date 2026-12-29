import { describe, expect, it } from 'vitest';
import { createComposeState } from './compose.svelte.ts';

function createFakeFile(name: string): File {
	return new File(['img'], name, { type: 'image/jpeg' });
}

function setup(overrides: Partial<Parameters<typeof createComposeState>[0]> = {}) {
	const drafts = new Map<string, string>();
	const revoked: string[] = [];
	const notifications: string[] = [];
	const draftChanges: boolean[] = [];
	let urlSeq = 0;
	let sentCalls = 0;
	let afterSendCalls = 0;

	const state = createComposeState({
		loadDraft: (accountId, personaId) => drafts.get(`${accountId}:${personaId}`) ?? '',
		saveDraft: (accountId, personaId, text) => {
			if (!text) {
				drafts.delete(`${accountId}:${personaId}`);
				return false;
			}
			drafts.set(`${accountId}:${personaId}`, text);
			return true;
		},
		resizeImage: () => Promise.resolve(new Blob(['resized'], { type: 'image/jpeg' })),
		sendLetter: () => Promise.resolve({ ok: true, error: '' }),
		notify: (msg) => {
			notifications.push(msg);
		},
		onDraftChange: (saved) => {
			draftChanges.push(saved);
		},
		onAfterSend: () => {
			afterSendCalls += 1;
		},
		onSent: () => {
			sentCalls += 1;
			return Promise.resolve();
		},
		createObjectUrl: () => `blob:test-${++urlSeq}`,
		revokeObjectUrl: (url) => {
			revoked.push(url);
		},
		...overrides
	});

	return {
		state,
		drafts,
		revoked,
		notifications,
		draftChanges,
		get sentCalls() {
			return sentCalls;
		},
		get afterSendCalls() {
			return afterSendCalls;
		}
	};
}

describe('state/compose', () => {
	it('loads target draft and revokes previous photo URLs when target changes', async () => {
		const ctx = setup();
		ctx.drafts.set('1:haruka', '하루카 초안');
		ctx.drafts.set('1:ben', 'Ben draft');

		ctx.state.syncTarget(1, 'haruka');
		expect(ctx.state.text).toBe('하루카 초안');
		expect(ctx.state.draftSaved).toBe(true);

		await ctx.state.addFiles([createFakeFile('a.jpg')]);
		expect(ctx.state.photos).toHaveLength(1);
		expect(ctx.state.photos[0].src).toBe('blob:test-1');

		ctx.state.syncTarget(1, 'ben');
		expect(ctx.revoked).toEqual(['blob:test-1']);
		expect(ctx.state.photos).toHaveLength(0);
		expect(ctx.state.text).toBe('Ben draft');
		expect(ctx.state.draftSaved).toBe(true);
		expect(ctx.state.error).toBe('');
	});

	it('enforces two-photo limit and reports error on resize failure', async () => {
		const ctx = setup();
		ctx.state.syncTarget(1, 'haruka');

		await ctx.state.addFiles([createFakeFile('1.jpg'), createFakeFile('2.jpg')]);
		expect(ctx.state.photos).toHaveLength(2);
		expect(ctx.state.canSend).toBe(true);

		await ctx.state.addFiles([createFakeFile('3.jpg')]);
		expect(ctx.state.photos).toHaveLength(2);
		expect(ctx.state.error).toBe('사진은 두 장까지 첨부할 수 있어요.');

		const failCtx = setup({
			resizeImage: () => Promise.reject(new Error('bad image'))
		});
		failCtx.state.syncTarget(1, 'haruka');
		await failCtx.state.addFiles([createFakeFile('bad.jpg')]);
		expect(failCtx.state.photos).toHaveLength(0);
		expect(failCtx.state.error).toContain('사진을 열지 못했어요.');
	});

	it('counts unicode code points and disables send above 2000 characters', () => {
		const ctx = setup();
		ctx.state.syncTarget(1, 'haruka');
		expect(ctx.state.canSend).toBe(false);

		const exact = '😀'.repeat(2000);
		ctx.state.updateText(1, 'haruka', exact);
		expect(ctx.state.count).toBe(2000);
		expect(ctx.state.canSend).toBe(true);
		expect(ctx.state.draftSaved).toBe(true);

		ctx.state.updateText(1, 'haruka', `${exact}가`);
		expect(ctx.state.count).toBe(2001);
		expect(ctx.state.canSend).toBe(false);
	});

	it('clears state and notifies on success while preserving input on failure', async () => {
		let shouldFail = true;
		const ctx = setup({
			sendLetter: () =>
				Promise.resolve(shouldFail ? { ok: false, error: '전송 실패' } : { ok: true, error: '' })
		});
		ctx.state.syncTarget(1, 'haruka');
		ctx.state.updateText(1, 'haruka', '오늘 서울은 추워요');
		await ctx.state.addFiles([createFakeFile('view.jpg')]);

		const failed = await ctx.state.send(1, 'haruka', 'はるか');
		expect(failed).toBe(false);
		expect(ctx.state.error).toBe('전송 실패');
		expect(ctx.state.text).toBe('오늘 서울은 추워요');
		expect(ctx.state.photos).toHaveLength(1);
		expect(ctx.sentCalls).toBe(0);
		expect(ctx.afterSendCalls).toBe(0);

		shouldFail = false;
		const ok = await ctx.state.send(1, 'haruka', 'はるか');
		expect(ok).toBe(true);
		expect(ctx.state.text).toBe('');
		expect(ctx.state.draftSaved).toBe(false);
		expect(ctx.state.photos).toHaveLength(0);
		expect(ctx.revoked).toEqual(['blob:test-1']);
		expect(ctx.notifications).toEqual(['はるか님에게 편지를 보냈어요']);
		expect(ctx.draftChanges.at(-1)).toBe(false);
		expect(ctx.afterSendCalls).toBe(1);
		expect(ctx.sentCalls).toBe(1);
	});

	it('isolates in-flight send when target changes mid-flight', async () => {
		let resolveSend!: (value: { ok: boolean; error: string }) => void;
		const ctx = setup({
			sendLetter: () =>
				new Promise((resolve) => {
					resolveSend = resolve;
				})
		});
		ctx.drafts.set('1:ben', 'Ben draft');
		ctx.state.syncTarget(1, 'haruka');
		ctx.state.updateText(1, 'haruka', 'Haruka draft');
		await ctx.state.addFiles([createFakeFile('h.jpg')]);

		const sending = ctx.state.send(1, 'haruka', 'はるか');
		expect(ctx.state.busy).toBe(true);

		ctx.state.syncTarget(1, 'ben');
		expect(ctx.state.busy).toBe(false);
		expect(ctx.state.text).toBe('Ben draft');
		expect(ctx.state.photos).toHaveLength(0);

		resolveSend({ ok: true, error: '' });
		await sending;

		expect(ctx.state.text).toBe('Ben draft');
		expect(ctx.state.draftSaved).toBe(true);
		expect(ctx.state.error).toBe('');
		expect(ctx.sentCalls).toBe(0);
		expect(ctx.afterSendCalls).toBe(0);
		expect(ctx.notifications).toEqual(['はるか님에게 편지를 보냈어요']);

		// 실패 응답도 새 대상 composer에 에러를 띄우지 않고 토스트로만 알린다.
		ctx.state.syncTarget(1, 'haruka');
		ctx.state.updateText(1, 'haruka', 'Retry');
		const failing = ctx.state.send(1, 'haruka', 'はるか');
		ctx.state.syncTarget(1, 'ben');
		resolveSend({ ok: false, error: '하루카 에러' });
		expect(await failing).toBe(false);
		expect(ctx.state.error).toBe('');
		expect(ctx.state.text).toBe('Ben draft');
		expect(ctx.notifications).toEqual([
			'はるか님에게 편지를 보냈어요',
			'はるか님에게 편지를 보내지 못했어요. 다시 확인해 주세요.'
		]);
	});

	it('ignores stale resize results on target switch and dispose without creating object URLs', async () => {
		let resolveResize!: (blob: Blob) => void;
		let createdUrls = 0;
		const ctx = setup({
			resizeImage: () =>
				new Promise((resolve) => {
					resolveResize = resolve;
				}),
			createObjectUrl: () => `blob:late-${++createdUrls}`
		});
		ctx.state.syncTarget(1, 'haruka');
		const adding = ctx.state.addFiles([createFakeFile('h.jpg')]);
		ctx.state.syncTarget(1, 'ben');
		resolveResize(new Blob(['img'], { type: 'image/jpeg' }));
		await adding;

		expect(ctx.state.photos).toHaveLength(0);
		expect(ctx.state.busy).toBe(false);
		expect(createdUrls).toBe(0);

		const addingBeforeDispose = ctx.state.addFiles([createFakeFile('b.jpg')]);
		ctx.state.dispose();
		resolveResize(new Blob(['img2'], { type: 'image/jpeg' }));
		await addingBeforeDispose;

		expect(ctx.state.photos).toHaveLength(0);
		expect(createdUrls).toBe(0);
	});
});
