<script lang="ts">
import type { Snippet } from 'svelte';
import { fly } from 'svelte/transition';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import { motionDuration } from '#lib/ui/motion.ts';

// title 을 주면 시트가 제목과 '닫기'를 위에 고정해 그린다. label 만 주는 방식은 제목 줄을 직접 그리는 시트용이다
type Heading = { title: string; label?: never } | { label: string; title?: never };

type Props = Heading & {
	open: boolean;
	busy?: boolean;
	fallbackFocus?: HTMLElement;
	onClose: () => void;
	/** 저장·올리기 같은 주 동작. 시트 아래에 고정돼 본문이 길어도 보인다 */
	actions?: Snippet;
	children: Snippet;
};

let {
	open,
	busy = false,
	fallbackFocus,
	title,
	label,
	onClose,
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
		class="sheet-panel"
		role="presentation"
		in:fly={{ y: 120, duration: motionDuration(240), opacity: 1 }}
		out:fly={{ y: 120, duration: motionDuration(180), opacity: 0.4 }}
		style={dragY > 0 ? `transform:translateY(${dragY}px);transition:none` : ''}
		ontouchstart={handleStart}
		ontouchmove={handleMove}
		ontouchend={handleEnd}
		onpointerdown={handleStart}
		onpointermove={handleMove}
		onpointerup={handleEnd}
		onpointercancel={handleEnd}
	>
		<div class="sheet-top">
			<div class="sheet-handle" aria-hidden="true"></div>
			{#if title}
				<div class="sheet-head">
					<h2 id={titleId} class="sheet-title">{title}</h2>
					<button type="button" class="text-btn sheet-close" disabled={busy} onclick={onClose}>닫기</button>
				</div>
			{/if}
		</div>
		<div class="sheet-body" bind:this={body}>
			{@render children()}
		</div>
		{#if actions}
			<div class="sheet-actions">
				{@render actions()}
			</div>
		{/if}
	</div>
</ModalDialog>

<style>
	.sheet-panel {
		position: relative;
		width: 100%;
		min-width: 0;
		max-height: 78%;
		display: flex;
		flex-direction: column;
		background: var(--card);
		border-radius: 24px 24px 0 0;
		overflow: hidden;
		touch-action: pan-y;
	}
	.sheet-top {
		flex-shrink: 0;
		padding: 12px 16px 0;
	}
	.sheet-handle {
		width: 36px;
		height: 4px;
		border-radius: 999px;
		background: var(--hairline);
		margin: 0 auto 2px;
	}
	.sheet-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		min-width: 0;
		padding: 6px 0 8px;
	}
	.sheet-title {
		flex: 1 1 auto;
		min-width: 0;
		margin: 0;
		font-size: 1.0625rem;
		font-weight: 700;
		color: var(--ink-1);
		overflow-wrap: anywhere;
	}
	.sheet-close {
		flex-shrink: 0;
		min-width: 44px;
		min-height: 44px;
	}
	.sheet-close:disabled {
		opacity: 0.45;
		cursor: default;
	}
	.sheet-body {
		flex: 1 1 auto;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
		gap: 12px;
		padding: 4px 16px 16px;
		overflow-x: hidden;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	.sheet-body:last-child {
		padding-bottom: calc(24px + env(safe-area-inset-bottom));
	}
	.sheet-actions {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 8px;
		padding: 10px 16px calc(12px + env(safe-area-inset-bottom));
		border-top: 1px solid var(--hairline);
		background: var(--card);
	}
	.sheet-actions > :global(*) {
		flex: 1 1 8rem;
	}
</style>
