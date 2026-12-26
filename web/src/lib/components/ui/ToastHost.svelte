<script lang="ts">
import { fly } from 'svelte/transition';
import { motionDuration } from '#lib/ui/motion.ts';
import ToastLayer from './ToastLayer.svelte';

interface Props {
	text: string | null;
	seq: number;
	raiseKey: unknown;
	position?: 'top' | 'bottom';
}

let { text, seq, raiseKey, position = 'top' }: Props = $props();
</script>

<ToastLayer {raiseKey}>
	{#if text}
		{#key seq}
			<div
				class="pointer-events-none absolute inset-x-0 z-50 flex justify-center px-4 {position ===
				'top'
					? 'top-3'
					: 'bottom-20'}"
			>
				<div
					data-slot="toast-host"
					role="status"
					aria-live="polite"
					class="max-w-sm rounded-panel bg-toast-card-bg px-3.5 py-2.5 text-center text-caption font-bold text-toast-card-ink shadow-toast"
					in:fly={{ y: position === 'top' ? -12 : 12, duration: motionDuration(180) }}
					out:fly={{ y: position === 'top' ? -8 : 8, duration: motionDuration(140) }}
				>
					{text}
				</div>
			</div>
		{/key}
	{/if}
</ToastLayer>
