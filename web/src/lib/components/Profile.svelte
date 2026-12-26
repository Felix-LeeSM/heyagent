<script lang="ts">
import {
	Bell,
	Bookmark,
	Check,
	ChevronLeft,
	ChevronRight,
	ExternalLink,
	Globe2,
	LogOut,
	MapPin,
	Pencil,
	ShieldCheck,
	X
} from '@lucide/svelte';
import { onMount } from 'svelte';
import Photo from '#lib/components/ui/Photo.svelte';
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
	onOpenLanding?: () => void;
	onEditingChange?: (editing: boolean) => void;
	onLogout?: () => void;
}

let {
	admin = false,
	unreadNotices = 0,
	onOpenAlerts,
	onOpenNotes,
	onOpenAdmin,
	onOpenWorld,
	onOpenLanding,
	onEditingChange,
	onLogout
}: Props = $props();

const uid = $props.id();
const formId = `${uid}-form`;
const nameId = `${uid}-name`;
const handleId = `${uid}-handle`;
const cityId = `${uid}-city`;
const bioId = `${uid}-bio`;
const interestId = `${uid}-interest`;
const jaId = `${uid}-ja`;
const enId = `${uid}-en`;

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

const levels = ['기초', '일상', '모국어'] as const;
const presetInterests = [
	'필름 사진',
	'독서',
	'산책',
	'요리',
	'전시',
	'음악',
	'카페',
	'여행'
] as const;

const field =
	'min-h-10 w-full min-w-0 rounded-tile border border-hairline bg-tile/55 px-3 text-sm text-ink-1 placeholder:text-ink-3 focus:border-accent focus:outline-none';
const labelClass = 'text-caption font-bold text-ink-1';

$effect(() => {
	onEditingChange?.(view === 'edit');
});

