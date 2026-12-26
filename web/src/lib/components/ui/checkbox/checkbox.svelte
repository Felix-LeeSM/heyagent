<script lang="ts">
import type { HTMLInputAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

let {
	ref = $bindable(null),
	checked = $bindable(false),
	class: className,
	...restProps
}: WithElementRef<Omit<HTMLInputAttributes, 'type'>, HTMLInputElement> = $props();
</script>

<input
	bind:this={ref}
	type="checkbox"
	data-slot="checkbox"
	bind:checked
	class={cn(
		'size-4 shrink-0 cursor-pointer rounded border border-input accent-accent focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-2 disabled:cursor-default disabled:opacity-50',
		className
	)}
	{...restProps}
/>
