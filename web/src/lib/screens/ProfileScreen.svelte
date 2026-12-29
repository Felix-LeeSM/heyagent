<script lang="ts">
import { ChevronRight, Globe2, LogOut, MapPin, Pencil, ShieldCheck } from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { proficiencyLabel } from '#lib/domain/mail.ts';
import ProfileEditScreen from '#lib/screens/ProfileEditScreen.svelte';
import TabHeader from '#lib/screens/TabHeader.svelte';
import { createProfileState } from '#lib/state/profile.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	admin?: boolean;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	onOpenAdmin?: () => void;
	onOpenWorld?: () => void;
	onEditingChange?: (editing: boolean) => void;
	onLogout?: () => void;
}

let {
	admin = false,
	unreadNotices = 0,
	onOpenAlerts,
	onOpenAdmin,
	onOpenWorld,
	onEditingChange,
	onLogout
}: Props = $props();

const ctrl = createProfileState({
	notify: (message) => toast.show(message)
});

$effect(() => {
	onEditingChange?.(ctrl.view === 'edit');
});

onMount(() => {
	void ctrl.load();
});
</script>

{#if ctrl.view === 'edit'}
	<ProfileEditScreen
		bind:profile={ctrl.profile}
		busy={ctrl.busy}
		message={ctrl.message}
		onCancel={() => void ctrl.load()}
		onSave={(pending) => ctrl.save(pending)}
		onMessage={(msg) => {
			ctrl.message = msg;
		}}
	/>
{:else}
	<div class="flex min-h-0 flex-1 flex-col bg-canvas">
		<TabHeader title="내 프로필" {unreadNotices} {onOpenAlerts} />

		<div class="min-h-0 flex-1 overflow-y-auto px-3 pt-3 pb-4 lg:px-6 lg:py-5">
			<div class="mx-auto flex w-full max-w-2xl flex-col gap-3">
			{#if ctrl.message}
				<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
					{ctrl.message}
				</p>
			{/if}

			{#if ctrl.view === 'loading'}
				<p class="py-10 text-center text-caption text-ink-3">불러오는 중…</p>
			{:else if ctrl.view === 'failed'}
				<Button variant="outline" class="min-h-11 w-full rounded-tile text-sm" onclick={() => void ctrl.load()}>
					다시 불러오기
				</Button>
			{:else}
				<Card variant="bordered" class="shrink-0 gap-0 overflow-hidden rounded-panel p-0">
					<div class="flex min-w-0 items-center gap-3.5 border-b border-hairline bg-accent-soft/60 px-4 py-4">
						<Photo
							photo={{ src: '' }}
							fallback={ctrl.profile.display_name || '나'}
							alt=""
							class="size-16 shrink-0 rounded-full border border-hairline"
						/>
						<div class="grid min-w-0 flex-1 gap-1">
							{#if ctrl.profile.display_name}
								<strong class="truncate text-lg font-bold text-ink-1" title={ctrl.profile.display_name}>
									{ctrl.profile.display_name}
								</strong>
								<p class="flex items-center gap-1 text-caption text-ink-2 [overflow-wrap:anywhere]">
									<MapPin size={13} strokeWidth={2.2} class="shrink-0 text-accent" aria-hidden="true" />
									<span>{ctrl.profile.city || '서울'}</span>
								</p>
							{:else}
								<p class="text-sm leading-relaxed text-ink-2">
									관심사와 언어 수준을 알려 주세요. 펜팔이 답장을 쓸 때 참고해요.
								</p>
							{/if}
						</div>
					</div>

					<div class="grid gap-4 px-4 py-4">
						{#if ctrl.profile.bio}
							<div class="grid gap-1.5">
								<h2 class="text-xs font-bold tracking-wide text-ink-3">자기소개</h2>
								<p class="whitespace-pre-wrap text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
									{ctrl.profile.bio}
								</p>
							</div>
						{/if}

						<div class="grid gap-2">
							<h2 class="text-xs font-bold tracking-wide text-ink-3">언어</h2>
							<div class="flex flex-wrap gap-1.5">
								{#each [['일본어', ctrl.profile.japanese_level], ['영어', ctrl.profile.english_level]] as [langLabel, lvl]}
									{@const levelNum = Number(lvl)}
									{@const levelLabel = proficiencyLabel(levelNum)}
									<Badge tone="neutral" class="gap-1.5 px-2.5 py-1 text-caption font-normal">
										<span class="font-bold text-ink-1">{langLabel}</span>
										<span class="inline-flex items-center gap-0.5" aria-hidden="true">
											{#each [1, 2, 3] as dot (dot)}
												<span class="size-1.5 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}"></span>
											{/each}
										</span>
										<span class="text-micro text-ink-3">{levelLabel}</span>
										<span class="sr-only">3단계 중 {levelNum}단계 ({levelLabel})</span>
									</Badge>
								{/each}
							</div>
						</div>

						{#if ctrl.profile.interests.length > 0}
							<div class="grid gap-2">
								<h2 class="text-xs font-bold tracking-wide text-ink-3">관심사</h2>
								<div class="flex flex-wrap gap-1.5">
									{#each ctrl.profile.interests as tag, i (`${tag}-${i}`)}
										<Badge tone="neutral" class="px-2.5 py-1 text-caption font-semibold">{tag}</Badge>
									{/each}
								</div>
							</div>
						{/if}
					</div>

					<div class="pp-airmail-edge w-full" aria-hidden="true"></div>
				</Card>

				{#if admin && (onOpenAdmin || onOpenWorld)}
					<nav aria-label="운영 메뉴" class="shrink-0 overflow-hidden rounded-panel border border-hairline bg-card">
						{#if onOpenAdmin}
							<Button
								variant="unstyled"
								size="none"
								class="flex min-h-12 w-full items-center justify-between gap-3 px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
								onclick={onOpenAdmin}
							>
								<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
									<ShieldCheck size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
									<span class="truncate">운영 현황</span>
								</span>
								<span class="flex shrink-0 items-center gap-1.5">
									<Badge tone="neutral" class="text-micro">운영자 전용</Badge>
									<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
								</span>
							</Button>
						{/if}

						{#if onOpenWorld}
							<Button
								variant="unstyled"
								size="none"
								class="flex min-h-12 w-full items-center justify-between gap-3 px-3.5 py-2.5 text-left transition-colors hover:bg-tile {onOpenAdmin ? 'border-t border-hairline' : ''}"
								onclick={onOpenWorld}
							>
								<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
									<Globe2 size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
									<span class="truncate">펜팔들의 하루</span>
								</span>
								<span class="flex shrink-0 items-center gap-1.5">
									<Badge tone="neutral" class="text-micro">운영자 전용</Badge>
									<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
								</span>
							</Button>
						{/if}
					</nav>
				{/if}

				{#if onLogout}
					<Button
						variant="outline"
						class="mt-1 min-h-11 w-full shrink-0 rounded-tile border-hairline bg-card text-sm font-semibold text-confirm-ink hover:bg-tile"
						onclick={onLogout}
					>
						<LogOut size={15} strokeWidth={2} aria-hidden="true" />
						<span>로그아웃</span>
					</Button>
				{/if}
			{/if}
			</div>
		</div>

		{#if ctrl.view === 'show'}
			<div
				role="group"
				aria-label="내 프로필 하단 작업"
				class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-2.5 lg:px-6"
			>
				<div class="mx-auto flex w-full max-w-2xl items-center gap-2">
					<Button
						class="min-h-11 w-full rounded-tile text-sm"
						onclick={() => {
							ctrl.view = 'edit';
							ctrl.message = '';
						}}
					>
						<Pencil size={15} strokeWidth={2.2} aria-hidden="true" />
						<span>프로필 수정</span>
					</Button>
				</div>
			</div>
		{/if}
	</div>
{/if}
