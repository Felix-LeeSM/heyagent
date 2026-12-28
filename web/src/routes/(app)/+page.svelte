<script lang="ts">
import LandingScreen from '#lib/screens/LandingScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from './context.ts';

const { mail } = getAppContext();
</script>

<LandingScreen
	pending={mail.pending}
	ready={mail.ready}
	error={mail.error}
	onStart={() => {
		mail.error = '';
		void goto('/login');
	}}
	onLogin={async () => {
		if (await mail.login()) {
			void goto('/inbox', { replaceState: true });
		}
	}}
/>
