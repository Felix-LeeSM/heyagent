export const DRAFT_KEY_PREFIX = 'heyagent:draft:';

export function draftStorageKey(accountId: number, personaId: string): string {
	if (!Number.isInteger(accountId) || accountId <= 0 || !personaId) {
		return '';
	}
	return `${DRAFT_KEY_PREFIX}${accountId}:${personaId}`;
}

export function parseAccountDraftKey(accountId: number, key: string): string | null {
	if (!Number.isInteger(accountId) || accountId <= 0) {
		return null;
	}
	const prefix = `${DRAFT_KEY_PREFIX}${accountId}:`;
	if (!key.startsWith(prefix)) {
		return null;
	}
	const personaId = key.slice(prefix.length);
	return personaId || null;
}

export function isAnyDraftKey(key: string): boolean {
	return key.startsWith(DRAFT_KEY_PREFIX);
}

export function shouldPersistDraft(text: string): boolean {
	return text.trim().length > 0;
}

export function normalizeStoredDraft(raw: string | null | undefined): string {
	if (typeof raw !== 'string') {
		return '';
	}
	return shouldPersistDraft(raw) ? raw : '';
}

export function draftPreviewLine(text: string): string {
	return text.replace(/\s+/g, ' ').trim();
}
