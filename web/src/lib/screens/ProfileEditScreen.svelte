<script lang="ts">
import { Check, ChevronLeft, MapPin, Search, Sparkles, X } from '@lucide/svelte';
import { fly } from 'svelte/transition';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Chip } from '#lib/components/ui/chip/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import {
	filterCities,
	PRESET_INTERESTS,
	PROFICIENCY_LEVELS,
	type ProfileData,
	validateProfileInterests
} from '#lib/domain/mail.ts';
import { motionDuration } from '#lib/ui/motion.ts';

interface Props {
	profile: ProfileData;
	busy: boolean;
	message: string;
	onCancel: () => void;
	onSave: (pendingInterest: string) => Promise<{ ok: boolean; consumed: boolean }>;
	onMessage: (msg: string) => void;
}

const BIO_STARTERS = [
	{ label: '요즘 빠진 취미', text: '요즘은 주말마다 필름 카메라 들고 동네를 걸어 다녀요.' },
	{ label: '평소 하루 일과', text: '평일엔 일하고 저녁에 차 한 잔 마시며 짧은 편지를 써요.' },
	{ label: '나누고 싶은 이야기', text: '동네 음식, 날씨, 최근 본 영화 이야기를 좋아해요.' }
] as const;

let { profile = $bindable(), busy, message, onCancel, onSave, onMessage }: Props = $props();

const uid = $props.id();
const formId = `${uid}-form`;
const nameId = `${uid}-name`;
const cityId = `${uid}-city`;
const cityHelpId = `${uid}-city-help`;
const cityListId = `${uid}-city-listbox`;
const bioId = `${uid}-bio`;
const interestId = `${uid}-interest`;

let interest = $state('');
let cityOpen = $state(false);
let cityActiveIndex = $state(-1);

const cityMatches = $derived(filterCities(profile.city));
const unselectedPresets = $derived(
	PRESET_INTERESTS.filter((opt) => !profile.interests.includes(opt))
);

function selectCity(name: string): void {
	profile.city = name;
	cityOpen = false;
	cityActiveIndex = -1;
}

function handleCityKeydown(event: KeyboardEvent): void {
	if (event.isComposing || event.keyCode === 229) {
		return;
	}
	if (event.key === 'Escape' && cityOpen) {
		event.preventDefault();
		cityOpen = false;
		cityActiveIndex = -1;
		return;
	}
	if (event.key === 'Enter' && cityOpen) {
		const item = cityMatches[cityActiveIndex];
		if (item) {
			event.preventDefault();
			selectCity(item.name);
		}
		return;
	}
	if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') {
		return;
	}
	event.preventDefault();
	const delta = event.key === 'ArrowDown' ? 1 : -1;
	const next = cityOpen ? (cityActiveIndex + delta + cityMatches.length) % cityMatches.length : 0;
	cityOpen = true;
	cityActiveIndex = cityMatches.length > 0 ? next : -1;
}

function appendStarter(text: string): void {
	const trimmed = profile.bio.trim();
	const next = trimmed ? `${trimmed}\n${text}` : text;
	profile.bio = next.slice(0, 1000);
}

function addInterestsFromDraft(raw: string): void {
	const trimmed = raw.trim();
	if (!trimmed) {
		return;
	}
	if (profile.interests.includes(trimmed)) {
		onMessage('');
		interest = '';
		return;
	}
	const { nextInterests, error } = validateProfileInterests(profile.interests, raw);
	if (error) {
		onMessage(error);
		return;
	}
	onMessage('');
	profile.interests = nextInterests;
	interest = '';
}

function handleInterestKeydown(event: KeyboardEvent): void {
	if (event.isComposing || event.keyCode === 229) {
		return;
	}
	if (event.key === 'Enter') {
		event.preventDefault();
		addInterestsFromDraft(interest);
	}
}

function addPresetInterest(opt: string): void {
	if (profile.interests.includes(opt)) {
		return;
	}
	const { nextInterests, error } = validateProfileInterests(profile.interests, opt);
	if (error) {
		onMessage(error);
		return;
	}
	onMessage('');
	profile.interests = nextInterests;
}

function removeInterest(index: number): void {
	profile.interests = profile.interests.filter((_, i) => i !== index);
}

