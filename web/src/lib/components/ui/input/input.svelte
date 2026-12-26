<script lang="ts">
import type { HTMLInputAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

let {
	ref = $bindable(null),
	value = $bindable(),
	class: className,
	type = 'text',
	...restProps
}: WithElementRef<HTMLInputAttributes, HTMLInputElement> = $props();
</script>

<input
	bind:this={ref}
	data-slot="input"
	{type}
	class={cn(
		'min-h-11 w-full min-w-0 rounded-tile border border-input bg-card px-3 py-2 text-body text-foreground transition-colors placeholder:text-ink-3 focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-0 disabled:cursor-default disabled:opacity-50',
		className
	)}
	bind:value
	{...restProps}
/>
