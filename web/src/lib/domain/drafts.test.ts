import { describe, expect, it } from 'vitest';
import {
	draftPreviewLine,
	draftStorageKey,
	isAnyDraftKey,
	normalizeStoredDraft,
	parseAccountDraftKey,
	shouldPersistDraft
} from './drafts.ts';

describe('편지 초안 순수 규칙', () => {
	it('계정과 상대 ID로 격리된 저장 키를 만든다', () => {
		expect(draftStorageKey(1, 'haruka')).toBe('heyagent:draft:1:haruka');
		expect(draftStorageKey(0, 'haruka')).toBe('');
		expect(draftStorageKey(-1, 'haruka')).toBe('');
		expect(draftStorageKey(1.5, 'haruka')).toBe('');
		expect(draftStorageKey(1, '')).toBe('');
	});

	it('자기 계정의 초안 키만 파싱한다', () => {
		expect(parseAccountDraftKey(1, 'heyagent:draft:1:haruka')).toBe('haruka');
		expect(parseAccountDraftKey(1, 'heyagent:draft:2:haruka')).toBeNull();
		expect(parseAccountDraftKey(1, 'heyagent:draft:10:haruka')).toBeNull();
		expect(parseAccountDraftKey(1, 'heyagent:draft:1:')).toBeNull();
		expect(parseAccountDraftKey(0, 'heyagent:draft:0:haruka')).toBeNull();
	});

	it('초안 키 여부를 판별한다', () => {
		expect(isAnyDraftKey('heyagent:draft:1:haruka')).toBe(true);
		expect(isAnyDraftKey('other:key')).toBe(false);
	});

	it('공백만 있는 초안은 저장하지 않고 비운다', () => {
		expect(shouldPersistDraft('')).toBe(false);
		expect(shouldPersistDraft('  \n\t ')).toBe(false);
		expect(shouldPersistDraft('안녕')).toBe(true);
		expect(normalizeStoredDraft(null)).toBe('');
		expect(normalizeStoredDraft('  \n ')).toBe('');
		expect(normalizeStoredDraft('첫 줄\n둘째 줄')).toBe('첫 줄\n둘째 줄');
	});

	it('우편함 미리보기 줄바꿈과 연속 공백을 한 줄로 정리한다', () => {
		expect(draftPreviewLine('첫 줄\n  둘째   줄 ')).toBe('첫 줄 둘째 줄');
		expect(draftPreviewLine('   ')).toBe('');
	});
});
