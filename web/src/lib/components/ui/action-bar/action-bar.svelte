<script lang="ts">
import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';
import { cn } from '#lib/ui/cn.ts';

type Props = HTMLAttributes<HTMLElement> & {
	position?: 'top' | 'bottom';
	children: Snippet;
};

let { position = 'top', class: className, children, ...restProps }: Props = $props();
</script>

<header
	data-slot="action-bar"
	data-position={position}
	class={cn(
		'sticky z-10 flex shrink-0 items-center justify-between gap-2 bg-canvas px-4 py-2.5',
		position === 'top' ? 'top-0 border-b border-hairline' : 'bottom-0 border-t border-hairline',
		className
	)}
	{...restProps}
>
	{@render children()}
</header>
