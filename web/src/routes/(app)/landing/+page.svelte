<script lang="ts">
import LandingScreen from '#lib/screens/LandingScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail, goBackOr } = getAppContext();
</script>

<LandingScreen
	preview={Boolean(mail.account)}
	pending={mail.pending}
	ready={mail.ready}
	error={mail.error}
	onStart={() => void goto(mail.account ? '/profile' : '/login')}
	onBack={() => goBackOr('/profile')}
	onLogin={async () => {
		if (await mail.login()) {
			void goto('/inbox', { replaceState: true });
		}
	}}
/>