async function handleSubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const result = await onSave(interest);
	if (result.consumed) {
		interest = '';
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="min-h-13 justify-start gap-1 bg-card px-2 py-1.5 lg:px-6">
		<Button variant="ghost" size="icon" aria-label="내 프로필로" onclick={onCancel}>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</Button>
		<h1 class="truncate text-body font-bold text-ink-1">프로필 수정</h1>
	</ActionBar>

	<form
		id={formId}
		onsubmit={handleSubmit}
		class="min-h-0 flex-1 overflow-y-auto px-3 pt-3 pb-4 lg:px-6 lg:py-5"
	>
		<div class="mx-auto grid w-full max-w-2xl grid-cols-[minmax(0,1fr)] content-start gap-3">
		{#if message}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-3.5 py-2.5 text-caption font-semibold text-error-ink">
				{message}
			</p>
		{/if}

		<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-0 p-0">
			<Card variant="bordered" class="gap-3 rounded-panel p-3.5">
				<h2 class="text-caption font-bold text-ink-1">기본 정보</h2>

				<div class="grid gap-1">
					<Label for={nameId}>이름</Label>
					<Input id={nameId} required maxlength={64} placeholder="불릴 이름" bind:value={profile.display_name} class="min-h-11 bg-tile/55 text-sm" />
				</div>

				<div class="relative grid gap-1" onfocusout={(e) => { if (!(e.currentTarget as HTMLElement).contains(e.relatedTarget as Node | null)) { cityOpen = false; cityActiveIndex = -1; } }}>
					<Label for={cityId}>사는 도시</Label>
					<div class="relative flex items-center">
						<span class="pointer-events-none absolute top-1/2 left-3 z-1 inline-flex -translate-y-1/2 items-center text-ink-3" aria-hidden="true">
							<Search size={15} />
						</span>
						<Input
							id={cityId}
							role="combobox"
							aria-expanded={cityOpen}
							aria-controls={cityListId}
							aria-describedby={cityHelpId}
							aria-autocomplete="list"
							aria-activedescendant={cityOpen && cityActiveIndex >= 0 && cityMatches[cityActiveIndex] ? `${cityListId}-${cityActiveIndex}` : undefined}
							maxlength={100}
							placeholder="도시 검색 (예: 서울, Tokyo)"
							bind:value={profile.city}
							onfocus={() => (cityOpen = true)}
							oninput={() => { cityOpen = true; cityActiveIndex = filterCities(profile.city).length > 0 ? 0 : -1; }}
							onkeydown={handleCityKeydown}
							class="min-h-11 w-full bg-tile/55 pr-9 pl-9 text-sm"
						/>
						{#if profile.city}
							<Button
								variant="unstyled"
								size="none"
								aria-label="도시 지우기"
								onmousedown={(e: MouseEvent) => e.preventDefault()}
								onclick={() => { profile.city = ''; cityOpen = true; cityActiveIndex = -1; }}
								class="absolute top-1/2 right-2 flex size-6 -translate-y-1/2 cursor-pointer items-center justify-center rounded-full text-ink-3 transition-colors hover:bg-hairline hover:text-ink-1 active:scale-90"
							>
								<X size={13} strokeWidth={2.4} aria-hidden="true" />
							</Button>
						{/if}
					</div>
					{#if cityOpen}
						<ul
							id={cityListId}
							role="listbox"
							aria-label="도시 검색 결과"
							transition:fly={{ y: -4, duration: motionDuration(140) }}
							class="absolute top-full right-0 left-0 z-30 mt-1 grid max-h-52 gap-0.5 overflow-y-auto rounded-tile border border-hairline bg-card p-1 shadow-md"
						>
							{#each cityMatches as item, idx (item.name)}
								<!-- svelte-ignore a11y_click_events_have_key_events -->
								<li
									id={`${cityListId}-${idx}`}
									role="option"
									tabindex="-1"
									aria-selected={profile.city === item.name}
									onmousedown={(e) => { e.preventDefault(); selectCity(item.name); }}
									onclick={() => selectCity(item.name)}
									class="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-caption transition-colors {idx === cityActiveIndex
										? 'bg-accent-soft text-accent'
										: 'text-ink-1 hover:bg-accent-soft hover:text-accent'}"
								>
									<span class="inline-flex min-w-0 items-center gap-1.5 font-semibold">
										<MapPin size={14} class="shrink-0" aria-hidden="true" />
										<span class="truncate">{item.name}</span>
									</span>
									<span class="shrink-0 text-micro text-ink-3">{item.region}</span>
								</li>
							{:else}
								<li class="px-2.5 py-2 text-micro text-ink-3 [overflow-wrap:anywhere]">
									목록에 없어요 — 입력한 "{profile.city}" 그대로 저장돼요.
								</li>
							{/each}
						</ul>
					{/if}
				</div>
				<p id={cityHelpId} class="text-micro text-ink-3">목록에서 고르거나 직접 입력할 수 있어요.</p>
			</Card>

			<Card variant="bordered" class="gap-2.5 rounded-panel p-3.5">
				<div class="flex items-baseline justify-between gap-2">
					<Label for={bioId} class="text-caption font-bold text-ink-1">소개</Label>
					<span class="text-micro text-ink-3 tnum">{profile.bio.length} / 1,000</span>
				</div>
				<p class="text-micro text-ink-3">펜팔이 답장할 때 참고하는 자기소개예요. 편하게 몇 줄만 적어 보세요.</p>
				<Textarea
					id={bioId}
					rows={4}
					maxlength={1000}
					placeholder="요즘 자주 하는 일, 좋아하는 분위기, 편지로 나누고 싶은 이야기를 가볍게 적어 보세요."
					bind:value={profile.bio}
					class="resize-none bg-tile/55 text-sm leading-relaxed [overflow-wrap:anywhere]"
				/>
				<div class="flex flex-wrap gap-1.5" role="group" aria-label="소개 시작 문장">
					{#each BIO_STARTERS as starter (starter.label)}
						<Button
							variant="outline"
							size="sm"
							class="min-h-8 cursor-pointer rounded-full border-hairline bg-card px-2.5 text-micro font-semibold text-ink-2 transition-colors hover:border-accent hover:bg-accent-soft hover:text-accent active:scale-[0.98]"
							onclick={() => appendStarter(starter.text)}
						>
							<Sparkles size={12} aria-hidden="true" />
							<span>{starter.label}</span>
						</Button>
					{/each}
				</div>
			</Card>

			<Card variant="bordered" class="gap-2.5 rounded-panel px-3.5 py-3">
				<h2 class="text-caption font-bold text-ink-1">언어 숙련도</h2>
				<div class="grid gap-2">
					{#each [
						{ key: 'japanese_level' as const, label: '일본어' },
						{ key: 'english_level' as const, label: '영어' }
					] as lang (lang.key)}
						{@const levelNum = Number(profile[lang.key])}
						<div class="flex flex-wrap items-center justify-between gap-2">
							<span class="text-caption font-semibold text-ink-2">{lang.label}</span>
							<div
								role="group"
								aria-label={`${lang.label} 숙련도`}
								class="inline-flex items-center gap-0.5 rounded-full bg-tile p-0.5"
							>
								{#each PROFICIENCY_LEVELS as title, i (title)}
									{@const level = i + 1}
									{@const active = levelNum === level}
									<Button
										variant="unstyled"
										size="none"
										aria-pressed={active}
										aria-label={`${lang.label} 숙련도 ${level}단계 (${title})`}
										onclick={() => {
											profile[lang.key] = level;
										}}
										class="h-8 cursor-pointer rounded-full px-3 text-micro font-semibold transition-colors active:scale-95 {active
											? 'bg-accent text-on-accent shadow-xs'
											: 'text-ink-2 hover:bg-card hover:text-ink-1'}"
									>
										{title}
									</Button>
								{/each}
							</div>
						</div>
					{/each}
				</div>
			</Card>

			<Card variant="bordered" class="gap-3 rounded-panel p-3.5">
				<div class="flex items-baseline justify-between gap-2">
					<h2 class="text-caption font-bold text-ink-1">관심사</h2>
					<span class="text-micro text-ink-3 tnum">{profile.interests.length} / 20</span>
				</div>

				{#if profile.interests.length > 0}
					<div class="flex flex-wrap gap-1.5" role="list" aria-label="선택된 관심사">
						{#each profile.interests as tag, i (`${tag}-${i}`)}
							<div role="listitem">
								<Chip disabled={busy} removeLabel={`${tag} 삭제`} onRemove={() => removeInterest(i)}>{tag}</Chip>
							</div>
						{/each}
					</div>
				{/if}

				<div class="flex items-center gap-2">
					<Label for={interestId} class="sr-only">관심사</Label>
					<Input id={interestId} placeholder="관심사 입력 후 Enter" bind:value={interest} onkeydown={handleInterestKeydown} disabled={profile.interests.length >= 20} class="min-h-11 flex-1 bg-tile/55 text-sm" />
					{#if interest.trim()}
						<Button
							variant="secondary"
							class="min-h-11 shrink-0 cursor-pointer rounded-tile bg-accent-soft px-3 text-caption font-semibold text-accent hover:bg-accent hover:text-on-accent"
							disabled={profile.interests.length >= 20}
							onclick={() => addInterestsFromDraft(interest)}
						>
							추가
						</Button>
					{/if}
				</div>

				{#if unselectedPresets.length > 0}
					<div class="grid gap-1.5 border-t border-hairline pt-2.5">
						<p class="text-micro font-semibold text-ink-3">추천 관심사</p>
						<div class="flex flex-wrap gap-1.5">
							{#each unselectedPresets as opt (opt)}
								<Chip disabled={busy} onclick={() => addPresetInterest(opt)}>{opt}</Chip>
							{/each}
						</div>
					</div>
				{/if}
			</Card>
		</fieldset>
		</div>
	</form>

	<div
		role="group"
		aria-label="프로필 수정 하단 작업"
		class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))] lg:px-6"
	>
		<div class="mx-auto flex w-full max-w-2xl items-center gap-2">
			<Button type="submit" form={formId} disabled={busy} class="min-h-11 min-w-0 flex-1 cursor-pointer rounded-tile text-sm">
				<Check size={16} strokeWidth={2.4} aria-hidden="true" />
				<span>저장하기</span>
			</Button>
		</div>
	</div>
</div>
