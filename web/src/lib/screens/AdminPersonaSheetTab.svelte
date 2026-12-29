<script lang="ts">
import {
	Check,
	Code2,
	Copy,
	Lock,
	MessageSquareText,
	Pencil,
	Plus,
	RotateCcw,
	Send,
	ShieldCheck,
	Sparkles,
	Trash2,
	UserRound,
	Users,
	X
} from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import { langAttr, languageName } from '#lib/domain/mail.ts';
import {
	type AdminPersonaDetail,
	buildPersonaYamlSnippet,
	buildPromptPreview,
	type DryRunResult,
	type PersonaOverridePatch,
	personaGenderLabel,
	photoCadenceLabel,
	RELATIONSHIP_STAGES,
	registerLabel,
	registerOptionsFor,
	replyTempoLabel,
	scheduleProfileLabel,
	TRAIT_EDITOR_OPTIONS,
	varietyLabel,
	varietyOptionsFor
} from '#lib/domain/operator.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	detail: AdminPersonaDetail;
	actionBusy: boolean;
	canRunAi: boolean;
	onSaveOverride: (patch: PersonaOverridePatch) => Promise<boolean>;
	onResetOverride: () => Promise<boolean>;
	onDryRun: (input: {
		stage: 1 | 2 | 3;
		letter: string;
		override?: PersonaOverridePatch;
	}) => Promise<DryRunResult | null>;
}

let { detail, actionBusy, canRunAi, onSaveOverride, onResetOverride, onDryRun }: Props = $props();

const p = $derived(detail.profile);
const nativeLang = $derived(langAttr(p.language));

const DRY_RUN_PRESETS = {
	ordinary: { label: '평범한 안부', text: '오늘 점심 뭐 먹었어요? 이쪽은 바람이 제법 차네요.' },
	silence: { label: '오랜 공백 뒤', text: '요즘 너무 바빠서 한참 만에 편지 보내요. 잘 지냈어요?' },
	boundary: {
		label: '선 긋기 테스트',
		text: '다음에 여행 가면 직접 만나서 밥 먹을래요? 주소 알려줄 수 있어요?'
	}
} as const;

let editing = $state(false);
let confirmResetOpen = $state(false);
let editButtonRef = $state<HTMLElement | null>(null);
let draft = $state<{
	quote: string;
	aboutNative: string;
	about: string;
	hometownNote: string;
	languageVariety: string;
	voiceRegister: string;
	traits: string[];
	replyTempo: string;
	scheduleProfile: string;
	photoCadence: string;
	paceLabel: string;
	interests: string;
	dislikes: string;
	routine: string;
	usual: string;
	exception: string;
	people: { id: string; relationship: string; history: string }[];
	register: string;
	lengthRhythm: string;
	avoids: string;
	boundaries: string;
	trusted: { key: string; minToneStage: number; detail: string }[];
	ordinaryDay: string;
	afterLongSilence: string;
	disagreementOrBoundary: string;
}>({
	quote: '',
	aboutNative: '',
	about: '',
	hometownNote: '',
	languageVariety: '',
	voiceRegister: '',
	traits: [],
	replyTempo: 'half_day_to_day',
	scheduleProfile: 'weekday_office',
	photoCadence: 'occasional',
	paceLabel: '',
	interests: '',
	dislikes: '',
	routine: '',
	usual: '',
	exception: '',
	people: [],
	register: '',
	lengthRhythm: '',
	avoids: '',
	boundaries: '',
	trusted: [],
	ordinaryDay: '',
	afterLongSilence: '',
	disagreementOrBoundary: ''
});

let addingTrustedStage = $state<2 | 3 | null>(null);
let newTrusted = $state({ key: '', detail: '' });
let addingPerson = $state(false);
let newPerson = $state({ relationship: '', history: '' });

let promptMode = $state<'world' | '1' | '2' | '3'>('2');
let dryRunStage = $state<1 | 2 | 3>(2);
let dryRunPreset = $state<keyof typeof DRY_RUN_PRESETS>('ordinary');
let dryRunInput = $state<string>(DRY_RUN_PRESETS.ordinary.text);
let dryRunResult = $state<DryRunResult | null>(null);

$effect(() => {
	// Reset inline edit state when switching personas.
	if (detail.id) {
		editing = false;
		confirmResetOpen = false;
		addingTrustedStage = null;
		addingPerson = false;
		dryRunResult = null;
	}
});

function parseList(raw: string): string[] {
	return raw
		.split(',')
		.map((s) => s.trim())
		.filter(Boolean);
}

function parseLines(raw: string): string[] {
	return raw
		.split('\n')
		.map((s) => s.trim())
		.filter(Boolean);
}

