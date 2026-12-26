<script lang="ts">
import { fly } from 'svelte/transition';
import { motionDuration } from '#lib/ui/motion.ts';
import ToastLayer from './ToastLayer.svelte';

interface Props {
	text: string | null;
	seq: number;
	raiseKey: unknown;
}

let { text, seq, raiseKey }: Props = $props();
</script>

<ToastLayer {raiseKey}>
	{#if text}
		{#key seq}
			<div
				data-slot="toast-host"
				role="status"
				aria-live="polite"
				class="pointer-events-none fixed inset-x-4 bottom-20 z-50 mx-auto max-w-sm rounded-panel bg-toast-card-bg px-3.5 py-2.5 text-center text-caption font-bold text-toast-card-ink shadow-toast"
				in:fly={{ y: 12, duration: motionDuration(180) }}
				out:fly={{ y: 8, duration: motionDuration(140) }}
			>
				{text}
			</div>
		{/key}
	{/if}
</ToastLayer>
