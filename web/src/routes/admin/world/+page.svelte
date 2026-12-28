<script lang="ts">
import { adminPathFor } from '#lib/domain/routes.ts';
import WorldTimelineScreen from '#lib/screens/WorldTimelineScreen.svelte';
import { goto } from '$app/navigation';
import { getAdminContext } from '../context.ts';

const { logout } = getAdminContext();
</script>

<WorldTimelineScreen
	onNavigate={(view, personaId) => void goto(adminPathFor(view, personaId))}
	onLogout={() => void logout()}
/>
