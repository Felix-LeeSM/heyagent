<script lang="ts">
import { X } from '@lucide/svelte';
import type { Snippet } from 'svelte';
import { fly } from 'svelte/transition';
import { Button } from '#lib/components/ui/button/index.ts';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import { motionDuration } from '#lib/ui/motion.ts';

type Heading = { title: string; label?: never } | { label: string; title?: never };

type Props = Heading & {
	open: boolean;
	busy?: boolean;
	subtitle?: string;
	closeLabel?: string;
	fallbackFocus?: HTMLElement;
	onClose: () => void;
	badge?: Snippet;
	actions?: Snippet;
	children: Snippet;
};

let {
	open,
	busy = false,
	subtitle,
	closeLabel,
	fallbackFocus,
	title,
	label,
	onClose,
	badge,
	actions,
	children
}: Props = $props();

const titleId = $props.id();
let body = $state<HTMLElement>();
let dragY = $state(0);
let startY: number | null = null;
let atTop = true;

function handleStart(event: TouchEvent | PointerEvent): void {
	if (busy) {
		return;
	}
	if ('pointerType' in event && event.pointerType === 'touch') {
		return;
	}
	if ('button' in event && event.button > 0) {
		return;
	}
	const target = event.target as HTMLElement | null;
	if (target?.closest('input, textarea, select')) {
		return;
	}
	// 본문을 맨 위까지 올린 상태에서만 끌어내려 닫는다
	atTop = (body?.scrollTop ?? 0) <= 2;
	const pt = 'touches' in event && event.touches[0] ? event.touches[0] : (event as PointerEvent);
	startY = pt.clientY;
}

function handleMove(event: TouchEvent | PointerEvent): void {
	if ('pointerType' in event && event.pointerType === 'touch') {
		return;
	}
	if (startY === null || !atTop) {
		return;
	}
	const pt = 'touches' in event && event.touches[0] ? event.touches[0] : (event as PointerEvent);
	const dy = pt.clientY - startY;
	if (dy > 6) {
		dragY = Math.min(340, dy);
		if (event.cancelable) {
			event.preventDefault();
		}
	} else if (dy <= 0 && dragY > 0) {
		dragY = 0;
	}
}

function handleEnd(): void {
	if (startY === null) {
		return;
	}
	const shouldClose = dragY > 72;
	dragY = 0;
	startY = null;
	if (shouldClose) {
		onClose();
	}
}
</script>

<ModalDialog
	{open}
	label={title ?? label ?? ''}
	labelledBy={title ? titleId : undefined}
	{fallbackFocus}
	{onClose}
	placement="bottom"
>
	<div
		data-slot="sheet"
		class="sheet-panel relative flex max-h-[86%] w-full min-w-0 translate-y-(--drag-y) touch-pan-y flex-col overflow-hidden rounded-t-sheet bg-card lg:mx-auto lg:max-w-xl {dragY > 0
			? 'transition-none'
			: ''}"
		style="--drag-y: {dragY}px"
		role="presentation"
		in:fly={{ y: 120, duration: motionDuration(230), opacity: 1 }}
		out:fly={{ y: 120, duration: motionDuration(170), opacity: 0.4 }}
		ontouchstart={handleStart}
		ontouchmove={handleMove}
		ontouchend={handleEnd}
		onpointerdown={handleStart}
		onpointermove={handleMove}
		onpointerup={handleEnd}
		onpointercancel={handleEnd}
	>
		<div class="shrink-0 border-b border-hairline px-4 pt-3 pb-2.5">
			<div class="mx-auto mb-2 h-1 w-9 rounded-full bg-hairline" aria-hidden="true"></div>
			{#if title}
				<div class="flex min-w-0 items-center justify-between gap-2">
					<div class="flex min-w-0 flex-1 flex-col gap-0.5">
						<div class="flex min-w-0 items-center gap-2">
							{#if badge}
								{@render badge()}
							{/if}
							<h2 id={titleId} class="truncate text-title font-bold text-ink-1">{title}</h2>
						</div>
						{#if subtitle}
							<p class="truncate text-micro text-ink-3 tnum">{subtitle}</p>
						{/if}
					</div>
					<Button
						variant="ghost"
						size="icon"
						class="-mr-2 shrink-0"
						aria-label={closeLabel ?? `${title} 닫기`}
						disabled={busy}
						onclick={onClose}
					>
						<X size={18} strokeWidth={2.2} aria-hidden="true" />
					</Button>
				</div>
			{/if}
		</div>
		<div
			class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-x-hidden overflow-y-auto overscroll-contain px-4 pt-3 {actions
				? 'pb-4'
				: 'pb-[calc(24px+env(safe-area-inset-bottom))]'}"
			bind:this={body}
		>
			{@render children()}
		</div>
		{#if actions}
			<div class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-4 pt-2.5 pb-[calc(14px+env(safe-area-inset-bottom))]">
				{@render actions()}
			</div>
		{/if}
	</div>
</ModalDialog>
