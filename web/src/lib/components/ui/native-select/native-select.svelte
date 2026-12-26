<script lang="ts">
import { ChevronDown } from '@lucide/svelte';
import type { HTMLSelectAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

let {
	ref = $bindable(null),
	value = $bindable(),
	class: className,
	children,
	...restProps
}: WithElementRef<HTMLSelectAttributes, HTMLSelectElement> = $props();
</script>

<div class="relative inline-flex w-full min-w-0 items-center" data-slot="native-select-wrapper">
	<select
		bind:this={ref}
		data-slot="native-select"
		bind:value
		class={cn(
			'min-h-11 w-full min-w-0 appearance-none rounded-tile border border-input bg-card py-2 pr-9 pl-3 text-caption font-medium text-foreground transition-colors focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-0 disabled:cursor-default disabled:opacity-50',
			className
		)}
		{...restProps}
	>
		{@render children?.()}
	</select>
	<ChevronDown
		class="pointer-events-none absolute right-2.5 size-4 text-ink-3"
		aria-hidden="true"
	/>
</div>
