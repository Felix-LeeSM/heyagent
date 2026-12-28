<script lang="ts">
import { adminPathFor } from '#lib/domain/routes.ts';
import AdminDashboardScreen from '#lib/screens/AdminDashboardScreen.svelte';
import { goto } from '$app/navigation';
import { getAdminContext } from './context.ts';

const { logout } = getAdminContext();
</script>

<AdminDashboardScreen
	onNavigate={(view, personaId) => void goto(adminPathFor(view, personaId))}
	onLogout={() => void logout()}
/>
