<script lang="ts">
import { threadPath } from '#lib/domain/routes.ts';
import InboxScreen from '#lib/screens/InboxScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail } = getAppContext();
</script>

{#if mail.account}
	<InboxScreen
		admin={mail.account.admin}
		error={mail.error}
		unreadNotices={mail.unreadNotices}
		inboxCards={mail.inboxCards}
		draftCards={mail.draftCards}
		onOpenAlerts={() => void goto('/notifications')}
		onOpenAdmin={() => void goto('/admin')}
		onOpenPool={() => void goto('/pool')}
		onSelectPersona={(person) => void goto(threadPath(person.id))}
		onSelectThread={(personaId) => void goto(threadPath(personaId))}
	/>
{/if}
