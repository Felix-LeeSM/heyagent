<script lang="ts">
export interface PhotoSource {
	src: string;
	srcset?: string;
	sizes?: string;
	eager?: boolean;
}

interface Props {
	photo: PhotoSource;
	alt: string;
	fallback?: string;
	class: string;
}

let { photo, alt, fallback = '', class: className }: Props = $props();
let failed = $state('');

const TONES = [
	'bg-accent-soft text-accent',
	'bg-info-bg text-info-ink',
	'bg-confirm-bg text-confirm-ink',
	'bg-ok-bg text-ok-ink'
] as const;

function labelOf(text: string): string {
	const trimmed = text.trim();
	if (!trimmed) {
		return '';
	}
	const chars = Array.from(trimmed);
	return chars.length <= 2 ? trimmed : chars.slice(0, 2).join('');
}

function toneOf(key: string): string {
	let hash = 0;
	for (const ch of key) {
		hash = (hash * 31 + (ch.codePointAt(0) ?? 0)) >>> 0;
	}
	return TONES[hash % TONES.length];
}

let badge = $derived(labelOf(fallback));
let tone = $derived(toneOf(photo.src || badge));
</script>

<!-- 크기는 class(size-* 또는 aspect-*)로만 정해 사진이 오기 전에 칸이 잡힌다 (web/AGENTS.md#ui-rules) -->
{#if failed === photo.src}
	<span
		data-slot="photo"
		data-photo-fallback={badge ? 'initial' : 'mail'}
		role={alt ? 'img' : undefined}
		aria-label={alt || undefined}
		aria-hidden={alt ? undefined : true}
		class="inline-grid shrink-0 place-items-center font-bold select-none {badge
			? `${tone} text-caption`
			: 'bg-accent-soft text-accent'} {className}"
	>
		{badge || '✉'}
	</span>
{:else}
	<img
		data-slot="photo"
		onerror={() => {
			failed = photo.src;
		}}
		src={photo.src}
		srcset={photo.srcset}
		sizes={photo.sizes}
		{alt}
		loading={photo.eager ? 'eager' : 'lazy'}
		decoding={photo.eager ? 'sync' : 'async'}
		class="object-cover {className}"
	/>
{/if}
