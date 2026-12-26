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

<div bind:this={ref} data-slot="card-title" class={cn('text-body font-bold text-ink-1', className)} {...restProps}>
	{@render children?.()}
</div>
