<script lang="ts">
import { X } from '@lucide/svelte';
import type { Snippet } from 'svelte';
import { cn } from '#lib/ui/cn.ts';

type Props = {
	class?: string;
	onclick?: () => void;
	onRemove?: () => void;
	removeLabel?: string;
	disabled?: boolean;
	children?: Snippet;
};

let {
	class: className,
	onclick,
	onRemove,
	removeLabel = '삭제',
	disabled = false,
	children
}: Props = $props();
</script>

{#if onRemove}
	<span
		data-slot="chip"
		class={cn(
			'inline-flex min-h-8 max-w-full min-w-0 items-center gap-1 rounded-full border border-accent/25 bg-accent-soft py-0.5 pl-3 pr-1 text-caption font-semibold text-accent',
			disabled && 'opacity-45',
			className
		)}
	>
		<span class="min-w-0 [overflow-wrap:anywhere]">{@render children?.()}</span>
		<button
			type="button"
			{disabled}
			aria-label={removeLabel}
			onclick={onRemove}
			class="inline-flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-full text-accent/80 transition-colors hover:bg-accent hover:text-on-accent focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent active:scale-90 disabled:cursor-not-allowed disabled:opacity-45"
		>
			<X size={12} strokeWidth={2.4} aria-hidden="true" />
		</button>
	</span>
{:else}
	<button
		type="button"
		data-slot="chip"
		{disabled}
		{onclick}
		class={cn(
			'inline-flex min-h-8 max-w-full min-w-0 cursor-pointer items-center rounded-full border border-hairline bg-card px-3.5 py-1 text-caption font-medium text-ink-2 [overflow-wrap:anywhere] transition-colors hover:border-accent hover:bg-accent-soft hover:text-accent focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-45',
			className
		)}
	>
		{@render children?.()}
	</button>
{/if}
