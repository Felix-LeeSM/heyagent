<script lang="ts">
import { untrack } from 'svelte';
import type { AdminReport } from '#lib/admin.ts';
import { api } from '#lib/session.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	data: AdminReport;
	reload: () => Promise<void>;
	onOpenWorld?: () => void;
}

let { data, reload, onOpenWorld }: Props = $props();

let limit = $state(untrack(() => data.limit / 1_000_000));
let model = $state(untrack(() => data.models[0] ?? ''));
let paused = $state(untrack(() => data.paused));
let user = $state('');
let link = $state('');
let busy = $state(false);
let error = $state('');

const field =
	'mt-1 w-full min-w-0 rounded-tile border border-hairline bg-tile px-3 py-2 text-sm text-ink-1 focus:border-accent focus:outline-none';
const button =
	'min-h-11 cursor-pointer rounded-tile bg-accent px-3 text-sm font-bold text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:opacity-50';

async function act(path: string, body?: object, method = 'POST', successText?: string) {
	if (busy) {
		return;
	}
	busy = true;
	link = '';
	error = '';
	try {
		const result = await api<{ code: string } | undefined>(`admin/${path}`, method, body);
		if (result?.code) {
			link = `${location.origin}/#code=${result.code}`;
			toast.show('일회용 링크를 발급했어요');
		} else {
			if (successText) {
				toast.show(successText);
			}
			await reload();
		}
	} catch {
		error = '처리하지 못했어요. 현재 설정과 작업 상태를 확인해 주세요.';
	} finally {
		busy = false;
	}
}
</script>

<section class="grid min-w-0 gap-4 rounded-panel border border-hairline bg-card p-4 sm:p-5">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-hairline pb-3">
		<h2 class="text-base font-bold text-ink-1">운영 설정</h2>
		{#if onOpenWorld}
			<button
				type="button"
				class="cursor-pointer text-caption font-bold text-accent hover:underline"
				onclick={onOpenWorld}
			>
				월드 제어 열기
			</button>
		{/if}
	</div>

	<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4">
		<div class="grid min-w-0 gap-2.5">
			<h3 class="text-caption font-bold text-ink-2">일회용 링크</h3>
			<button type="button" class={button} onclick={() => act('invites')}>
				초대 발급 · 24시간
			</button>
			<select
				aria-label="복구할 계정"
				class={field}
				bind:value={user}
				onchange={() => {
					link = '';
				}}
			>
				<option value="">복구할 계정 선택</option>
				{#each data.users as u (u.id)}
					<option value={u.id}>{u.name || ''} #{u.id}</option>
				{/each}
			</select>
			<button
				type="button"
				class={button}
				disabled={!user}
				onclick={() => act('recovery-codes', { user })}
			>
				복구 링크 발급 · 15분
			</button>
			{#if link}
				<div class="grid gap-2 rounded-tile bg-confirm-bg p-3 text-caption text-confirm-ink">
					<p>본인 확인 후 받는 사람에게만 전달하세요. 다시 조회할 수 없어요.</p>
					<textarea class="w-full min-w-0 rounded-tile border border-hairline bg-card p-2 text-xs text-ink-1" aria-label="발급한 링크" rows="2" readonly value={link}></textarea>
					<button
						type="button"
						class="min-h-9 cursor-pointer rounded-tile border border-hairline bg-card text-caption font-bold text-ink-1 hover:bg-tile"
						onclick={() => {
							link = '';
						}}
					>
						링크 지우기
					</button>
				</div>
			{/if}
		</div>

		<form
			class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-t border-hairline pt-4"
			onsubmit={(e) => {
				e.preventDefault();
				void act(
					'settings',
					{
						limit: Math.round(limit * 1_000_000),
						models: model.trim() ? [model.trim()] : [],
						paused
					},
					'PATCH',
					'예산 설정을 저장했어요'
				);
			}}
		>
			<h3 class="text-caption font-bold text-ink-2">예산 · 호출 제어</h3>
			<label class="text-caption font-semibold text-ink-1">
				월 한도 (USD)
				<input class={field} type="number" min="0" max="1000000" step="0.000001" required bind:value={limit} />
			</label>
			<label class="text-caption font-semibold text-ink-1">
				서버에 설정한 모델 ID
				<input class={field} required={!paused} bind:value={model} />
			</label>
			<label class="inline-flex min-h-10 cursor-pointer items-center gap-2 text-sm font-semibold text-ink-1">
				<input type="checkbox" class="size-4 accent-accent" bind:checked={paused} />
				<span>유료 호출 중지</span>
			</label>
			<button type="submit" class={button}>예산 설정 저장</button>
		</form>

		<div class="grid min-w-0 gap-2 border-t border-hairline pt-4">
			<h3 class="text-caption font-bold text-ink-2">보류 중인 답장</h3>
			{#each data.queue.filter((j) => j.status === 'failed_hold' || j.status === 'budget_hold') as j (j.id)}
				<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-tile p-2.5 text-caption">
					<strong class="min-w-0 truncate text-ink-1">#{j.id} · {j.persona}</strong>
					<div class="flex shrink-0 items-center gap-1.5">
						<button
							type="button"
							class="min-h-9 cursor-pointer rounded-tile bg-accent px-2.5 text-micro font-bold text-on-accent hover:bg-accent-hover"
							onclick={() => act(`reply-jobs/${j.id}/retry`, undefined, 'POST', '답장 작업을 재시도 큐에 올렸어요')}
						>
							재시도
						</button>
						<button
							type="button"
							class="min-h-9 cursor-pointer rounded-tile bg-error-bg px-2.5 text-micro font-bold text-error-ink hover:opacity-90"
							onclick={() => {
								if (window.confirm('이번 묶음의 답장을 포기하고 다음 편지로 넘어갈까요?')) {
									void act(`reply-jobs/${j.id}/abandon`, undefined, 'POST', '답장 작업을 포기 처리했어요');
								}
							}}
						>
							포기
						</button>
					</div>
				</div>
			{:else}
				<p class="rounded-tile bg-tile px-3 py-2.5 text-caption text-ink-3">보류된 답장이 없어요.</p>
			{/each}
		</div>
	</fieldset>

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}
</section>
