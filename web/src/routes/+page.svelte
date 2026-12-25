<script lang="ts">
import { Mail } from '@lucide/svelte';
import { dev } from '$app/env';

const hasPreviews =
	Object.keys(
		import.meta.glob(['./prototype/penpal/+page.svelte', './prototype/penpal/world/+page.svelte'])
	).length === 2;
</script>

<svelte:head>
	{#if import.meta.env.MODE !== 'single'}
		<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin="anonymous" />
		<link
			rel="stylesheet"
			href="https://cdn.jsdelivr.net/gh/orioncactus/pretendard/dist/web/variable/pretendardvariable-dynamic-subset.css"
		/>
	{/if}
</svelte:head>

<main class="grid min-h-dvh place-items-center px-5 py-12 text-center text-ink-1">
	<div class="grid min-w-0 max-w-sm justify-items-center gap-5 [overflow-wrap:anywhere]">
		<Mail aria-hidden="true" class="size-10 text-accent" strokeWidth={1.5} />
		<h1 class="font-serif text-4xl tracking-tight text-accent">Hey Agent</h1>
		<p class="text-ink-2 [word-break:keep-all]">
			“오늘은 어땠어?” 일본어나 영어로 AI 펜팔에게 말을 걸어 보세요. 시간이 지나면 편지로 답장이 와요.
		</p>
		<p class="text-sm text-ink-2">초대 전용 서비스를 준비하고 있어요.</p>
		{#if dev && hasPreviews}
			<nav aria-label="개발 시안" class="flex flex-wrap justify-center gap-4">
				<a class="text-accent underline" href="/prototype/penpal">펜팔 시안</a>
				<a class="text-accent underline" href="/prototype/penpal/world">월드 시안</a>
			</nav>
		{/if}
	</div>
</main>
