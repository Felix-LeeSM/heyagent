<script lang="ts">
import {
	Bell,
	Bookmark,
	ChevronRight,
	Globe2,
	LogOut,
	Pencil,
	ShieldCheck,
	X
} from '@lucide/svelte';
import { onMount } from 'svelte';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

type ProfileData = Record<'display_name' | 'handle' | 'city' | 'bio', string> &
	Record<'japanese_level' | 'english_level', number> & { interests: string[] };

interface Props {
	admin?: boolean;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	onOpenNotes?: () => void;
	onOpenAdmin?: () => void;
	onOpenWorld?: () => void;
	onLogout?: () => void;
}

let {
	admin = false,
	unreadNotices = 0,
	onOpenAlerts,
	onOpenNotes,
	onOpenAdmin,
	onOpenWorld,
	onLogout
}: Props = $props();

const displayName = 'display_name';
const japaneseLevel = 'japanese_level';
const englishLevel = 'english_level';

let profile = $state<ProfileData>({
	[displayName]: '',
	handle: '',
	city: '',
	bio: '',
	interests: [],
	[japaneseLevel]: 1,
	[englishLevel]: 1
});
let interest = $state('');
let message = $state('');
let busy = $state(false);
let view = $state<'loading' | 'failed' | 'show' | 'edit'>('loading');

const levels = ['기초', '일상', '모국어'];
const field =
	'mt-1 block w-full min-w-0 rounded-tile border border-hairline bg-tile px-3 py-2.5 text-sm text-ink-1 focus:border-accent focus:outline-none';

async function init(): Promise<void> {
	view = 'loading';
	message = '';
	try {
		const current = await api<ProfileData>('profile');
		interest = '';
		if (current) {
			profile = current;
		} else {
			profile = {
				[displayName]: '',
				handle: '',
				city: '',
				bio: '',
				interests: [],
				[japaneseLevel]: 1,
				[englishLevel]: 1
			};
		}
		view = 'show';
	} catch {
		view = 'failed';
		message = '프로필을 불러오지 못했어요.';
	}
}

onMount(() => {
	void init();
});

async function save(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	if (busy) {
		return;
	}
	busy = true;
	try {
		if (interest.trim()) {
			if (profile.interests.length >= 20) {
				message = '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.';
				return;
			}
			profile.interests.push(interest.trim());
			interest = '';
		}
		if (
			profile.interests.length > 20 ||
			profile.interests.some((item) => Array.from(item).length > 40)
		) {
			message = '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.';
			return;
		}
		profile = await api('profile', 'PUT', profile);
		view = 'show';
		message = '';
		toast.show('프로필을 저장했어요.');
	} catch {
		message = '이름과 아이디를 확인해 주세요. 아이디는 영문, 숫자, 밑줄로 작성해 주세요.';
	} finally {
		busy = false;
	}
}
</script>

<div class="mb-3 flex items-center justify-between gap-2">
	<h2 class="text-lg font-bold tracking-tight text-ink-1">내 프로필</h2>
</div>

