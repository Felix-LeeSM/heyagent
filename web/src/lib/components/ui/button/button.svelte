<script lang="ts" module>
import type { VariantProps } from 'tailwind-variants';
import { tv } from '#lib/ui/cn.ts';

export const buttonVariants = tv({
	base: 'inline-flex shrink-0 items-center justify-center gap-1.5 whitespace-nowrap cursor-pointer select-none transition-colors focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-2 disabled:cursor-default disabled:opacity-45',
	variants: {
		variant: {
			default:
				'rounded-lg border-0 bg-primary text-primary-foreground font-bold hover:bg-accent-hover',
			secondary: 'rounded-lg border-0 bg-secondary text-ink-2 font-bold hover:text-ink-1',
			soft: 'rounded-lg border-0 bg-accent-soft text-accent font-bold hover:bg-tile',
			outline: 'rounded-lg border border-border bg-card text-ink-1 font-bold hover:bg-tile',
			ghost:
				'rounded-lg border-0 bg-transparent text-ink-2 font-bold hover:bg-tile hover:text-ink-1',
			destructive: 'rounded-lg border-0 bg-error-bg text-error-ink font-bold hover:opacity-90',
			confirm: 'rounded-lg border-0 bg-confirm-bg text-confirm-ink font-bold hover:opacity-90',
			unstyled: 'border-0 bg-transparent p-0 text-inherit font-normal text-left whitespace-normal'
		},
		size: {
			default: 'min-h-11 min-w-11 px-3.5 text-caption',
			sm: 'min-h-9 px-3 text-xs',
			mini: 'relative h-7 px-2.5 text-xs after:absolute after:-inset-y-2 after:-inset-x-1 after:content-[""]',
			text: 'relative h-7 px-1.5 text-caption after:absolute after:-inset-y-2 after:-inset-x-1 after:content-[""]',
			icon: 'size-11 rounded-xl p-0',
			pill: 'min-h-9 rounded-full px-3 text-xs',
			none: ''
		}
	},
	defaultVariants: {
		variant: 'default',
		size: 'default'
	}
});

export type ButtonVariant = VariantProps<typeof buttonVariants>['variant'];
export type ButtonSize = VariantProps<typeof buttonVariants>['size'];
</script>

<script lang="ts">
import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
import { cn, type WithElementRef } from '#lib/ui/cn.ts';

type Props = WithElementRef<HTMLButtonAttributes> &
	WithElementRef<HTMLAnchorAttributes> & {
		variant?: ButtonVariant;
		size?: ButtonSize;
	};

let {
	class: className,
	variant = 'default',
	size = 'default',
	ref = $bindable(null),
	href = undefined,
	type = 'button',
	disabled,
	onclick,
	children,
	...restProps
}: Props = $props();
</script>

{#if href}
	<a
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		href={disabled ? undefined : href}
		aria-disabled={disabled}
		tabindex={disabled ? -1 : undefined}
		onclick={(event) => {
			if (disabled) {
				event.preventDefault();
				return;
			}
			onclick?.(event);
		}}
		{...restProps}
	>
		{@render children?.()}
	</a>
{:else}
	<button
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		{type}
		{disabled}
		{onclick}
		{...restProps}
	>
		{@render children?.()}
	</button>
{/if}
