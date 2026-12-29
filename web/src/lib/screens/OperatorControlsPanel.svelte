<script lang="ts">
import { untrack } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Checkbox } from '#lib/components/ui/checkbox/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import { Radio } from '#lib/components/ui/radio/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import {
	type AdminReport,
	buildModelOptions,
	formatModelCallEstimate,
	formatModelRateSummary
} from '#lib/domain/operator.ts';

interface Props {
	data: AdminReport;
	busy: boolean;
	onIssueInvite: () => Promise<{ code?: string; error?: string }>;
	onIssueRecovery: (user: string) => Promise<{ code?: string; error?: string }>;
	onSaveSettings: (settings: {
		limit: number;
		models: string[];
		paused: boolean;
	}) => Promise<{ error?: string }>;
	onRetryJob: (jobId: string) => Promise<{ error?: string }>;
	onAbandonJob: (jobId: string) => Promise<{ error?: string }>;
}

let {
	data,
	busy,
	onIssueInvite,
	onIssueRecovery,
	onSaveSettings,
	onRetryJob,
	onAbandonJob
}: Props = $props();

const uid = $props.id();
const limitId = `${uid}-limit`;
const modelId = `${uid}-model`;
const pauseId = `${uid}-pause`;

let limit = $state(untrack(() => data.limit / 1_000_000));
let model = $state(untrack(() => data.models[0] ?? ''));
let paused = $state(untrack(() => data.paused));
let user = $state('');
let link = $state('');
let copied = $state(false);
let error = $state('');

const modelOptions = $derived(buildModelOptions(data));
const heldJobs = $derived(
	data.queue.filter((j) => j.status === 'failed_hold' || j.status === 'budget_hold')
);

async function copyLink(): Promise<void> {
	if (!navigator.clipboard) {
		copied = false;
		return;
	}
	try {
		await navigator.clipboard.writeText(link);
		copied = true;
	} catch {
		copied = false;
	}
}

async function runCodeAction(fn: () => Promise<{ code?: string; error?: string }>): Promise<void> {
	link = '';
	copied = false;
	error = '';
	const res = await fn();
	if (res.code) {
		link = `${location.origin}/#code=${res.code}`;
	}
	if (res.error) {
		error = res.error;
	}
}

async function runMutation(fn: () => Promise<{ error?: string }>): Promise<void> {
	link = '';
	error = '';
	const res = await fn();
	if (res.error) {
		error = res.error;
	}
}
</script>