{#if message}
	<p role="alert" class="mb-3 rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
		{message}
	</p>
{/if}

{#if view === 'loading'}
	<p class="py-10 text-center text-caption text-ink-3">불러오는 중…</p>
{:else if view === 'failed'}
	<button
		type="button"
		class="min-h-11 w-full cursor-pointer rounded-tile border border-hairline bg-card text-sm font-bold text-ink-1"
		onclick={init}
	>
		다시 불러오기
	</button>
{:else if view === 'show'}
	<div class="grid min-w-0 gap-3">
		<section class="grid min-w-0 gap-3 rounded-panel border border-hairline bg-card p-4">
			{#if profile.handle}
				<div class="grid gap-1">
					<div class="flex min-w-0 flex-wrap items-baseline gap-1.5">
						<strong class="truncate text-lg font-bold text-ink-1" title={profile.display_name}>
							{profile.display_name}
						</strong>
						<span class="truncate text-caption text-ink-3" title={`@${profile.handle}`}>
							@{profile.handle}
						</span>
					</div>
					{#if profile.city}
						<p class="text-caption text-ink-2">{profile.city}</p>
					{/if}
				</div>
				{#if profile.bio}
					<p class="whitespace-pre-wrap text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
						{profile.bio}
					</p>
				{/if}
				{#if profile.interests.length > 0}
					<div class="flex flex-wrap gap-1.5">
						{#each profile.interests as tag, i (`${tag}-${i}`)}
							<span class="rounded-full bg-tile px-2.5 py-1 text-caption font-semibold text-ink-2">
								{tag}
							</span>
						{/each}
					</div>
				{/if}
				<div class="flex flex-wrap gap-1.5">
					{#each [['일본어', profile.japanese_level], ['영어', profile.english_level]] as [langLabel, lvl]}
						{@const levelNum = Number(lvl)}
						<span class="inline-flex items-center gap-1.5 rounded-full bg-tile px-2.5 py-1 text-caption">
							<span class="font-bold text-ink-1">{langLabel}</span>
							<span class="inline-flex items-center gap-0.5" aria-hidden="true">
								{#each [1, 2, 3] as dot (dot)}
									<span class="size-1.5 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}"></span>
								{/each}
							</span>
							<span class="text-micro text-ink-3">{levels[levelNum - 1] ?? '기초'}</span>
						</span>
					{/each}
				</div>
			{:else}
				<p class="text-sm leading-relaxed text-ink-2">
					관심사와 언어 수준을 알려 주세요. 펜팔이 답장을 쓸 때 참고해요.
				</p>
			{/if}

			<button
				type="button"
				class="flex min-h-11 w-full cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-4 text-sm font-bold text-on-accent transition-colors hover:bg-accent-hover"
				onclick={() => {
					view = 'edit';
					message = '';
				}}
			>
				<Pencil size={15} strokeWidth={2.2} aria-hidden="true" />
				<span>프로필 수정</span>
			</button>
		</section>

		<nav aria-label="내 계정 메뉴" class="overflow-hidden rounded-panel border border-hairline bg-card">
			{#if onOpenAlerts}
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
					onclick={onOpenAlerts}
				>
					<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
						<Bell size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
						<span class="truncate">알림</span>
					</span>
					<span class="flex shrink-0 items-center gap-1.5">
						{#if unreadNotices > 0}
							<span class="rounded-full bg-accent px-2 py-0.5 text-micro font-bold text-on-accent tnum">
								{unreadNotices}
							</span>
						{/if}
						<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
					</span>
				</button>
			{/if}

			{#if onOpenNotes}
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
					onclick={onOpenNotes}
				>
					<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
						<Bookmark size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
						<span class="truncate">표현 노트</span>
					</span>
					<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
				</button>
			{/if}

			{#if admin && onOpenAdmin}
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
					onclick={onOpenAdmin}
				>
					<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
						<ShieldCheck size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
						<span class="truncate">운영 현황</span>
					</span>
					<span class="flex shrink-0 items-center gap-1.5">
						<span class="rounded-full bg-tile px-2 py-0.5 text-micro font-bold text-ink-2">
							운영자 전용
						</span>
						<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
					</span>
				</button>
			{/if}

			{#if admin && onOpenWorld}
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
					onclick={onOpenWorld}
				>
					<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
						<Globe2 size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
						<span class="truncate">펜팔들의 하루</span>
					</span>
					<span class="flex shrink-0 items-center gap-1.5">
						<span class="rounded-full bg-tile px-2 py-0.5 text-micro font-bold text-ink-2">
							운영자 전용
						</span>
						<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
					</span>
				</button>
			{/if}

			{#if onLogout}
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
					onclick={onLogout}
				>
					<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-confirm-ink">
						<LogOut size={16} strokeWidth={2} class="shrink-0" aria-hidden="true" />
						<span class="truncate">로그아웃</span>
					</span>
					<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
				</button>
			{/if}
		</nav>
	</div>
{:else}
	<form onsubmit={save} class="rounded-panel border border-hairline bg-card p-4">
		<fieldset disabled={busy} class="grid grid-cols-[minmax(0,1fr)] gap-3.5">
			<label class="text-caption font-bold text-ink-1">
				이름
				<input class={field} required maxlength="64" bind:value={profile.display_name} />
			</label>
			<label class="text-caption font-bold text-ink-1">
				아이디
				<input class={field} required pattern="[A-Za-z0-9_]+" maxlength="32" bind:value={profile.handle} />
			</label>
			<label class="text-caption font-bold text-ink-1">
				사는 도시
				<input class={field} maxlength="100" bind:value={profile.city} />
			</label>
			<label class="text-caption font-bold text-ink-1">
				소개
				<textarea class={field} rows="3" maxlength="1000" bind:value={profile.bio}></textarea>
			</label>
			<div class="grid min-w-0 gap-2">
				<label class="text-caption font-bold text-ink-1">
					관심사
					<input
						class={field}
						placeholder="한 번에 하나씩 추가해 주세요"
						bind:value={interest}
						disabled={profile.interests.length >= 20}
					/>
				</label>
				<button
					type="button"
					class="min-h-10 cursor-pointer rounded-tile border border-hairline bg-tile text-caption font-bold text-accent disabled:opacity-50"
					disabled={!interest.trim() || profile.interests.length >= 20}
					onclick={() => {
						profile.interests.push(interest.trim());
						interest = '';
					}}
				>
					관심사 추가
				</button>
				{#if profile.interests.length > 0}
					<div class="flex flex-wrap gap-1.5">
						{#each profile.interests as tag, i (`${tag}-${i}`)}
							<button
								type="button"
								class="inline-flex min-h-9 cursor-pointer items-center gap-1 rounded-full bg-tile px-3 text-caption font-semibold text-ink-1 hover:bg-hairline"
								onclick={() => {
									profile.interests.splice(i, 1);
								}}
							>
								<span>{tag} 삭제</span>
								<X size={13} aria-hidden="true" />
							</button>
						{/each}
					</div>
				{/if}
			</div>
			{#each ['japanese_level', 'english_level'] as key (key)}
				<label class="text-caption font-bold text-ink-1">
					{key === 'japanese_level' ? '일본어' : '영어'} 수준
					<select
						class={field}
						bind:value={profile[key as 'english_level' | 'japanese_level']}
					>
						{#each levels as title, i (title)}
							<option value={i + 1}>{title}</option>
						{/each}
					</select>
				</label>
			{/each}
			<button
				type="submit"
				disabled={busy}
				class="min-h-11 cursor-pointer rounded-tile bg-accent font-bold text-on-accent hover:bg-accent-hover disabled:opacity-50"
			>
				저장하기
			</button>
			<button
				type="button"
				class="min-h-11 cursor-pointer rounded-tile border border-hairline bg-card font-semibold text-ink-2 hover:bg-tile"
				onclick={init}
			>
				취소
			</button>
		</fieldset>
	</form>
{/if}
