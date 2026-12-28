<script lang="ts">
import WorldTimelineScreen from '#lib/screens/WorldTimelineScreen.svelte';
import { getAdminContext } from '../context.ts';

const { logout } = getAdminContext();
</script>

<WorldTimelineScreen onLogout={() => void logout()} />
