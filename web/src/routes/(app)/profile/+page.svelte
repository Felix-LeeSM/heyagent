<script lang="ts">
import ProfileScreen from '#lib/screens/ProfileScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail } = getAppContext();
</script>

{#if mail.account}
	<ProfileScreen
		admin={mail.account.admin}
		unreadNotices={mail.unreadNotices}
		onOpenAlerts={() => void goto('/notifications')}
		onOpenNotes={() => void goto('/notes')}
		onOpenAdmin={() => void goto('/admin')}
		onOpenWorld={() => void goto('/admin/world')}
		onOpenLanding={() => void goto('/landing')}
		onEditingChange={(editing) => {
			mail.editingProfile = editing;
		}}
		onLogout={async () => {
			if (await mail.logout()) {
				void goto('/login', { replaceState: true });
			}
		}}
	/>
{/if}
