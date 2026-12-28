<script lang="ts">
import SavedNotesScreen from '#lib/screens/SavedNotesScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail } = getAppContext();
</script>

<SavedNotesScreen
	personaNames={mail.personaNames}
	unreadNotices={mail.unreadNotices}
	onOpenAlerts={() => void goto('/notifications')}
/>
