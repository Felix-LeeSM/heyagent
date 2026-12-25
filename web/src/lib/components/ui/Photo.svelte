<script lang="ts">
export interface PhotoSource {
	src: string;
}

interface Props {
	photo: PhotoSource;
	alt: string;
	class: string;
}

let { photo, alt, class: className }: Props = $props();
</script>

<!-- 크기는 class(size-* 또는 aspect-*)로만 정해 사진이 오기 전에 칸이 잡힌다 (web/AGENTS.md#ui-rules) -->
<img src={photo.src} {alt} loading="lazy" decoding="async" class="object-cover {className}" />
