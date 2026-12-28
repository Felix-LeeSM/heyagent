import { getContext, setContext } from 'svelte';
import type { createMailboxState } from '#lib/state/mailbox.svelte.ts';

export type AppContext = {
	mail: ReturnType<typeof createMailboxState>;
	goBackOr: (fallback: string) => void;
};

const APP_CONTEXT_KEY = Symbol('heyagent-app');

export function setAppContext(context: AppContext): void {
	setContext(APP_CONTEXT_KEY, context);
}

export function getAppContext(): AppContext {
	return getContext<AppContext>(APP_CONTEXT_KEY);
}
