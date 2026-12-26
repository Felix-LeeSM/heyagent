<script lang="ts">
import { ChevronLeft, Fingerprint, KeyRound, Mail, Shield } from '@lucide/svelte';

interface Props {
	code: string;
	recovery: boolean;
	ready: boolean;
	pending: boolean;
	error: string;
	onBack: () => void;
	onPasskey: () => void;
	onPreviewCode: (code: string) => Promise<string>;
	onClearCode: () => void;
}

let {
	code,
	recovery,
	ready,
	pending,
	error,
	onBack,
	onPasskey,
	onPreviewCode,
	onClearCode
}: Props = $props();

const uid = $props.id();
const inviteInputId = `${uid}-invite`;
const recoveryInputId = `${uid}-recovery`;

let inviteCode = $state('');
let inviteError = $state('');
let showRecovery = $state(false);
let recoveryCode = $state('');
let recoveryError = $state('');

async function handleInviteSubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const trimmed = inviteCode.trim();
	if (!trimmed) {
		inviteError = '초대 코드를 입력해 주세요.';
		return;
	}
	inviteError = '';
	const err = await onPreviewCode(trimmed);
	if (err) {
		inviteError = err;
	} else {
		inviteCode = '';
	}
}

async function handleRecoverySubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const trimmed = recoveryCode.trim();
	if (!trimmed) {
		recoveryError = '복구 코드를 입력해 주세요.';
		return;
	}
	recoveryError = '';
	const err = await onPreviewCode(trimmed);
	if (err) {
		recoveryError = err;
	} else {
		recoveryCode = '';
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<header class="flex min-h-13 shrink-0 items-center gap-1.5 border-b border-hairline bg-card px-2 py-1.5">
		<button
			type="button"
			class="icon-btn shrink-0"
			aria-label="랜딩 화면으로"
			onclick={onBack}
		>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</button>
		<span class="pp-serif text-sm font-bold text-ink-2">heyagent</span>
	</header>

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-4 overflow-y-auto px-4 pt-6 pb-8">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg p-3 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		<section class="grid gap-2 px-1">
			<span
				class="flex size-11 items-center justify-center rounded-panel bg-accent-soft text-accent"
				aria-hidden="true"
			>
				<Mail size={20} strokeWidth={2.1} aria-hidden="true" />
			</span>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-ink-1">
				{code ? (recovery ? '새 기기로 이어가세요' : '초대장이 도착했어요') : '로그인'}
			</h1>
			<p class="text-sm leading-relaxed text-ink-2">
				{code
					? '패스키를 등록하면 바로 우편함이 열려요.'
					: '패스키나 초대 코드로 우편함을 열어요.'}
			</p>
		</section>

		{#if code}
			<div class="rounded-panel border border-hairline bg-card p-4 text-sm leading-relaxed text-ink-2">
				대화 상대는 AI예요. 운영자는 저장된 편지와 사진을 볼 수 있어요. 장애가 나면 계정과 편지, 사진이 사라질 수 있어요.
			</div>

			<section class="grid gap-2.5 rounded-panel border border-hairline bg-card p-4">
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-tile bg-accent px-4 text-body font-bold text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:opacity-60"
					disabled={!ready || pending}
					onclick={onPasskey}
				>
					<KeyRound size={18} strokeWidth={2.1} aria-hidden="true" />
					<span>{pending ? '확인 중…' : recovery ? '이 기기에 패스키 추가' : '패스키로 가입하기'}</span>
				</button>
				<button
					type="button"
					class="flex min-h-10 w-full cursor-pointer items-center justify-center rounded-tile border border-hairline bg-card px-4 text-caption font-bold text-ink-2 transition-colors hover:bg-tile hover:text-ink-1"
					disabled={pending}
					onclick={onClearCode}
				>
					다른 코드 입력
				</button>
			</section>
		{:else}
			<section class="grid gap-3 rounded-panel border border-hairline bg-card p-4">
				<button
					type="button"
					class="flex min-h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-tile bg-accent px-4 text-body font-bold text-on-accent transition-colors hover:bg-accent-hover disabled:cursor-default disabled:opacity-60"
					disabled={!ready || pending}
					onclick={onPasskey}
				>
					<Fingerprint size={18} strokeWidth={2.1} aria-hidden="true" />
					<span>{pending ? '확인 중…' : '패스키로 로그인'}</span>
				</button>

				<div class="flex items-center gap-2.5 text-micro font-semibold text-ink-3">
					<span class="h-px flex-1 bg-hairline" aria-hidden="true"></span>
					<span>또는</span>
					<span class="h-px flex-1 bg-hairline" aria-hidden="true"></span>
				</div>

				<form class="grid gap-2" onsubmit={handleInviteSubmit} novalidate>
					<label for={inviteInputId} class="text-caption font-bold text-ink-1">
						초대 코드로 시작
					</label>
					<div class="flex min-w-0 items-stretch gap-2">
						<input
							id={inviteInputId}
							type="text"
							bind:value={inviteCode}
							placeholder="초대 코드 입력"
							autocomplete="one-time-code"
							class="min-h-11 min-w-0 flex-1 rounded-tile border border-hairline bg-tile/60 px-3 text-sm text-ink-1 placeholder:text-ink-3 focus:border-accent focus:outline-none"
						/>
						<button
							type="submit"
							class="inline-flex min-h-11 shrink-0 cursor-pointer items-center justify-center gap-1 rounded-tile border border-hairline bg-tile px-3.5 text-caption font-bold whitespace-nowrap text-ink-1 transition-colors hover:bg-hairline disabled:opacity-60"
							disabled={pending}
						>
							<KeyRound size={14} strokeWidth={2.2} aria-hidden="true" />
							<span>입장</span>
						</button>
					</div>
					{#if inviteError}
						<p role="alert" class="text-micro font-semibold text-error-ink">
							{inviteError}
						</p>
					{/if}
				</form>

				<div class="border-t border-hairline pt-2.5">
					<button
						type="button"
						class="flex min-h-10 w-full cursor-pointer items-center justify-center gap-1.5 rounded-tile text-caption font-bold text-ink-2 transition-colors hover:bg-tile hover:text-ink-1"
						aria-expanded={showRecovery}
						onclick={() => {
							showRecovery = !showRecovery;
							recoveryError = '';
						}}
					>
						<Shield size={14} strokeWidth={2} aria-hidden="true" />
						<span>{showRecovery ? '복구 코드 입력 닫기' : '새 기기 · 복구 코드로 로그인'}</span>
					</button>

					{#if showRecovery}
						<form class="mt-2 grid gap-2" onsubmit={handleRecoverySubmit} novalidate>
							<label for={recoveryInputId} class="text-micro font-semibold text-ink-2">
								1회용 복구 코드
							</label>
							<div class="flex min-w-0 items-stretch gap-2">
								<input
									id={recoveryInputId}
									type="text"
									bind:value={recoveryCode}
									placeholder="복구 코드 입력"
									autocomplete="one-time-code"
									class="min-h-11 min-w-0 flex-1 rounded-tile border border-hairline bg-tile/60 px-3 text-sm text-ink-1 placeholder:text-ink-3 focus:border-accent focus:outline-none"
								/>
								<button
									type="submit"
									class="inline-flex min-h-11 shrink-0 cursor-pointer items-center justify-center rounded-tile border border-hairline bg-tile px-3.5 text-caption font-bold whitespace-nowrap text-ink-1 transition-colors hover:bg-hairline disabled:opacity-60"
									disabled={pending}
								>
									확인
								</button>
							</div>
							{#if recoveryError}
								<p role="alert" class="text-micro font-semibold text-error-ink">
									{recoveryError}
								</p>
							{/if}
						</form>
					{/if}
				</div>
			</section>

			<p class="px-1 text-center text-micro leading-relaxed text-ink-3">
				동기화 패스키는 같은 계정 기기끼리 공유되며, 다른 기기에서는 복구 코드로 들어가 패스키를 추가 등록할 수 있어요.
			</p>
		{/if}
	</div>
</div>
