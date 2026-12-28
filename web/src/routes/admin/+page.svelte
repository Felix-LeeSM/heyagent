<script lang="ts">
import AdminDashboardScreen from '#lib/screens/AdminDashboardScreen.svelte';
import { getAdminContext } from './context.ts';

const { logout } = getAdminContext();
</script>

<AdminDashboardScreen onLogout={() => void logout()} />
