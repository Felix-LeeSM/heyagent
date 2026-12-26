<script lang="ts">
import type { HTMLTextareaAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

let {
	ref = $bindable(null),
	value = $bindable(),
	class: className,
	...restProps
}: WithElementRef<HTMLTextareaAttributes, HTMLTextAreaElement> = $props();
</script>

<textarea
	bind:this={ref}
	data-slot="textarea"
	class={cn(
		'w-full min-w-0 rounded-tile border border-input bg-card px-3 py-2.5 text-body text-foreground transition-colors placeholder:text-ink-3 focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-0 disabled:cursor-default disabled:opacity-50',
		className
	)}
	bind:value
	{...restProps}
></textarea>
