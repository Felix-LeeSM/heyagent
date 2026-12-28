export const PRIMARY_TABS = [
	{ path: '/inbox', label: '우편함' },
	{ path: '/pool', label: '펜팔 찾기' },
	{ path: '/notes', label: '표현 노트' },
	{ path: '/profile', label: '내 프로필' }
] as const;

export type PrimaryTabLabel = (typeof PRIMARY_TABS)[number]['label'];

function normalizePath(pathname: string): string {
	if (pathname.length > 1 && pathname.endsWith('/')) {
		return pathname.slice(0, -1);
	}
	return pathname || '/';
}

export function tabForPath(pathname: string): PrimaryTabLabel | null {
	const normalized = normalizePath(pathname);
	const matched = PRIMARY_TABS.find((tab) => tab.path === normalized);
	return matched ? matched.label : null;
}

export function tabDirection(fromPath: string | null, toPath: string | null): -1 | 0 | 1 {
	if (!fromPath || !toPath) {
		return 0;
	}
	const fromNormalized = normalizePath(fromPath);
	const toNormalized = normalizePath(toPath);
	const fromIdx = PRIMARY_TABS.findIndex((tab) => tab.path === fromNormalized);
	const toIdx = PRIMARY_TABS.findIndex((tab) => tab.path === toNormalized);
	if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) {
		return 0;
	}
	return toIdx > fromIdx ? 1 : -1;
}

export function isPublicAppPath(pathname: string): boolean {
	const normalized = normalizePath(pathname);
	return normalized === '/' || normalized === '/login' || normalized === '/landing';
}

export function resolveAppRedirect(input: {
	pathname: string;
	ready: boolean;
	authenticated: boolean;
	hasInviteCode: boolean;
}): string | null {
	if (!input.ready) {
		return null;
	}
	const normalized = normalizePath(input.pathname);
	if (input.hasInviteCode) {
		return normalized === '/login' ? null : '/login';
	}
	if (!input.authenticated) {
		return isPublicAppPath(normalized) ? null : '/';
	}
	return normalized === '/' || normalized === '/login' ? '/inbox' : null;
}

export function threadPath(personaId: string): string {
	return `/threads/${encodeURIComponent(personaId)}`;
}

export function partnerPath(personaId: string): string {
	return `/pool/${encodeURIComponent(personaId)}`;
}

export function adminPathFor(view: 'dashboard' | 'world' | 'persona', personaId?: string): string {
	if (view === 'world') {
		return '/admin/world';
	}
	if (view === 'persona') {
		return personaId ? `/admin/persona?id=${encodeURIComponent(personaId)}` : '/admin/persona';
	}
	return '/admin';
}
