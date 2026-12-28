<script lang="ts">
import { partnerPath } from '#lib/domain/routes.ts';
import PoolScreen from '#lib/screens/PoolScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail } = getAppContext();
</script>

<PoolScreen
	people={mail.people}
	activeChatIds={mail.activeChatIds}
	clockIso={mail.clockIso}
	unreadNotices={mail.unreadNotices}
	onOpenAlerts={() => void goto('/notifications')}
	onSelect={(person) => void goto(partnerPath(person.id))}
/>
