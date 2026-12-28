import { getContext, setContext } from 'svelte';

export type AdminContext = {
	logout: () => Promise<void>;
};

const ADMIN_CONTEXT_KEY = Symbol('heyagent-admin');

export function setAdminContext(context: AdminContext): void {
	setContext(ADMIN_CONTEXT_KEY, context);
}

export function getAdminContext(): AdminContext {
	return getContext<AdminContext>(ADMIN_CONTEXT_KEY);
}
