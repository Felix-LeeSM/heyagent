<script lang="ts">
import type { Snippet } from 'svelte';
import { followFrame } from '#lib/ui/topLayerFrame.ts';

interface Props {
	/** 값이 바뀌면 top layer 맨 위로 다시 올려, 나중에 연 시트·모달 위에 토스트가 보이게 한다 */
	raiseKey: unknown;
	children: Snippet;
}

let { raiseKey, children }: Props = $props();

let layer: HTMLDivElement | undefined = $state();

function present(el: HTMLDivElement): () => void {
	const stopFollowing = followFrame(el);
	el.showPopover();
	return stopFollowing;
}

$effect(() => {
	void raiseKey;
	if (layer?.matches(':popover-open')) {
		layer.hidePopover();
		layer.showPopover();
	}
});
</script>

<div data-slot="toast-layer" class="toast-layer" popover="manual" bind:this={layer} {@attach present}>
	<div class="toast-layer-area">
		{@render children()}
	</div>
</div>

<style>
	.toast-layer {
		position: fixed;
		inset: 0;
		width: auto;
		height: auto;
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		overflow: hidden;
		pointer-events: none;
	}
	.toast-layer:global([data-framed]) {
		inset: auto;
		top: var(--clip-top);
		left: var(--clip-left);
		width: var(--clip-width);
		height: var(--clip-height);
		border-radius: var(--clip-radius);
	}
	.toast-layer-area {
		position: absolute;
		inset: 0;
		pointer-events: none;
	}
	:global([data-framed]) .toast-layer-area {
		inset: auto;
		top: var(--area-top);
		left: var(--area-left);
		width: var(--area-width);
		height: var(--area-height);
	}
</style>
