<script lang="ts">
import type { Snippet } from 'svelte';
import { cn } from '#lib/ui/cn.ts';
import { type ButtonSize, type ButtonVariant, buttonVariants } from '../button/button.svelte';

interface Props {
	accept?: string;
	multiple?: boolean;
	disabled?: boolean;
	ariaLabel?: string;
	variant?: ButtonVariant;
	size?: ButtonSize;
	class?: string;
	onFiles: (files: File[]) => void;
	children?: Snippet;
}

let {
	accept,
	multiple = false,
	disabled = false,
	ariaLabel,
	variant = 'secondary',
	size = 'default',
	class: className,
	onFiles,
	children
}: Props = $props();

let inputEl = $state<HTMLInputElement | null>(null);

function handleChange(event: Event): void {
	const input = event.currentTarget as HTMLInputElement;
	const list = Array.from(input.files ?? []);
	input.value = '';
	if (list.length > 0) {
		onFiles(list);
	}
}
</script>

<span data-slot="file-trigger" class="inline-flex">
	<input
		bind:this={inputEl}
		type="file"
		{accept}
		{multiple}
		{disabled}
		tabindex="-1"
		aria-hidden="true"
		class="sr-only"
		onchange={handleChange}
	/>
	<button
		type="button"
		aria-label={ariaLabel}
		{disabled}
		class={cn(buttonVariants({ variant, size }), className)}
		onclick={() => inputEl?.click()}
	>
		{@render children?.()}
	</button>
</span>
