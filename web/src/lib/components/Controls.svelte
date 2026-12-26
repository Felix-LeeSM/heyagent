<script lang="ts">
import { untrack } from 'svelte';
import { api } from '#lib/session.ts';

type Data = {
	limit: number;
	models: string[];
	paused: boolean;
	users: { id: string; name: string }[];
	people: { id: string; status: string }[];
	queue: { id: string; status: string; persona: string }[];
};
let { data, reload }: { data: Data; reload: () => Promise<void> } = $props();
let limit = $state(untrack(() => data.limit / 1_000_000));
let model = $state(untrack(() => data.models[0] ?? ''));
let paused = $state(untrack(() => data.paused));
let user = $state('');
let link = $state('');
let busy = $state(false);
let error = $state('');
const field = 'w-full min-w-0 rounded-tile border border-hairline bg-card p-2';
const button = 'min-h-11 rounded-tile bg-accent px-3 text-on-accent disabled:opacity-50';
async function act(path: string, body?: object, method = 'POST') {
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
		} else {
			await reload();
		}
	} catch {
		error = '처리하지 못했어요. 현재 설정과 작업 상태를 확인해 주세요.';
	} finally {
		busy = false;
	}
}
</script>
<details class="my-4 rounded-panel border border-hairline p-4">
<summary class="font-bold">운영 설정</summary>
<fieldset disabled={busy} class="mt-4 grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3">
<legend class="mb-2">일회용 링크</legend>
<button class={button} onclick={()=>act('invites')}>초대 발급 · 24시간</button>
<select aria-label="복구할 계정" class={field} bind:value={user} onchange={()=>link=''}><option value="">복구할 계정 선택</option>{#each data.users as u}<option value={u.id}>{u.name} #{u.id}</option>{/each}</select>
<button class={button} disabled={!user} onclick={()=>act('recovery-codes',{user})}>복구 링크 발급 · 15분</button>
{#if link}
<p>본인 확인 후 받는 사람에게만 전달하세요. 다시 조회할 수 없어요.</p>
<textarea class={field} aria-label="발급한 링크" readonly value={link}></textarea>
<button onclick={()=>link=''}>링크 지우기</button>
{/if}
<form class="my-3 grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3" onsubmit={e=>{e.preventDefault();void act('settings',{limit:Math.round(limit*1000000),models:model.trim()?[model.trim()]:[],paused},'PATCH')}}>
<label>월 한도 (USD)<input class={field} type="number" min="0" max="1000000" step="0.000001" required bind:value={limit}/></label>
<label>서버에 설정한 모델 ID<input class={field} required={!paused} bind:value={model}/></label>
<label><input type="checkbox" bind:checked={paused}/> 유료 호출 중지</label>
<button class={button}>예산 설정 저장</button>
</form>
<h3>보류 중인 답장</h3>
{#each data.queue.filter(j=>['failed_hold','budget_hold'].includes(j.status)) as j}
<div class="flex flex-wrap items-center gap-3">#{j.id} {j.persona}
<button class={button} onclick={()=>act('reply-jobs/'+j.id+'/retry')}>재시도</button>
<button class="text-error-ink" onclick={()=>{if(window.confirm('이번 묶음의 답장을 포기하고 다음 편지로 넘어갈까요?')){void act('reply-jobs/'+j.id+'/abandon')}}}>포기</button></div>
{:else}<p>보류된 답장이 없어요.</p>{/each}
<h3>월드 제어</h3>
{#each data.people as p}
<div class="flex flex-wrap items-center gap-3 border-t border-hairline pt-2"><strong>{p.id}</strong>
<button class={button} onclick={()=>act('world/'+p.id+'/pause',{paused:p.status!=='paused'},'PATCH')}>{p.status==='paused'?'재개':'정지'}</button>
<button disabled={p.status==='paused'||data.paused} class="text-accent disabled:opacity-50" onclick={()=>act('world/'+p.id+'/tick')}>1회 실행</button></div>
{/each}
</fieldset>
{#if error}<p role="alert">{error}</p>{/if}
</details>
