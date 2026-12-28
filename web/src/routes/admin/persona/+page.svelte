<script lang="ts">
import { adminPathFor } from '#lib/domain/routes.ts';
import AdminPersonaDetailScreen from '#lib/screens/AdminPersonaDetailScreen.svelte';
import { replaceState } from '$app/navigation';
import { page } from '$app/state';
import { getAdminContext } from '../context.ts';

const { logout } = getAdminContext();
const initialPersonaId = $derived(page.url.searchParams.get('id') ?? '');

function updateQuery(personaId: string): void {
	replaceState(adminPathFor('persona', personaId), page.state);
}
</script>

<AdminPersonaDetailScreen
	{initialPersonaId}
	onSelectPersona={updateQuery}
	onLogout={() => void logout()}
/>
