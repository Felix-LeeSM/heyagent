<script lang="ts">
import type { Snippet } from 'svelte';
import { fade } from 'svelte/transition';
import { motionDuration } from '#lib/ui/motion.ts';
import { followFrame } from '#lib/ui/topLayerFrame.ts';

interface Props {
	open: boolean;
	label: string;
	onClose: () => void;
	placement: 'bottom' | 'center';
	/** 보이는 제목의 id. 있으면 그 제목이 dialog 이름이 되고, 없으면 label 을 쓴다 */
	labelledBy?: string;
	fallbackFocus?: HTMLElement;
	children: Snippet;
}

let { open, label, onClose, placement, labelledBy, fallbackFocus, children }: Props = $props();

function present(dialog: HTMLDialogElement): () => void {
	const opener = document.activeElement;
	const stopFollowing = followFrame(dialog);
	dialog.showModal();
	dialog.focus();
	// Svelte는 닫힘 트랜지션이 모두 끝난 뒤 이 정리 함수를 호출하고 dialog를 제거한다.
	return () => {
		stopFollowing();
		if (opener instanceof HTMLElement && opener.isConnected) {
			opener.focus();
		} else {
			queueMicrotask(() => fallbackFocus?.focus());
		}
	};
}

function handleCancel(event: Event): void {
	event.preventDefault();
	onClose();
}

function handleClick(event: MouseEvent): void {
	if (event.target instanceof HTMLElement && event.target.hasAttribute('data-modal-dismiss')) {
		onClose();
	}
}
</script>

{#if open}
	<!-- 키보드 닫기는 dialog의 cancel(Escape)이 맡고, click은 배경 탭 닫기만 처리한다. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
	<dialog
		data-slot="modal-dialog"
		class="modal-dialog"
		aria-labelledby={labelledBy}
		aria-label={labelledBy ? undefined : label}
		oncancel={handleCancel}
		onclick={handleClick}
		{@attach present}
	>
		<div class="modal-area">
			<div
				class="modal-backdrop"
				aria-hidden="true"
				data-modal-dismiss
				in:fade={{ duration: motionDuration(200) }}
				out:fade={{ duration: motionDuration(160) }}
			></div>
			<div class="modal-content" data-placement={placement} data-modal-dismiss>
				{@render children()}
			</div>
		</div>
	</dialog>
{/if}

<style>
	.modal-dialog {
		position: fixed;
		inset: 0;
		width: auto;
		height: auto;
		max-width: none;
		max-height: none;
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		overflow: hidden;
		outline: none;
	}
	.modal-dialog::backdrop {
		background: transparent;
	}
	.modal-dialog:global([data-framed]) {
		inset: auto;
		top: var(--clip-top);
		left: var(--clip-left);
		width: var(--clip-width);
		height: var(--clip-height);
		border-radius: var(--clip-radius);
	}
	.modal-area {
		position: absolute;
		inset: 0;
	}
	:global([data-framed]) .modal-area {
		inset: auto;
		top: var(--area-top);
		left: var(--area-left);
		width: var(--area-width);
		height: var(--area-height);
	}
	.modal-backdrop {
		position: absolute;
		inset: 0;
		background: rgba(16, 18, 20, 0.46);
	}
	.modal-content {
		position: absolute;
		inset: 0;
		display: flex;
		min-width: 0;
	}
	.modal-content[data-placement='bottom'] {
		align-items: flex-end;
	}
	.modal-content[data-placement='center'] {
		align-items: center;
		justify-content: center;
		padding: 16px;
	}
</style>
