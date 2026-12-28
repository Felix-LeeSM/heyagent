<script lang="ts">
import { threadPath } from '#lib/domain/routes.ts';
import NotificationsScreen from '#lib/screens/NotificationsScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail, goBackOr } = getAppContext();
</script>

<NotificationsScreen
	personaNames={mail.personaNames}
	onBack={() => {
		void mail.loadAlertsCount();
		goBackOr('/inbox');
	}}
	onOpenThread={(personaId) => void goto(threadPath(personaId))}
	onChange={(count) => {
		mail.unreadNotices = count;
	}}
/>
