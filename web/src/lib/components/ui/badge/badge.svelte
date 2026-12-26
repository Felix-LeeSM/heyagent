<script lang="ts" module>
import type { VariantProps } from 'tailwind-variants';
import { tv } from '#lib/ui/cn.ts';

export const badgeVariants = tv({
	base: 'inline-flex shrink-0 items-center gap-1 whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-bold',
	variants: {
		tone: {
			neutral: 'bg-tile text-ink-2',
			accent: 'bg-accent-soft text-accent',
			info: 'bg-info-bg text-info-ink',
			ok: 'bg-ok-bg text-ok-ink',
			warn: 'bg-confirm-bg text-confirm-ink',
			danger: 'bg-error-bg text-error-ink',
			outline: 'border border-border bg-card text-ink-2'
		}
	},
	defaultVariants: {
		tone: 'neutral'
	}
});

export type BadgeTone = VariantProps<typeof badgeVariants>['tone'];
</script>

<script lang="ts">
import type { HTMLAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

type Props = WithElementRef<HTMLAttributes<HTMLSpanElement>> & {
	tone?: BadgeTone;
};

let { class: className, tone = 'neutral', ref = $bindable(null), children, ...restProps }: Props =
	$props();
</script>

<span
	bind:this={ref}
	data-slot="badge"
	class={cn(badgeVariants({ tone }), className)}
	{...restProps}
>
	{@render children?.()}
</span>
