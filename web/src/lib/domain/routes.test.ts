import { describe, expect, it } from 'vitest';
import {
	adminPathFor,
	isPublicAppPath,
	PRIMARY_TABS,
	partnerPath,
	resolveAppRedirect,
	tabDirection,
	tabForPath,
	threadPath
} from './routes.ts';

describe('domain/routes', () => {
	it('defines the four primary tabs in navigation order', () => {
		expect(PRIMARY_TABS).toEqual([
			{ path: '/inbox', label: '우편함' },
			{ path: '/pool', label: '펜팔 찾기' },
			{ path: '/notes', label: '표현 노트' },
			{ path: '/profile', label: '내 프로필' }
		]);
	});

	it.each([
		['/inbox', '우편함'],
		['/inbox/', '우편함'],
		['/pool', '펜팔 찾기'],
		['/notes', '표현 노트'],
		['/profile/', '내 프로필'],
		['/pool/haruka', null],
		['/threads/haruka', null],
		['/notifications', null],
		['/', null],
		['/login', null]
	])('maps pathname %s to tab %s', (pathname, expected) => {
		expect(tabForPath(pathname)).toBe(expected);
	});

	it.each([
		['/inbox', '/pool', 1],
		['/inbox', '/profile/', 1],
		['/profile', '/inbox', -1],
		['/notes/', '/pool', -1],
		['/inbox', '/inbox', 0],
		['/inbox', '/notifications', 0],
		[null, '/inbox', 0],
		['/inbox', null, 0]
	])('computes tabDirection(%s, %s) = %s', (fromPath, toPath, expected) => {
		expect(tabDirection(fromPath, toPath)).toBe(expected);
	});

	it.each([
		['/', false],
		['/login', true],
		['/login/', true],
		['/landing', true],
		['/inbox', false],
		['/pool/haruka', false],
		['/threads/haruka', false],
		['/notes', false],
		['/notifications', false],
		['/profile', false]
	])('classifies public path %s as %s', (pathname, expected) => {
		expect(isPublicAppPath(pathname)).toBe(expected);
	});

	it.each([
		{
			name: 'does not redirect before session check finishes',
			input: { pathname: '/inbox', ready: false, authenticated: false, hasInviteCode: false },
			expected: null
		},
		{
			name: 'redirects invite code from / to /login',
			input: { pathname: '/', ready: true, authenticated: false, hasInviteCode: true },
			expected: '/login'
		},
		{
			name: 'stays on /login when invite code is present',
			input: { pathname: '/login/', ready: true, authenticated: false, hasInviteCode: true },
			expected: null
		},
		{
			name: 'redirects unauthenticated / to /landing',
			input: { pathname: '/', ready: true, authenticated: false, hasInviteCode: false },
			expected: '/landing'
		},
		{
			name: 'redirects unauthenticated protected route to /landing',
			input: { pathname: '/inbox', ready: true, authenticated: false, hasInviteCode: false },
			expected: '/landing'
		},
		{
			name: 'redirects unauthenticated dynamic thread route to /landing',
			input: {
				pathname: '/threads/haruka',
				ready: true,
				authenticated: false,
				hasInviteCode: false
			},
			expected: '/landing'
		},
		{
			name: 'allows unauthenticated public routes',
			input: { pathname: '/landing', ready: true, authenticated: false, hasInviteCode: false },
			expected: null
		},
		{
			name: 'redirects authenticated user with invite code to /login',
			input: { pathname: '/inbox', ready: true, authenticated: true, hasInviteCode: true },
			expected: '/login'
		},
		{
			name: 'redirects authenticated user on / to /inbox',
			input: { pathname: '/', ready: true, authenticated: true, hasInviteCode: false },
			expected: '/inbox'
		},
		{
			name: 'redirects authenticated user on /login to /inbox',
			input: { pathname: '/login', ready: true, authenticated: true, hasInviteCode: false },
			expected: '/inbox'
		},
		{
			name: 'allows authenticated user on /landing preview',
			input: { pathname: '/landing', ready: true, authenticated: true, hasInviteCode: false },
			expected: null
		},
		{
			name: 'allows authenticated user on /threads/haruka',
			input: {
				pathname: '/threads/haruka',
				ready: true,
				authenticated: true,
				hasInviteCode: false
			},
			expected: null
		}
	])('resolveAppRedirect: $name', ({ input, expected }) => {
		expect(resolveAppRedirect(input)).toBe(expected);
	});

	it('encodes persona IDs in dynamic and admin paths', () => {
		expect(threadPath('haruka')).toBe('/threads/haruka');
		expect(threadPath('a/b c')).toBe('/threads/a%2Fb%20c');
		expect(partnerPath('haruka')).toBe('/pool/haruka');
		expect(partnerPath('a/b c')).toBe('/pool/a%2Fb%20c');
		expect(adminPathFor('dashboard')).toBe('/admin');
		expect(adminPathFor('world')).toBe('/admin/world');
		expect(adminPathFor('persona')).toBe('/admin/persona');
		expect(adminPathFor('persona', 'a/b c')).toBe('/admin/persona?id=a%2Fb%20c');
	});
});