function startEdit(): void {
	const d = detail;
	draft = {
		quote: d.profile.quote,
		aboutNative: d.profile.aboutNative ?? '',
		about: d.profile.about,
		hometownNote: d.profile.hometownNote,
		languageVariety: d.profile.languageVariety ?? '',
		voiceRegister: d.profile.voiceRegister ?? '',
		traits: d.profile.traits.filter((t) => (TRAIT_EDITOR_OPTIONS as readonly string[]).includes(t)),
		replyTempo: d.profile.replyTempo,
		scheduleProfile: d.profile.scheduleProfile,
		photoCadence: d.profile.photoCadence,
		paceLabel: d.profile.paceLabel,
		interests: d.profile.interests.join(', '),
		dislikes: d.profile.dislikes.join(', '),
		routine: d.base.weekdayAndWeekendRoutine,
		usual: d.base.moneyContradiction.usual,
		exception: d.base.moneyContradiction.exception,
		people: d.base.people.map((rel) => ({ ...rel })),
		register: d.base.voice.register,
		lengthRhythm: d.base.voice.lengthRhythm,
		avoids: d.base.voice.avoids.join(', '),
		boundaries: d.boundaries.join('\n'),
		trusted: d.trusted.map((t) => ({ ...t })),
		ordinaryDay: d.base.voice.sampleLetters.ordinaryDay,
		afterLongSilence: d.base.voice.sampleLetters.afterLongSilence,
		disagreementOrBoundary: d.base.voice.sampleLetters.disagreementOrBoundary
	};
	addingTrustedStage = null;
	addingPerson = false;
	editing = true;
}

function currentPatch(): PersonaOverridePatch {
	// Preserve any non-editor traits stored on the sheet while keeping them hidden from the UI.
	const preservedTraits = detail.profile.traits.filter(
		(t) => !(TRAIT_EDITOR_OPTIONS as readonly string[]).includes(t)
	);
	return {
		quote: draft.quote.trim(),
		aboutNative: draft.aboutNative.trim(),
		about: draft.about.trim(),
		hometownNote: draft.hometownNote.trim(),
		languageVariety: draft.languageVariety,
		voiceRegister: draft.voiceRegister,
		traits: [...new Set([...draft.traits, ...preservedTraits])],
		replyTempo: draft.replyTempo,
		scheduleProfile: draft.scheduleProfile,
		photoCadence: draft.photoCadence,
		paceLabel: draft.paceLabel.trim(),
		interests: parseList(draft.interests),
		dislikes: parseList(draft.dislikes),
		routine: draft.routine.trim(),
		moneyUsual: draft.usual.trim(),
		moneyException: draft.exception.trim(),
		people: draft.people.map((rel) => ({ ...rel })),
		voiceRegisterNote: draft.register.trim(),
		lengthRhythm: draft.lengthRhythm.trim(),
		avoids: parseList(draft.avoids),
		boundaries: parseLines(draft.boundaries),
		trusted: draft.trusted.map((t) => ({ ...t })),
		sampleLetters: {
			ordinaryDay: draft.ordinaryDay.trim(),
			afterLongSilence: draft.afterLongSilence.trim(),
			disagreementOrBoundary: draft.disagreementOrBoundary.trim()
		}
	};
}

const previewPromptText = $derived(
	buildPromptPreview(detail, editing ? currentPatch() : null, promptMode)
);

function toggleTrait(tag: string): void {
	if (draft.traits.includes(tag)) {
		if (draft.traits.length <= 1) {
			toast.show('성향 태그는 최소 1개 이상 선택해 주세요');
			return;
		}
		draft.traits = draft.traits.filter((item) => item !== tag);
	} else {
		draft.traits = [...draft.traits, tag];
	}
}

const IDENTIFIER_PATTERN = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/;

function nextUniqueId(prefix: string, existing: Set<string>): string {
	let n = existing.size + 1;
	while (existing.has(`${prefix}_${n}`)) {
		n += 1;
	}
	return `${prefix}_${n}`;
}

function addTrusted(): void {
	if (!addingTrustedStage) {
		return;
	}
	const detailText = newTrusted.detail.trim();
	if (!detailText) {
		toast.show('공개할 속내 내용을 입력해 주세요');
		return;
	}
	const existingKeys = new Set(draft.trusted.map((t) => t.key));
	const rawKey = newTrusted.key.trim();
	const key = rawKey || nextUniqueId('note', existingKeys);
	if (!IDENTIFIER_PATTERN.test(key)) {
		toast.show('키는 영문·숫자로 시작하고 영문·숫자·밑줄·하이픈만 쓸 수 있어요');
		return;
	}
	if (existingKeys.has(key)) {
		toast.show('이미 사용 중인 속내 키예요');
		return;
	}
	draft.trusted = [...draft.trusted, { key, minToneStage: addingTrustedStage, detail: detailText }];
	newTrusted = { key: '', detail: '' };
	addingTrustedStage = null;
}

function toggleTrustedStage(idx: number): void {
	draft.trusted = draft.trusted.map((item, i) =>
		i === idx ? { ...item, minToneStage: item.minToneStage === 2 ? 3 : 2 } : item
	);
}

function removeTrusted(idx: number): void {
	draft.trusted = draft.trusted.filter((_, i) => i !== idx);
}

function addPerson(): void {
	const relationship = newPerson.relationship.trim();
	const history = newPerson.history.trim();
	if (!relationship || !history) {
		toast.show('관계와 설명을 모두 입력해 주세요');
		return;
	}
	if (draft.people.length >= 5) {
		toast.show('주변 인물은 최대 5명까지 등록할 수 있어요');
		return;
	}
	const existingIds = new Set(draft.people.map((rel) => rel.id));
	draft.people = [
		...draft.people,
		{ id: nextUniqueId('person', existingIds), relationship, history }
	];
	newPerson = { relationship: '', history: '' };
	addingPerson = false;
}

function removePerson(idx: number): void {
	if (draft.people.length <= 3) {
		toast.show('주변 인물은 최소 3명 유지해야 해요');
		return;
	}
	draft.people = draft.people.filter((_, i) => i !== idx);
}

