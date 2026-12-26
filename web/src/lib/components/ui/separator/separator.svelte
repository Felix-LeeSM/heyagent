<script lang="ts">
import { Separator as SeparatorPrimitive } from 'bits-ui';
import { cn } from '#lib/ui/cn.ts';

let {
	ref = $bindable(null),
	class: className,
	orientation = 'horizontal',
	...restProps
}: SeparatorPrimitive.RootProps = $props();
</script>

<SeparatorPrimitive.Root
	bind:ref
	data-slot="separator"
	{orientation}
	class={cn(
		'shrink-0 bg-border',
		orientation === 'horizontal' ? 'h-px w-full' : 'h-full w-px',
		className
	)}
	{...restProps}
/>