<Card variant="bordered" class="gap-4 rounded-panel p-4 sm:p-5">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-hairline pb-3">
		<h2 class="text-base font-bold text-ink-1">운영 설정</h2>
	</div>

	<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4">
		<div class="grid min-w-0 gap-2.5">
			<h3 class="text-caption font-bold text-ink-2">일회용 링크</h3>
			<Button class="min-h-11 w-full rounded-tile text-sm" onclick={() => void runCodeAction(onIssueInvite)}>
				초대 발급 · 7일
			</Button>
			<NativeSelect
				aria-label="복구할 계정"
				class="min-h-10 bg-tile text-sm"
				bind:value={user}
				onchange={() => {
					link = '';
				}}
			>
				<option value="">복구할 계정 선택</option>
				{#each data.users as u (u.id)}
					<option value={u.id}>{u.name || ''} #{u.id}</option>
				{/each}
			</NativeSelect>
			<Button
				class="min-h-11 w-full rounded-tile text-sm"
				disabled={!user}
				onclick={() => void runCodeAction(() => onIssueRecovery(user))}
			>
				복구 링크 발급 · 24시간
			</Button>
			{#if link}
				<div class="grid gap-2 rounded-tile bg-confirm-bg p-3 text-caption text-confirm-ink">
					<p>본인 확인 후 받는 사람에게만 전달하세요. 다시 조회할 수 없어요.</p>
					<Textarea class="p-2 text-xs" aria-label="발급한 링크" rows={2} readonly value={link} />
					<div class="flex flex-wrap gap-2">
						<Button variant="outline" size="sm" class="cursor-pointer rounded-tile" onclick={() => void copyLink()}>
							{copied ? '복사됨' : '복사'}
						</Button>
						<Button variant="outline" size="sm" class="cursor-pointer rounded-tile" onclick={() => { link = ''; copied = false; }}>
							링크 지우기
						</Button>
					</div>
				</div>
			{/if}
		</div>

		<form
			class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-t border-hairline pt-4"
			onsubmit={(e) => {
				e.preventDefault();
				void runMutation(() =>
					onSaveSettings({
						limit: Math.round(limit * 1_000_000),
						models: model.trim() ? [model.trim()] : [],
						paused
					})
				);
			}}
		>
			<h3 class="text-caption font-bold text-ink-2">예산 · 실행 제어</h3>
			<div class="grid gap-1">
				<Label for={limitId} class="font-semibold">월 예산 한도 (USD)</Label>
				<Input
					id={limitId}
					class="min-h-10 bg-tile text-sm"
					type="number"
					min="0"
					max="1000000"
					step="0.000001"
					required
					bind:value={limit}
				/>
			</div>
			<fieldset class="grid min-w-0 gap-2">
				<legend class="mb-1 text-caption font-semibold text-ink-1">사용할 AI 모델</legend>
				<div role="radiogroup" aria-label="사용할 AI 모델" class="grid min-w-0 gap-2">
					{#each modelOptions as option (option.id)}
						{@const estimate = formatModelCallEstimate(option)}
						{@const selected = model === option.id}
						<label
							class="grid min-h-11 min-w-0 cursor-pointer grid-cols-[auto_minmax(0,1fr)] items-start gap-2.5 rounded-tile border p-3 transition-colors {selected
								? 'border-accent bg-accent-soft/40'
								: 'border-hairline bg-tile'}"
						>
							<Radio
								name={modelId}
								value={option.id}
								checked={selected}
								onchange={() => {
									model = option.id;
								}}
								required={!paused}
								class="mt-0.5"
							/>
							<span class="grid min-w-0 gap-1">
								<span class="flex flex-wrap items-center gap-1.5">
									<span class="font-mono text-caption font-bold text-ink-1 [overflow-wrap:anywhere]">
										{option.id}
									</span>
									{#if option.isDefault}
										<Badge tone="outline" class="px-1.5 text-micro">기본</Badge>
									{/if}
									{#if option.level}
										<Badge tone="outline" class="px-1.5 text-micro">사고 {option.level}</Badge>
									{/if}
								</span>
								<span class="text-micro text-ink-2 tnum [overflow-wrap:anywhere]">
									{formatModelRateSummary(option)}
								</span>
								{#if estimate}
									<span class="text-micro text-ink-3 tnum [overflow-wrap:anywhere]">{estimate}</span>
								{/if}
							</span>
						</label>
					{:else}
						<p class="rounded-tile bg-tile px-3 py-2 text-caption text-ink-3">
							서버에 등록된 AI 모델이 없어요.
						</p>
					{/each}
				</div>
			</fieldset>
			<Label for={pauseId} class="min-h-10 cursor-pointer gap-2 text-sm font-semibold">
				<Checkbox id={pauseId} bind:checked={paused} />
				<span>AI 실행 일시중지</span>
			</Label>
			<Button type="submit" class="min-h-11 w-full rounded-tile text-sm">예산 설정 저장</Button>
		</form>

		{#if heldJobs.length > 0}
			<div class="grid min-w-0 gap-2 border-t border-hairline pt-4">
				<h3 class="text-caption font-bold text-ink-2">보류 중인 답장 · {heldJobs.length}건</h3>
				{#each heldJobs as j (j.id)}
					<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-tile p-2.5 text-caption">
						<strong class="min-w-0 [overflow-wrap:anywhere] text-ink-1">#{j.id} · {j.persona}</strong>
						<div class="flex shrink-0 items-center gap-1.5">
							<Button
								size="sm"
								class="cursor-pointer rounded-tile px-2.5 text-micro"
								onclick={() => void runMutation(() => onRetryJob(j.id))}
							>
								재시도
							</Button>
							<Button
								variant="destructive"
								size="sm"
								class="cursor-pointer rounded-tile px-2.5 text-micro"
								onclick={() => {
									if (window.confirm('이번 묶음의 답장을 포기하고 다음 편지로 넘어갈까요?')) {
										void runMutation(() => onAbandonJob(j.id));
									}
								}}
							>
								포기
							</Button>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</fieldset>

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}
</Card>
