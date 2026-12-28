<script lang="ts">
import AdminPersonaDetailScreen from '#lib/screens/AdminPersonaDetailScreen.svelte';
import { page } from '$app/state';
import { getAdminContext } from '../context.ts';

const { logout } = getAdminContext();
const initialPersonaId = $derived(page.url.searchParams.get('id') ?? '');
</script>

<AdminPersonaDetailScreen {initialPersonaId} onLogout={() => void logout()} />