async function init(): Promise<void> {
	view = 'loading';
	message = '';
	try {
		const current = await api<ProfileData>('profile');
		interest = '';
		if (current && typeof current === 'object' && 'handle' in current) {
			profile = {
				[displayName]: current.display_name ?? '',
				handle: current.handle ?? '',
				city: current.city ?? '',
				bio: current.bio ?? '',
				interests: Array.isArray(current.interests) ? current.interests : [],
				[japaneseLevel]: current.japanese_level ?? 1,
				[englishLevel]: current.english_level ?? 1
			};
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

function togglePresetInterest(opt: string): void {
	if (profile.interests.includes(opt)) {
		profile.interests = profile.interests.filter((item) => item !== opt);
		return;
	}
	if (profile.interests.length >= 20) {
		message = '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.';
		return;
	}
	message = '';
	profile.interests = [...profile.interests, opt];
}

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

{#if view === 'edit'}
	<div class="flex min-h-0 flex-1 flex-col bg-canvas">
		<header class="flex min-h-13 shrink-0 items-center gap-1 border-b border-hairline bg-card px-2 py-1.5">
			<button
				type="button"
				class="icon-btn shrink-0"
				aria-label="내 프로필로"
				onclick={init}
			>
				<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
			</button>
			<h1 class="truncate text-body font-bold text-ink-1">프로필 수정</h1>
		</header>

		<form
			id={formId}
			onsubmit={save}
			class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-y-auto px-3 pt-3 pb-4"
		>
			{#if message}
				<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-3.5 py-2.5 text-caption font-semibold text-error-ink">
					{message}
				</p>
			{/if}

			<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-0 p-0">
				<section class="grid grid-cols-[minmax(0,1fr)] gap-3 rounded-panel border border-hairline bg-card p-3.5">
					<h2 class="text-caption font-bold text-ink-2">기본 정보</h2>

					<div class="grid grid-cols-1 gap-2.5 min-[360px]:grid-cols-2">
						<div class="grid gap-1">
							<label for={nameId} class={labelClass}>이름</label>
							<input id={nameId} class={field} required maxlength="64" bind:value={profile.display_name} />
						</div>
						<div class="grid gap-1">
							<label for={handleId} class={labelClass}>아이디</label>
							<input
								id={handleId}
								class={field}
								required
								pattern="[A-Za-z0-9_]+"
								maxlength="32"
								bind:value={profile.handle}
							/>
						</div>
					</div>

					<div class="grid gap-1">
						<label for={cityId} class={labelClass}>사는 도시</label>
						<input id={cityId} class={field} maxlength="100" bind:value={profile.city} />
					</div>
				</section>

				<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
					<label for={bioId} class={labelClass}>소개</label>
					<textarea
						id={bioId}
						class="w-full min-w-0 resize-none rounded-tile border border-hairline bg-tile/55 px-3 py-2.5 text-sm leading-relaxed text-ink-1 focus:border-accent focus:outline-none [overflow-wrap:anywhere]"
						rows="4"
						maxlength="1000"
						bind:value={profile.bio}
					></textarea>
				</section>

				<section class="grid gap-2.5 rounded-panel border border-hairline bg-card p-3.5">
					<h2 class={labelClass}>언어 숙련도</h2>
					<div class="grid gap-2.5">
						{#each [{ key: 'japanese_level' as const, label: '일본어', inputId: jaId }, { key: 'english_level' as const, label: '영어', inputId: enId }] as lang (lang.key)}
							{@const levelNum = Number(profile[lang.key])}
							<div class="grid gap-2 rounded-tile bg-tile px-3 py-2.5">
								<div class="flex flex-wrap items-center justify-between gap-2">
									<div class="flex min-w-0 items-center gap-2">
										<label for={lang.inputId} class="text-caption font-bold text-ink-1">{lang.label} 수준</label>
										<span class="text-micro font-medium text-ink-3">{levels[levelNum - 1] ?? '기초'}</span>
									</div>
									<div class="flex items-center gap-1" role="group" aria-label={`${lang.label} 숙련도 선택`}>
										{#each [1, 2, 3] as dot (dot)}
											<button
												type="button"
												class="flex size-9 cursor-pointer items-center justify-center rounded-full transition-colors hover:bg-card"
												aria-label={`${lang.label} 숙련도 ${dot}단계 (${levels[dot - 1]})`}
												aria-pressed={levelNum === dot}
												onclick={() => {
													profile[lang.key] = dot;
												}}
											>
												<span
													class="size-3 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}"
													aria-hidden="true"
												></span>
											</button>
										{/each}
									</div>
								</div>
								<select
									id={lang.inputId}
									class="min-h-9 w-full min-w-0 rounded-tile border border-hairline bg-card px-2.5 text-caption font-semibold text-ink-1 focus:border-accent focus:outline-none"
									bind:value={profile[lang.key]}
								>
									{#each levels as title, i (title)}
										<option value={i + 1}>{title}</option>
									{/each}
								</select>
							</div>
						{/each}
					</div>
				</section>

				<section class="grid gap-2.5 rounded-panel border border-hairline bg-card p-3.5">
					<h2 class={labelClass}>관심사</h2>
					<div class="flex flex-wrap gap-1.5" role="group" aria-label="관심사 추천">
						{#each presetInterests as opt (opt)}
							{@const active = profile.interests.includes(opt)}
							<button
								type="button"
								class="min-h-8 cursor-pointer rounded-full border px-3 text-caption font-semibold transition-colors {active
									? 'border-accent bg-accent-soft text-accent'
									: 'border-hairline bg-tile/60 text-ink-2 hover:bg-tile'}"
								aria-pressed={active}
								onclick={() => togglePresetInterest(opt)}
							>
								{opt}
							</button>
						{/each}
					</div>

					<div class="grid min-w-0 gap-2 border-t border-hairline pt-2.5">
						<label for={interestId} class="sr-only">관심사</label>
						<div class="flex min-w-0 flex-wrap items-stretch gap-2">
							<input
								id={interestId}
								class="min-h-10 min-w-0 flex-1 rounded-tile border border-hairline bg-tile/55 px-3 text-sm text-ink-1 placeholder:text-ink-3 focus:border-accent focus:outline-none"
								placeholder="직접 입력해 추가해 주세요"
								bind:value={interest}
								disabled={profile.interests.length >= 20}
							/>
							<button
								type="button"
								class="inline-flex min-h-10 shrink-0 cursor-pointer items-center justify-center rounded-tile border border-hairline bg-tile px-3 text-caption font-bold text-accent hover:bg-hairline disabled:opacity-50"
								disabled={!interest.trim() || profile.interests.length >= 20}
								onclick={() => {
									profile.interests.push(interest.trim());
									interest = '';
								}}
							>
								관심사 추가
							</button>
						</div>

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
				</section>
			</fieldset>
		</form>

		<div
			role="group"
			aria-label="프로필 수정 하단 작업"
			class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
		>
			<button
				type="submit"
				form={formId}
				disabled={busy}
				class="inline-flex min-h-11 min-w-0 flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-tile bg-accent px-4 text-sm font-bold whitespace-nowrap text-on-accent transition-colors hover:bg-accent-hover disabled:opacity-50"
			>
				<Check size={16} strokeWidth={2.4} aria-hidden="true" />
				<span>저장하기</span>
			</button>
		</div>
	</div>
{:else}
	<div class="flex min-h-0 flex-1 flex-col bg-canvas">
		<header class="flex min-h-13 shrink-0 items-center justify-between gap-2 border-b border-hairline bg-card px-4 py-1.5">
			<h1 class="truncate text-body font-bold text-ink-1">내 프로필</h1>
			{#if onOpenAlerts}
				<button
					type="button"
					class="icon-btn relative -mr-2 shrink-0"
					aria-label={unreadNotices > 0 ? `알림 (읽지 않음 ${unreadNotices}건)` : '알림'}
					onclick={onOpenAlerts}
				>
					<Bell size={19} strokeWidth={2} aria-hidden="true" />
					{#if unreadNotices > 0}
						<span class="absolute top-2.5 right-2.5 size-2 rounded-full bg-accent ring-2 ring-card" aria-hidden="true"></span>
					{/if}
				</button>
			{/if}
		</header>

		<div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-3 pt-3 pb-4">
			{#if message}
				<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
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
			{:else}
				<div class="flex shrink-0 flex-col gap-2.5">
					<section class="grid grid-cols-[minmax(0,1fr)] gap-3 rounded-panel border border-hairline bg-card p-3.5">
						<div class="flex min-w-0 items-center gap-3.5">
							<Photo
								photo={{ src: '' }}
								fallback={profile.display_name || '나'}
								alt=""
								class="size-16 shrink-0 rounded-full border border-hairline"
							/>
							<div class="grid min-w-0 flex-1 gap-1">
								{#if profile.handle}
									<div class="flex min-w-0 flex-wrap items-baseline gap-1.5">
										<strong class="truncate text-lg font-bold text-ink-1" title={profile.display_name}>
											{profile.display_name}
										</strong>
										<span class="truncate text-caption text-ink-3" title={`@${profile.handle}`}>
											@{profile.handle}
										</span>
									</div>
									{#if profile.city}
										<p class="text-caption text-ink-2 [overflow-wrap:anywhere]">{profile.city}</p>
									{/if}
								{:else}
									<p class="text-sm leading-relaxed text-ink-2">
										관심사와 언어 수준을 알려 주세요. 펜팔이 답장을 쓸 때 참고해요.
									</p>
								{/if}
							</div>
						</div>
					</section>

					{#if profile.bio}
						<section class="grid gap-1.5 rounded-panel border border-hairline bg-card p-3.5">
							<h2 class="text-caption font-bold text-ink-1">자기소개</h2>
							<p class="whitespace-pre-wrap text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
								{profile.bio}
							</p>
						</section>
					{/if}

					<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
						<h2 class="text-caption font-bold text-ink-1">언어</h2>
						<div class="flex flex-wrap gap-1.5">
							{#each [['일본어', profile.japanese_level], ['영어', profile.english_level]] as [langLabel, lvl]}
								{@const levelNum = Number(lvl)}
								{@const levelLabel = levels[levelNum - 1] ?? '기초'}
								<span class="inline-flex items-center gap-1.5 rounded-full bg-tile px-2.5 py-1 text-caption">
									<span class="font-bold text-ink-1">{langLabel}</span>
									<span class="inline-flex items-center gap-0.5" aria-hidden="true">
										{#each [1, 2, 3] as dot (dot)}
											<span class="size-1.5 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}"></span>
										{/each}
									</span>
									<span class="text-micro text-ink-3">{levelLabel}</span>
									<span class="sr-only">3단계 중 {levelNum}단계 ({levelLabel})</span>
								</span>
							{/each}
						</div>
					</section>

					{#if profile.interests.length > 0}
						<section class="grid gap-2 rounded-panel border border-hairline bg-card p-3.5">
							<h2 class="text-caption font-bold text-ink-1">관심사</h2>
							<div class="flex flex-wrap gap-1.5">
								{#each profile.interests as tag, i (`${tag}-${i}`)}
									<span class="rounded-full bg-tile px-2.5 py-1 text-caption font-semibold text-ink-2">
										{tag}
									</span>
								{/each}
							</div>
						</section>
					{/if}

					<section class="overflow-hidden rounded-panel border border-hairline bg-card">
						<div class="grid gap-1.5 p-3.5">
							<div class="grid gap-1.5 rounded-tile bg-tile px-3 py-2.5">
								<p class="flex items-center justify-center gap-1.5 text-micro font-semibold text-ink-2 tnum">
									<MapPin size={12} strokeWidth={2.2} class="shrink-0 text-accent" aria-hidden="true" />
									<span>{profile.city || '서울'} 기준</span>
								</p>
							</div>
						</div>
						<div class="pp-airmail-edge w-full" aria-hidden="true"></div>
					</section>
				</div>

				<nav aria-label="내 계정 메뉴" class="shrink-0 overflow-hidden rounded-panel border border-hairline bg-card">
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

					{#if onOpenLanding}
						<button
							type="button"
							class="flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenLanding}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<ExternalLink size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">랜딩 화면 보기</span>
							</span>
							<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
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
			{/if}
		</div>

		{#if view === 'show'}
			<div
				role="group"
				aria-label="내 프로필 하단 작업"
				class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-2.5"
			>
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
			</div>
		{/if}
	</div>
{/if}
