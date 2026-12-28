<script lang="ts">
import { LoaderCircle } from '@lucide/svelte';
import { cn } from '#lib/ui/cn.ts';

interface Props {
	label?: string;
	branded?: boolean;
	class?: string;
}

let { label = '확인하는 중…', branded = false, class: className }: Props = $props();
</script>

<div
	data-slot="loading-state"
	role="status"
	aria-live="polite"
	class={cn(
		branded
			? 'flex min-h-0 flex-1 flex-col items-center justify-center gap-3 px-6 text-center'
			: 'flex flex-col items-center justify-center gap-2 py-14 text-center',
		className
	)}
>
	{#if branded}
		<p class="pp-serif text-title font-bold tracking-tight text-ink-1">Hey Agent</p>
	{/if}
	<LoaderCircle size={branded ? 22 : 18} strokeWidth={2} class="motion-safe:animate-spin text-accent" aria-hidden="true" />
	<p class="text-caption text-ink-3">{label}</p>
</div>
