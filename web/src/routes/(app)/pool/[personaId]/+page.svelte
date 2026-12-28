<script lang="ts">
import { Button } from '#lib/components/ui/button/index.ts';
import { threadPath } from '#lib/domain/routes.ts';
import PartnerProfileScreen from '#lib/screens/PartnerProfileScreen.svelte';
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { getAppContext } from '../../context.ts';

const { mail, goBackOr } = getAppContext();
const person = $derived(mail.findPerson(page.params.personaId ?? ''));
</script>

{#if person}
	<PartnerProfileScreen
		{person}
		clockIso={mail.clockIso}
		myInterests={mail.myInterests}
		saving={mail.saving}
		onBack={() => goBackOr('/pool')}
		onOpenThread={(target) => void goto(threadPath(target.id))}
		onToggleFavourite={(target) => void mail.toggleFavourite(target)}
	/>
{:else if mail.error}
	<main class="grid flex-1 place-content-center gap-3 px-6 py-20 text-center">
		<p role="alert" class="rounded-tile bg-error-bg px-4 py-3 text-caption font-semibold text-error-ink">
			{mail.error}
		</p>
		<div class="flex flex-wrap justify-center gap-2">
			<Button variant="outline" class="min-h-11 rounded-tile px-4 text-sm" onclick={() => void mail.load()}>
				다시 시도
			</Button>
			<Button href="/pool" class="min-h-11 rounded-tile px-4 text-sm">
				펜팔 찾기로 돌아가기
			</Button>
		</div>
	</main>
{:else if !mail.loaded}
	<p class="py-20 text-center text-caption text-ink-3">불러오는 중…</p>
{:else}
	<main class="grid flex-1 place-content-center gap-4 px-6 py-20 text-center">
		<h1 class="text-lg font-bold text-ink-1">펜팔을 찾을 수 없어요</h1>
		<Button href="/pool" class="mx-auto min-h-11 rounded-tile px-5 text-sm">
			펜팔 찾기로 돌아가기
		</Button>
	</main>
{/if}
