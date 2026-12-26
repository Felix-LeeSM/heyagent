<script lang="ts">
import type { HTMLAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

let {
	class: className,
	ref = $bindable(null),
	children,
	...restProps
}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div bind:this={ref} data-slot="card-content" class={cn('grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2', className)} {...restProps}>
	{@render children?.()}
</div>
