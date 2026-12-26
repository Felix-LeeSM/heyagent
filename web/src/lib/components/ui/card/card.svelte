<script lang="ts" module>
import type { VariantProps } from 'tailwind-variants';
import { tv } from '#lib/ui/cn.ts';

export const cardVariants = tv({
	base: 'grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 rounded-[1.25rem] p-3',
	variants: {
		variant: {
			surface: 'bg-card text-card-foreground',
			muted: 'bg-tile text-ink-1',
			bordered: 'border border-border bg-card text-card-foreground'
		}
	},
	defaultVariants: {
		variant: 'surface'
	}
});

export type CardVariant = VariantProps<typeof cardVariants>['variant'];
</script>

<script lang="ts">
import type { HTMLAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

type Props = WithElementRef<HTMLAttributes<HTMLDivElement>> & {
	variant?: CardVariant;
};

let { class: className, variant = 'surface', ref = $bindable(null), children, ...restProps }: Props =
	$props();
</script>

<div
	bind:this={ref}
	data-slot="card"
	class={cn(cardVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