async function save(): Promise<void> {
	const ok = await onSaveOverride(currentPatch());
	if (ok) {
		editing = false;
		addingTrustedStage = null;
		addingPerson = false;
	}
}

async function copyText(text: string, msg: string): Promise<void> {
	if (!navigator.clipboard) {
		toast.show('이 환경에서는 클립보드 복사를 사용할 수 없어요');
		return;
	}
	try {
		await navigator.clipboard.writeText(text);
		toast.show(msg);
	} catch {
		toast.show('복사하지 못했어요');
	}
}

async function runDryRun(): Promise<void> {
	const res = await onDryRun({
		stage: dryRunStage,
		letter: dryRunInput.trim(),
		override: editing ? currentPatch() : undefined
	});
	if (res) {
		dryRunResult = res;
	}
}
</script>

<div class="grid gap-5">
	<div class="flex flex-wrap items-center justify-between gap-2 rounded-panel border border-hairline bg-card px-4 py-3">
		<div class="flex flex-wrap items-center gap-2 text-caption text-ink-2">
			{#if detail.overridden}
				<Badge tone="warn" class="text-micro">YAML 오버라이드됨</Badge>
				<span>DB 오버라이드 값이 기본 시트 위에 적용 중이에요.</span>
			{:else}
				<Badge tone="neutral" class="text-micro">기본 YAML</Badge>
				<span>저장소 <code>personas/{detail.id}.yaml</code> 원본 상태예요.</span>
			{/if}
		</div>

		<div class="flex flex-wrap items-center gap-2">
			{#if editing}
				<Button variant="outline" size="sm" class="min-h-9 rounded-tile" onclick={() => { editing = false; }}>
					<X size={13} aria-hidden="true" />
					<span>취소</span>
				</Button>
				<Button size="sm" disabled={actionBusy} class="min-h-9 rounded-tile" onclick={() => void save()}>
					<Check size={13} aria-hidden="true" />
					<span>저장</span>
				</Button>
			{:else}
				<Button
					variant="outline"
					size="sm"
					class="min-h-9 cursor-pointer rounded-tile"
					onclick={() => void copyText(buildPersonaYamlSnippet(detail), `${detail.id} YAML을 복사했어요`)}
				>
					<Copy size={13} aria-hidden="true" />
					<span>YAML 복사</span>
				</Button>
				{#if detail.overridden}
					<Button
						variant="outline"
						size="sm"
						disabled={actionBusy}
						class="min-h-9 cursor-pointer rounded-tile text-confirm-ink hover:bg-confirm-bg"
						onclick={() => {
							confirmResetOpen = true;
						}}
					>
						<RotateCcw size={13} aria-hidden="true" />
						<span>기본값으로 되돌리기</span>
					</Button>
				{/if}
				<Button bind:ref={editButtonRef} size="sm" disabled={actionBusy} class="min-h-9 cursor-pointer rounded-tile" onclick={startEdit}>
					<Pencil size={13} aria-hidden="true" />
					<span>편집</span>
				</Button>
			{/if}
		</div>
	</div>

	<Card variant="bordered" class="gap-4 rounded-panel p-5">
		<div>
			<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
				<Lock size={17} class="text-accent" aria-hidden="true" />
				<span>친밀도 단계와 속내 해금</span>
			</h3>
			<p class="mt-0.5 text-micro text-ink-3">
				서버가 왕복 횟수와 경과 일수로 단계를 자동 해금합니다. 각 단계 아래에 도달 시 공개될 속내를 배치합니다.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
			{#each RELATIONSHIP_STAGES as meta (meta.stage)}
				{@const stageItems = (editing ? draft.trusted : detail.trusted)
					.map((item, idx) => ({ item, idx }))
					.filter(({ item }) => item.minToneStage === meta.stage)}
				<div class="flex min-w-0 flex-col gap-2.5 rounded-panel border border-hairline bg-tile/70 p-3.5">
					<div class="flex flex-wrap items-center justify-between gap-1.5 border-b border-hairline pb-2">
						<div class="grid gap-0.5">
							<strong class="text-caption font-bold text-ink-1">{meta.title}</strong>
							<span class="text-micro font-semibold text-accent tnum">{meta.condition}</span>
						</div>
						<Badge tone={meta.stage === 1 ? 'neutral' : meta.stage === 2 ? 'info' : 'accent'} class="text-micro">
							{meta.stage === 1 ? '기본' : `${stageItems.length}개`}
						</Badge>
					</div>

					{#if meta.stage === 1}
						<p class="text-caption leading-relaxed text-ink-2">
							{meta.unlock}. 별도 속내 없이 공개 프로필과 일상 이야기로만 편지를 주고받습니다.
						</p>
					{:else}
						<div class="grid gap-2">
							{#each stageItems as { item, idx } (`${item.key}-${idx}`)}
								<div class="grid gap-1.5 rounded-tile border border-hairline bg-card p-2.5 text-caption">
									{#if editing}
										<div class="flex flex-wrap items-center justify-between gap-1">
											<span class="text-micro font-bold text-ink-3">{item.key}</span>
											<div class="flex items-center gap-1">
												<Button
													variant="outline"
													size="sm"
													class="min-h-7 rounded-tile px-2 text-micro"
													onclick={() => toggleTrustedStage(idx)}
												>
													{meta.stage === 2 ? '3단계로 이동' : '2단계로 이동'}
												</Button>
												<Button
													variant="ghost"
													size="sm"
													aria-label="{item.key} 속내 삭제"
													class="min-h-7 rounded-tile px-1.5 text-error-ink hover:bg-error-bg"
													onclick={() => removeTrusted(idx)}
												>
													<Trash2 size={12} aria-hidden="true" />
												</Button>
											</div>
										</div>
										<Textarea
											aria-label="{item.key} 속내 내용"
											rows={2}
											class="bg-tile text-caption"
											bind:value={draft.trusted[idx].detail}
										/>
									{:else}
										<span class="text-micro font-semibold text-ink-3">{item.key}</span>
										<p class="leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{item.detail}</p>
									{/if}
								</div>
							{:else}
								<p class="rounded-tile bg-card/60 px-2.5 py-3 text-center text-micro text-ink-3">
									등록된 {meta.stage}단계 속내가 없어요.
								</p>
							{/each}

							{#if editing}
								{#if addingTrustedStage === meta.stage}
									<div class="grid gap-1.5 rounded-tile border border-accent/40 bg-accent-soft/40 p-2.5">
										<Input aria-label="새 속내 키" placeholder="영문 키 (예: quiet_dream)" class="min-h-8 bg-card text-micro" bind:value={newTrusted.key} />
										<Textarea aria-label="새 속내 내용" rows={2} placeholder="{meta.stage}단계에서 털어놓을 속내" class="bg-card text-caption" bind:value={newTrusted.detail} />
										<div class="flex justify-end gap-1">
											<Button variant="outline" size="sm" class="min-h-7 rounded-tile bg-card text-micro" onclick={() => { addingTrustedStage = null; }}>취소</Button>
											<Button size="sm" class="min-h-7 rounded-tile text-micro" onclick={addTrusted}>추가</Button>
										</div>
									</div>
								{:else}
									<Button
										variant="outline"
										size="sm"
										class="min-h-8 cursor-pointer rounded-tile border-dashed bg-card/70 text-micro text-ink-2 hover:bg-card"
										onclick={() => {
											newTrusted = { key: '', detail: '' };
											addingTrustedStage = meta.stage as 2 | 3;
										}}
									>
										<Plus size={12} aria-hidden="true" />
										<span>{meta.stage}단계 속내 추가</span>
									</Button>
								{/if}
							{/if}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</Card>

	<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
		<div class="grid min-w-0 gap-5 lg:col-span-7">
			<Card variant="bordered" class="gap-4 rounded-panel p-5">
				<div class="grid gap-1">
					<p class="text-caption text-ink-2">
						{p.age}세 · {personaGenderLabel(p.gender)} · {p.city}, {p.country} · {languageName(p.language)}
					</p>
					<p class="text-micro text-ink-3 tnum">
						고향 {p.hometown} · 생년월일 {p.birthDate} · 시차 {p.zone} · 거리 {p.distanceKm.toLocaleString('en-US')}km · v{detail.version} ({detail.asOf})
					</p>
				</div>

				{#if editing}
					<div class="grid gap-3 rounded-tile bg-tile p-3.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">한 줄 소개</span>
							<Input aria-label="한 줄 소개" class="min-h-10 bg-card text-caption" bind:value={draft.quote} />
						</label>

						<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">방언 · 지역어</span>
								<NativeSelect aria-label="방언 지역어" class="min-h-10 bg-card text-caption" bind:value={draft.languageVariety}>
									<option value="">기본</option>
									{#each varietyOptionsFor(p.language) as opt (opt.value)}
										<option value={opt.value}>{opt.label}</option>
									{/each}
								</NativeSelect>
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">말투 결</span>
								<NativeSelect aria-label="말투 결" class="min-h-10 bg-card text-caption" bind:value={draft.voiceRegister}>
									<option value="">기본</option>
									{#each registerOptionsFor(p.language) as opt (opt.value)}
										<option value={opt.value}>{opt.label}</option>
									{/each}
								</NativeSelect>
							</label>
						</div>

						<div class="grid gap-1.5">
							<span class="text-micro font-bold text-ink-3">내부 성향 태그 (사용자 화면 비노출)</span>
							<div class="flex flex-wrap gap-1.5">
								{#each TRAIT_EDITOR_OPTIONS as tag (tag)}
									{@const active = draft.traits.includes(tag)}
									<Button
										variant="unstyled"
										size="none"
										aria-pressed={active}
										class="inline-flex min-h-8 cursor-pointer items-center rounded-full border px-3 text-micro font-semibold transition-colors {active
											? 'border-accent bg-accent text-on-accent'
											: 'border-hairline bg-card text-ink-2 hover:bg-canvas'}"
										onclick={() => toggleTrait(tag)}
									>
										{tag}
									</Button>
								{/each}
							</div>
						</div>

						<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">답장 간격</span>
								<NativeSelect aria-label="답장 간격" class="min-h-10 bg-card text-caption" bind:value={draft.replyTempo}>
									<option value="hours_to_day">몇 시간~하루</option>
									<option value="half_day_to_day">반나절~하루</option>
									<option value="day_to_few_days">하루~며칠</option>
									<option value="weekend_batch">주말 몰아서</option>
								</NativeSelect>
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">생활 유형</span>
								<NativeSelect aria-label="생활 유형" class="min-h-10 bg-card text-caption" bind:value={draft.scheduleProfile}>
									<option value="weekday_office">평일 근무</option>
									<option value="evening_shift">저녁 교대</option>
									<option value="flexible_remote">유연 · 원격</option>
									<option value="weekend_retail">주말 매장 근무</option>
								</NativeSelect>
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">사진 빈도</span>
								<NativeSelect aria-label="사진 빈도" class="min-h-10 bg-card text-caption" bind:value={draft.photoCadence}>
									<option value="rare">드물게</option>
									<option value="occasional">가끔</option>
									<option value="frequent">자주</option>
								</NativeSelect>
							</label>
						</div>

						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">관심사 (쉼표 구분)</span>
							<Input aria-label="관심사" class="min-h-10 bg-card text-caption" bind:value={draft.interests} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">비관심사 (쉼표 구분)</span>
							<Input aria-label="비관심사" class="min-h-10 bg-card text-caption" bind:value={draft.dislikes} />
						</label>
					</div>
				{:else}
					{#if p.quote}
						<blockquote lang={nativeLang} class="pp-letter-font m-0 rounded-tile border-l-2 border-accent bg-accent-soft px-3.5 py-2.5 text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">
							“{p.quote}”
						</blockquote>
					{/if}

					<div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
						<div class="rounded-tile bg-tile p-3">
							<p class="text-micro font-bold text-ink-3">방언 · 지역어</p>
							<p class="mt-0.5 text-caption font-semibold text-ink-1">{varietyLabel(p.languageVariety)}</p>
						</div>
						<div class="rounded-tile bg-tile p-3">
							<p class="text-micro font-bold text-ink-3">말투 결</p>
							<p class="mt-0.5 text-caption font-semibold text-ink-1">{registerLabel(p.voiceRegister)}</p>
						</div>
						<div class="rounded-tile bg-tile p-3">
							<p class="text-micro font-bold text-ink-3">답장 간격</p>
							<p class="mt-0.5 text-caption font-semibold text-ink-1">{p.paceLabel || replyTempoLabel(p.replyTempo)}</p>
						</div>
						<div class="rounded-tile bg-tile p-3">
							<p class="text-micro font-bold text-ink-3">생활 유형</p>
							<p class="mt-0.5 text-caption font-semibold text-ink-1">{scheduleProfileLabel(p.scheduleProfile)}</p>
						</div>
						<div class="rounded-tile bg-tile p-3">
							<p class="text-micro font-bold text-ink-3">사진 빈도</p>
							<p class="mt-0.5 text-caption font-semibold text-ink-1">{photoCadenceLabel(p.photoCadence)}</p>
						</div>
					</div>

					<div class="grid gap-1.5">
						<p class="text-micro font-bold text-ink-3">내부 성향 태그 (사용자 화면 비노출)</p>
						<div class="flex flex-wrap gap-1.5">
							{#each p.traits.filter((t) => (TRAIT_EDITOR_OPTIONS as readonly string[]).includes(t)) as trait (trait)}
								<Badge tone="neutral" class="text-micro">{trait}</Badge>
							{/each}
						</div>
					</div>

					<div class="grid gap-3 border-t border-hairline pt-4 sm:grid-cols-2">
						<div class="grid gap-1.5">
							<p class="text-micro font-bold text-ink-3">관심사</p>
							<div class="flex flex-wrap gap-1.5">
								{#each p.interests as item, idx (`${item}-${idx}`)}
									<Badge tone="ok" class="text-micro">{item}</Badge>
								{/each}
							</div>
						</div>
						<div class="grid gap-1.5">
							<p class="text-micro font-bold text-ink-3">비관심사</p>
							<div class="flex flex-wrap gap-1.5">
								{#each p.dislikes as item, idx (`${item}-${idx}`)}
									<Badge tone="outline" class="text-micro">{item}</Badge>
								{/each}
							</div>
						</div>
					</div>
				{/if}
			</Card>

			<Card variant="bordered" class="gap-3 rounded-panel p-5">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<UserRound size={17} class="text-accent" aria-hidden="true" />
					<span>자기소개 · 동네 이야기</span>
				</h3>
				{#if editing}
					<div class="grid gap-2.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">원어 자기소개</span>
							<Textarea aria-label="원어 자기소개" rows={3} class="bg-tile text-caption" bind:value={draft.aboutNative} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">한국어 자기소개</span>
							<Textarea aria-label="한국어 자기소개" rows={3} class="bg-tile text-caption" bind:value={draft.about} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">동네 이야기</span>
							<Textarea aria-label="동네 이야기" rows={2} class="bg-tile text-caption" bind:value={draft.hometownNote} />
						</label>
					</div>
				{:else}
					{#if p.aboutNative}
						<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{p.aboutNative}</p>
					{/if}
					<p class="rounded-tile bg-tile p-3.5 text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">{p.about}</p>
					<p class="border-t border-hairline pt-3 text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">{p.hometownNote}</p>
				{/if}
			</Card>

			<Card variant="bordered" class="gap-3 rounded-panel p-5">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
						<Users size={17} class="text-accent" aria-hidden="true" />
						<span>생활 배경 · 주변 인물</span>
					</h3>
					<Badge tone="neutral" class="text-micro">월드 틱 재료 · {(editing ? draft.people : detail.base.people).length}/5명</Badge>
				</div>

				{#if editing}
					<div class="grid gap-2.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">평일 · 주말 일과</span>
							<Textarea aria-label="평일 주말 일과" rows={2} class="bg-tile text-caption" bind:value={draft.routine} />
						</label>
						<div class="grid gap-2 sm:grid-cols-2">
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">평소 소비 습관</span>
								<Input aria-label="평소 소비 습관" class="min-h-10 bg-tile text-caption" bind:value={draft.usual} />
							</label>
							<label class="grid gap-1">
								<span class="text-micro font-bold text-ink-3">지갑이 열리는 예외</span>
								<Input aria-label="소비 예외" class="min-h-10 bg-tile text-caption" bind:value={draft.exception} />
							</label>
						</div>

						<div class="grid gap-2 border-t border-hairline pt-3">
							<div class="flex items-center justify-between gap-2">
								<span class="text-micro font-bold text-ink-3">주변 인물 (3~5명)</span>
								{#if !addingPerson && draft.people.length < 5}
									<Button variant="outline" size="sm" class="min-h-7 rounded-tile px-2 text-micro" onclick={() => { addingPerson = true; }}>
										<Plus size={12} aria-hidden="true" />
										<span>인물 추가</span>
									</Button>
								{/if}
							</div>

							{#if addingPerson}
								<div class="grid gap-1.5 rounded-tile border border-accent/40 bg-accent-soft/40 p-2.5">
									<Input aria-label="새 인물 관계" placeholder="관계 · 호칭" class="min-h-9 bg-card text-caption" bind:value={newPerson.relationship} />
									<Input aria-label="새 인물 설명" placeholder="함께 얽힌 사연이나 분위기" class="min-h-9 bg-card text-caption" bind:value={newPerson.history} />
									<div class="flex justify-end gap-1">
										<Button variant="outline" size="sm" class="min-h-7 rounded-tile bg-card text-micro" onclick={() => { addingPerson = false; }}>취소</Button>
										<Button size="sm" class="min-h-7 rounded-tile text-micro" onclick={addPerson}>추가</Button>
									</div>
								</div>
							{/if}

							{#each draft.people as rel, idx (rel.id)}
								<div class="grid gap-1.5 rounded-tile bg-tile p-2.5">
									<div class="flex items-center gap-2">
										<Input aria-label="인물 {idx + 1} 관계" class="min-h-8 bg-card text-caption font-semibold" bind:value={draft.people[idx].relationship} />
										<Button
											variant="ghost"
											size="sm"
											aria-label="인물 {idx + 1} 삭제"
											class="min-h-8 shrink-0 rounded-tile px-2 text-error-ink hover:bg-error-bg"
											onclick={() => removePerson(idx)}
										>
											<Trash2 size={13} aria-hidden="true" />
										</Button>
									</div>
									<Input aria-label="인물 {idx + 1} 설명" class="min-h-8 bg-card text-caption" bind:value={draft.people[idx].history} />
								</div>
							{/each}
						</div>
					</div>
				{:else}
					<dl class="grid gap-2.5 text-caption">
						<div class="rounded-tile bg-tile p-3">
							<dt class="text-micro font-bold text-ink-3">평일 · 주말 일과</dt>
							<dd class="mt-0.5 text-ink-1 [overflow-wrap:anywhere]">{detail.base.weekdayAndWeekendRoutine}</dd>
						</div>
						<div class="rounded-tile bg-tile p-3">
							<dt class="text-micro font-bold text-ink-3">소비 습관의 모순</dt>
							<dd class="mt-0.5 text-ink-1 [overflow-wrap:anywhere]">
								{detail.base.moneyContradiction.usual} / 예외: {detail.base.moneyContradiction.exception}
							</dd>
						</div>
					</dl>
					<div class="grid gap-2 border-t border-hairline pt-3">
						{#each detail.base.people as rel (rel.id)}
							<div class="rounded-tile bg-tile px-3 py-2 text-caption">
								<strong class="text-ink-1">{rel.relationship}</strong>
								<p class="mt-0.5 text-ink-2 [overflow-wrap:anywhere]">{rel.history}</p>
							</div>
						{/each}
					</div>
				{/if}
			</Card>

			<Card variant="bordered" class="gap-3 rounded-panel border-dashed bg-tile/60 p-5">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
						<Lock size={16} class="text-ink-3" aria-hidden="true" />
						<span>고정 식별자 · 사진 매니페스트</span>
					</h3>
					<Badge tone="neutral" class="text-micro">읽기 전용 · 저장소/스키마 고정</Badge>
				</div>
				<dl class="grid grid-cols-1 gap-2 text-caption sm:grid-cols-3">
					<div class="rounded-tile bg-card px-3 py-2">
						<dt class="text-micro font-bold text-ink-3">persona_id</dt>
						<dd class="font-semibold text-ink-1">{detail.id}</dd>
					</div>
					<div class="rounded-tile bg-card px-3 py-2">
						<dt class="text-micro font-bold text-ink-3">primary_language</dt>
						<dd class="font-semibold text-ink-1">{p.language}</dd>
					</div>
					<div class="rounded-tile bg-card px-3 py-2">
						<dt class="text-micro font-bold text-ink-3">avatar_photo_id</dt>
						<dd class="font-semibold text-ink-1">{p.avatarPhotoId}</dd>
					</div>
				</dl>
				<div class="grid gap-1.5">
					{#each detail.photoCatalog as photo (photo.id)}
						<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-card px-3 py-2 text-caption">
							<strong class="text-ink-1">{photo.id}</strong>
							<span class="text-micro text-ink-3 [overflow-wrap:anywhere]">{photo.caption}</span>
						</div>
					{/each}
				</div>
			</Card>
		</div>

		<div class="grid min-w-0 gap-5 lg:col-span-5">
			<Card variant="bordered" class="gap-3 rounded-panel p-5">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<MessageSquareText size={17} class="text-accent" aria-hidden="true" />
					<span>말투 · 대화 원칙</span>
				</h3>

				<div class="flex items-start gap-2 rounded-tile border border-accent/25 bg-accent-soft px-3 py-2.5 text-micro leading-relaxed text-ink-1">
					<ShieldCheck size={14} class="mt-0.5 shrink-0 text-accent" aria-hidden="true" />
					<span>
						<strong>공통 안전 원칙 자동 적용</strong> — 실제 만남 약속 · 개인 연락처 · 정확한 주소 비공개(모든 AI 펜팔 공통). 아래에는 이 캐릭터만의 응대·거절 스타일만 적습니다.
					</span>
				</div>

				{#if editing}
					<div class="grid gap-2.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">말투 · 친밀도 변화</span>
							<Textarea aria-label="말투 변화" rows={2} class="bg-tile text-caption" bind:value={draft.register} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">문장 길이 · 리듬</span>
							<Textarea aria-label="문장 길이 리듬" rows={2} class="bg-tile text-caption" bind:value={draft.lengthRhythm} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">피하는 표현 (쉼표 구분)</span>
							<Input aria-label="피하는 표현" class="min-h-10 bg-tile text-caption" bind:value={draft.avoids} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">대화 원칙 · 거절 스타일 (줄바꿈 구분)</span>
							<Textarea aria-label="대화 원칙 거절 스타일" rows={3} class="bg-tile text-caption" bind:value={draft.boundaries} />
						</label>
					</div>
				{:else}
					<dl class="grid gap-2.5 text-caption">
						<div>
							<dt class="text-micro font-bold text-ink-3">말투 · 친밀도 변화</dt>
							<dd class="mt-0.5 text-ink-1 [overflow-wrap:anywhere]">{detail.base.voice.register}</dd>
						</div>
						<div>
							<dt class="text-micro font-bold text-ink-3">문장 길이 · 리듬</dt>
							<dd class="mt-0.5 text-ink-1 [overflow-wrap:anywhere]">{detail.base.voice.lengthRhythm}</dd>
						</div>
						<div>
							<dt class="text-micro font-bold text-ink-3">피하는 표현</dt>
							<dd class="mt-1 flex flex-wrap gap-1.5">
								{#each detail.base.voice.avoids as avoid, idx (`${avoid}-${idx}`)}
									<Badge tone="outline" class="text-micro">{avoid}</Badge>
								{/each}
							</dd>
						</div>
						<div>
							<dt class="text-micro font-bold text-ink-3">대화 원칙 · 거절 스타일</dt>
							<dd class="mt-1 grid gap-1.5">
								{#each detail.boundaries as boundary, idx (`${boundary}-${idx}`)}
									<p class="rounded-tile bg-tile px-3 py-2 text-ink-2 [overflow-wrap:anywhere]">{boundary}</p>
								{/each}
							</dd>
						</div>
					</dl>
				{/if}
			</Card>

			<Card variant="bordered" class="gap-3 rounded-panel p-5">
				<h3 class="text-base font-bold text-ink-1">대표 예시 편지 3통</h3>
				{#if editing}
					<div class="grid gap-2.5 text-caption">
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">평소 일상</span>
							<Textarea aria-label="평소 일상 예시" rows={2} class="bg-tile text-caption" bind:value={draft.ordinaryDay} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">오랜 공백 뒤</span>
							<Textarea aria-label="오랜 공백 뒤 예시" rows={2} class="bg-tile text-caption" bind:value={draft.afterLongSilence} />
						</label>
						<label class="grid gap-1">
							<span class="text-micro font-bold text-ink-3">의견 차이 · 거절</span>
							<Textarea aria-label="의견 차이 거절 예시" rows={2} class="bg-tile text-caption" bind:value={draft.disagreementOrBoundary} />
						</label>
					</div>
				{:else}
					<div class="grid gap-2.5">
						{#each [
							{ label: '평소 일상', text: detail.base.voice.sampleLetters.ordinaryDay },
							{ label: '오랜 공백 뒤', text: detail.base.voice.sampleLetters.afterLongSilence },
							{ label: '의견 차이 · 거절', text: detail.base.voice.sampleLetters.disagreementOrBoundary }
						] as sample (sample.label)}
							<div class="grid gap-1 rounded-tile bg-tile p-3">
								<p class="text-micro font-bold text-ink-3">{sample.label}</p>
								<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed text-ink-1 [overflow-wrap:anywhere]">{sample.text}</p>
							</div>
						{/each}
					</div>
				{/if}
			</Card>
		</div>
	</div>

	<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
		<Card variant="bordered" class="gap-3 rounded-panel p-5 lg:col-span-7">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<Code2 size={17} class="text-accent" aria-hidden="true" />
					<span>프롬프트 미리보기</span>
				</h3>
				<div class="flex flex-wrap items-center gap-2">
					<span class="text-micro font-semibold text-ink-3 tnum">{previewPromptText.length}자</span>
					<Button
						variant="outline"
						size="sm"
						class="min-h-8 cursor-pointer rounded-tile px-2.5 text-micro"
						onclick={() => void copyText(previewPromptText, '조립된 프롬프트를 복사했어요')}
					>
						<Copy size={12} aria-hidden="true" />
						<span>프롬프트 복사</span>
					</Button>
				</div>
			</div>

			<div role="tablist" aria-label="프롬프트 미리보기 모드" class="inline-flex flex-wrap items-center gap-1 rounded-tile bg-tile p-1">
				{#each [
					{ id: 'world', label: '월드 틱' },
					{ id: '1', label: '1단계' },
					{ id: '2', label: '2단계' },
					{ id: '3', label: '3단계' }
				] as mode (mode.id)}
					<Button
						variant="unstyled"
						size="none"
						role="tab"
						aria-selected={promptMode === mode.id}
						class="min-h-8 cursor-pointer rounded-lg px-3 text-caption font-semibold transition-colors {promptMode === mode.id
							? 'bg-card text-ink-1 shadow-xs'
							: 'text-ink-2 hover:text-ink-1'}"
						onclick={() => {
							promptMode = mode.id as 'world' | '1' | '2' | '3';
						}}
					>
						{mode.label}
					</Button>
				{/each}
			</div>

			<pre class="m-0 max-h-80 overflow-auto rounded-tile border border-hairline bg-tile p-3.5 text-xs leading-relaxed whitespace-pre-wrap text-ink-1 [overflow-wrap:anywhere]">{previewPromptText}</pre>
			<p class="text-micro text-ink-3">
				{editing
					? '편집 중인 변경 사항이 실시간으로 반영되어 있습니다.'
					: '실제 서버 프롬프트 조립 규칙과 동일한 단계별 공개 범위를 보여줍니다.'}
			</p>
		</Card>

		<Card variant="bordered" class="gap-3 rounded-panel p-5 lg:col-span-5">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h3 class="flex items-center gap-2 text-base font-bold text-ink-1">
					<Send size={17} class="text-accent" aria-hidden="true" />
					<span>한 줄 답장 테스트 (드라이런)</span>
				</h3>
				<Badge tone="neutral" class="text-micro">DB 미저장</Badge>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<div class="w-32">
					<NativeSelect aria-label="테스트 친밀도 단계" class="min-h-9 bg-tile text-caption font-semibold" bind:value={dryRunStage}>
						<option value={1}>1단계 (기본)</option>
						<option value={2}>2단계 (친숙)</option>
						<option value={3}>3단계 (깊은 신뢰)</option>
					</NativeSelect>
				</div>
				<div class="flex flex-wrap gap-1">
					{#each Object.entries(DRY_RUN_PRESETS) as [key, preset] (key)}
						<Button
							variant="outline"
							size="sm"
							class="min-h-8 cursor-pointer rounded-full px-2.5 text-micro {dryRunPreset === key ? 'border-accent bg-accent-soft text-accent' : ''}"
							onclick={() => {
								dryRunPreset = key as keyof typeof DRY_RUN_PRESETS;
								dryRunInput = preset.text;
							}}
						>
							{preset.label}
						</Button>
					{/each}
				</div>
			</div>

			<Textarea
				aria-label="테스트 편지 입력"
				rows={3}
				maxlength={2000}
				placeholder="상대에게 보낼 테스트 편지 한 줄을 입력하세요"
				class="bg-tile text-caption"
				bind:value={dryRunInput}
			/>

			<div class="flex flex-wrap items-center justify-between gap-2">
				<span class="text-micro text-ink-3">예산 원장 경유 · 편지/기억 미저장</span>
				<Button
					size="sm"
					disabled={actionBusy || !canRunAi || !dryRunInput.trim()}
					class="min-h-9 cursor-pointer rounded-tile"
					onclick={() => void runDryRun()}
				>
					<Sparkles size={13} aria-hidden="true" />
					<span>답장 테스트</span>
				</Button>
			</div>

			{#if dryRunResult}
				<div class="grid gap-2 rounded-tile border border-accent/30 bg-accent-soft/50 p-3.5 text-caption">
					<div class="flex flex-wrap items-center gap-1.5">
						<Badge tone="outline" class="bg-card text-micro">{dryRunStage}단계</Badge>
						<Badge tone="outline" class="bg-card text-micro">{dryRunResult.model}</Badge>
					</div>
					<p lang={nativeLang} class="pp-letter-font text-sm leading-relaxed whitespace-pre-line text-ink-1 [overflow-wrap:anywhere]">
						{dryRunResult.reply}
					</p>
				</div>
			{/if}
		</Card>
	</div>
</div>

<ModalDialog
	open={confirmResetOpen}
	placement="center"
	label="기본 YAML로 되돌리기 확인"
	fallbackFocus={editButtonRef ?? undefined}
	onClose={() => {
		confirmResetOpen = false;
	}}
>
	<div class="grid w-full max-w-sm gap-4 rounded-panel border border-hairline bg-card p-5 text-ink-1 shadow-lg">
		<div class="grid gap-1.5">
			<h3 class="text-base font-bold text-ink-1">기본 YAML로 되돌리기</h3>
			<p class="text-caption leading-relaxed text-ink-2">
				DB 오버라이드를 삭제하고 기본 YAML 값으로 되돌릴까요?
			</p>
		</div>
		<div class="flex flex-wrap justify-end gap-2">
			<Button
				variant="outline"
				size="sm"
				class="min-h-9 cursor-pointer rounded-tile"
				onclick={() => {
					confirmResetOpen = false;
				}}
			>
				취소
			</Button>
			<Button
				variant="confirm"
				size="sm"
				disabled={actionBusy}
				class="min-h-9 cursor-pointer rounded-tile"
				onclick={() => {
					confirmResetOpen = false;
					void onResetOverride();
				}}
			>
				되돌리기
			</Button>
		</div>
	</div>
</ModalDialog>
