import { describe, expect, it } from 'vitest';
import {
	clearDraft,
	clearStoredDrafts,
	type DraftStorage,
	readAccountDrafts,
	readDraft,
	writeDraft
} from './drafts.ts';

function fakeStorage(initial: Record<string, string> = {}): DraftStorage {
	const map = new Map<string, string>(Object.entries(initial));
	return {
		get length() {
			return map.size;
		},
		key: (index) => Array.from(map.keys())[index] ?? null,
		getItem: (key) => map.get(key) ?? null,
		setItem: (key, value) => {
			map.set(key, value);
		},
		removeItem: (key) => {
			map.delete(key);
		}
	};
}

function throwingStorage(): DraftStorage {
	const fail = () => {
		throw new Error('blocked');
	};
	return {
		get length() {
			return 0;
		},
		key: fail,
		getItem: fail,
		setItem: fail,
		removeItem: fail
	};
}

describe('편지 초안 저장소 어댑터', () => {
	it('계정과 상대별로 저장·복원·격리하고 비우거나 삭제한다', () => {
		const store = fakeStorage();
		writeDraft(1, 'haruka', '첫 줄\n둘째 줄', store);
		writeDraft(2, 'haruka', '다른 계정 글', store);
		expect(readDraft(1, 'haruka', store)).toBe('첫 줄\n둘째 줄');
		expect(readDraft(2, 'haruka', store)).toBe('다른 계정 글');
		expect(readAccountDrafts(1, store)).toEqual({ haruka: '첫 줄\n둘째 줄' });
		writeDraft(1, 'haruka', '   \n ', store);
		expect(readAccountDrafts(1, store)).toEqual({});
		writeDraft(1, 'ren', '다시 저장', store);
		clearDraft(1, 'ren', store);
		expect(readDraft(1, 'ren', store)).toBe('');
	});

	it('로그아웃 정리 시 초안만 제거하고 예외를 무시한다', () => {
		const store = fakeStorage({ 'theme:tone': 'T1' });
		writeDraft(1, 'haruka', '계정1', store);
		writeDraft(2, 'haruka', '계정2', store);
		clearStoredDrafts(1, store);
		expect(readAccountDrafts(1, store)).toEqual({});
		expect(readAccountDrafts(2, store)).toEqual({ haruka: '계정2' });
		expect(store.getItem('theme:tone')).toBe('T1');
		clearStoredDrafts(undefined, store);
		expect(readAccountDrafts(2, store)).toEqual({});
		const broken = throwingStorage();
		expect(() => writeDraft(1, 'haruka', '글', broken)).not.toThrow();
		expect(readDraft(1, 'haruka', broken)).toBe('');
		expect(readAccountDrafts(1, broken)).toEqual({});
		expect(() => clearStoredDrafts(1, broken)).not.toThrow();
	});
});
