<script lang="ts">
import LoginScreen from '#lib/screens/LoginScreen.svelte';
import { goto } from '$app/navigation';
import { getAppContext } from '../context.ts';

const { mail } = getAppContext();
</script>

<LoginScreen
	code={mail.code}
	recovery={mail.recovery}
	ready={mail.ready}
	pending={mail.pending}
	error={mail.error}
	onBack={() => {
		mail.code = '';
		mail.recovery = false;
		mail.error = '';
		void goto('/landing');
	}}
	onPasskey={async () => {
		if (await mail.login()) {
			void goto('/inbox', { replaceState: true });
		}
	}}
	onPreviewCode={(trimmed) => mail.previewManualCode(trimmed)}
	onClearCode={() => {
		mail.code = '';
		mail.recovery = false;
		mail.error = '';
	}}
/>
