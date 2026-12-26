<script lang="ts">
import { onMount } from 'svelte';
import Controls from '#lib/components/Controls.svelte';
import { dueAt, slots } from '#lib/domain/timeline.ts';
import { api } from '#lib/session.ts';

type Call = {
	id: string;
	time: string;
	catchup: boolean;
	letters: number;
	purpose: string;
	reason: string;
	status: string;
	persona: string;
	user: string | null;
	name: string;
	handle: string;
	model: string;
	ref: number;
	error: string;
	input: number;
	output: number;
	thinking: number;
	cost: number;
	reserved: number;
	latency: number;
	attempt: number;
	photos: number;
};
type Series = {
	catchup: boolean;
	id: string;
	next: string;
	lease: string;
	retry: string;
	headline: string;
	goal: string;
	pending: number;
	completed: number;
	status: string;
	episodes: { date: string; kind: string; text: string }[];
};
type Report = {
	languages: Record<string, string>;
	time: string;
	limit: number;
	paused: boolean;
	models: string[];
	scheduler: string;
	lastActive: string;
	people: Series[];
	users: { id: string; name: string; handle: string }[];
	queue: {
		id: string;
		persona: string;
		user: string;
		status: string;
		error: string;
		due: string;
		next: string;
		attempt: number;
	}[];
};
let report = $state<Report>();
let language = $state('');
let phase = $state('');
let elapsed = $state(0);
let now = $derived(report ? Date.parse(report.time) + elapsed : 0);
function stage(p: Series, at: number) {
	if (p.status === 'paused') {
		return '정지';
	}
	if (p.lease && Date.parse(p.lease) > at) {
		return '실행 중';
	}
	if (p.status === 'retrying') {
		return '재시도';
	}
	if (p.status === 'error') {
		return '오류';
	}
	return dueAt(p, at) <= at ? '대기' : '예정';
}
let calls = $state<Call[]>([]);
let user = $state('');
let persona = $state('');
let reason = $state('');
let status = $state('');
let error = $state('');
function utc(iso: string) {
	return new Date(iso).toISOString();
}
let month = $derived(
	calls.filter((c) => report && utc(c.time).slice(0, 7) === utc(report.time).slice(0, 7))
);
let filtered = $derived(
	calls.filter(
		(c) =>
			(!user || user === c.user) &&
			(!persona || persona === c.persona) &&
			(!reason || reason === c.reason) &&
			(!status || status === c.status)
	)
);
let spent = $derived(month.reduce((n, c) => n + (c.cost ?? 0), 0));
let held = $derived(
	month.reduce((n, c) => n + (c.status === 'reserved' || c.status === 'failed' ? c.reserved : 0), 0)
);
function usd(micro: number) {
	return new Intl.NumberFormat('en-US', {
		style: 'currency',
		currency: 'USD',
		maximumFractionDigits: 6
	}).format(micro / 1_000_000);
}
function when(time: string) {
	return new Date(time).toLocaleString('ko-KR');
}
function day(time: string, offset: number) {
	return new Date(Date.parse(time) + 86_400_000 * offset).toISOString().slice(0, 10);
}
function summary(list: Call[]) {
	const cost = list.reduce((n, c) => n + (c.cost ?? 0), 0);
	const tokens = list.reduce((n, c) => n + (c.input ?? 0) + (c.output ?? 0) + (c.thinking ?? 0), 0);
	return [`${list.length}회`, `${tokens} 토큰`, usd(cost)].join(' · ');
}
async function reload() {
	try {
		[report, calls] = await Promise.all([
			api<Report>('admin/world-status'),
			api<Call[]>('admin/llm-calls')
		]);
		elapsed = 0;
		error = '';
	} catch {
		error = '관리 내역을 불러오지 못했어요.';
	}
}
onMount(() => {
	void reload();
	const timer = setInterval(() => {
		elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});
const field = 'min-w-0 rounded-tile border border-hairline bg-card p-2';
</script>
<header class="flex flex-wrap justify-between gap-2"><h1 class="text-2xl font-bold">운영 현황</h1><button class="text-accent" onclick={reload}>새로고침</button></header>
{#if error}<p role="alert">{error}</p>{/if}
{#if report}
{@const data=report}
{#key data}<Controls {data} {reload}/>{/key}
<section class="my-5 grid grid-cols-[minmax(0,1fr)] gap-3 rounded-panel bg-tile p-4">
<h2 class="font-semibold">이번 달 비용 · UTC</h2>
<strong class="text-xl">{usd(spent)} / {usd(data.limit)}</strong>
<progress aria-label="예약 포함 월 예산" class="w-full accent-accent" max={Math.max(1,data.limit)} value={spent+held}></progress>
<p>예약·미확정 {usd(held)} · {data.paused?'호출 중지':'호출 허용'}</p>
{#each ['reply','world_tick'] as purpose}<p>{purpose==='reply'?'답장':'월드'} · {summary(month.filter(c=>c.purpose===purpose))}</p>{/each}
{#each data.users as u}<p>{u.name||u.id} · {summary(month.filter(c=>c.user===u.id))}</p>{/each}
<h3>최근 7일 호출</h3>
{#each [6,5,4,3,2,1,0] as n}
{@const d=day(data.time,-n)}
{@const count=calls.filter(c=>utc(c.time).slice(0,10)===d).length}
<div class="flex items-center gap-2 text-sm">{d.slice(5)}<progress aria-label={d} class="min-w-0 flex-1" max={Math.max(1,calls.length)} value={count}></progress>{count}회</div>
{/each}
</section>
{@const idle=data.lastActive?Math.max(0,14-Math.floor((now-Date.parse(data.lastActive))/86400000)):14}
{@const next=Math.min(...data.people.filter(p=>p.status!=='paused').map(p=>dueAt(p,now)))}
<h2 class="text-lg font-bold">월드 · {data.scheduler}</h2>
<p class="my-3 text-sm">{data.lastActive?'휴면까지 '+idle+'일':'첫 로그인 대기'}</p>
<progress class="w-full" aria-label="휴면까지 남은 일수" max="14" value={idle}></progress>
<p>{data.paused?'호출 정지':spent+held>=data.limit?'예산 보류':data.scheduler==='active'&&Number.isFinite(next)?'다음 예정까지 '+Math.max(0,Math.ceil((next-now)/60000))+'분':'일정 대기'}</p>
<h3 class="mt-3 font-semibold">7일 일정 · 예정은 UTC, 완료는 현지 날짜</h3>
{#each [0,1,2,3,4,5,6] as n}
{@const d=day(data.time,n)}
<p class="py-1 text-sm">{d.slice(5)} · {data.people.flatMap(p=>slots(p,d,stage(p,now),now).map(label=>p.id+' ('+label+')')).join(', ')||'일정 없음'}</p>
{/each}
<p class="my-3">최근 사건 유형</p>
{@const events=data.people.flatMap(person=>person.episodes)}
{#each [...new Set(events.map(e=>e.kind))] as kind}<p class="text-sm">{kind} · {events.filter(e=>e.kind===kind).length}건</p>{/each}
<div class="my-3 grid grid-cols-2 gap-2">
<select aria-label="월드 언어" class={field} bind:value={language}><option value="">언어 전체</option><option value="ja">일본어</option><option value="en">영어</option></select>
<select aria-label="월드 상태" class={field} bind:value={phase}><option value="">상태 전체</option>{#each ['정지','실행 중','재시도','오류','대기','예정'] as v}<option>{v}</option>{/each}</select>
</div>
{#each data.people.filter(person=>(!language||data.languages[person.id]===language)&&(!phase||phase===stage(person,now))) as p}
<progress class="mt-3 w-full" aria-label={p.id+' 84시간 주기'} max={84} value={Math.min(84,Math.max(0,84-(Date.parse(p.next)-now)/3600000))}></progress>
<details class="border-b border-hairline py-4">
<summary>{p.id} · {stage(p,now)} · {p.headline}
<span class="mt-1 flex flex-wrap gap-1 text-caption">{#each p.episodes as e}<span class="rounded-tile bg-tile px-1">{e.kind==='routine_variation'?'평온':e.kind==='goal_progress_or_hiccup'?'진전':'사건'}</span>{/each}</span>
</summary>
<p>{p.goal}</p><p>다음 {p.catchup&&!p.retry?'공백 요약 대기':when(p.retry||p.next)}</p><p>관람 예정 {p.pending} · 완료 {p.completed}</p>
{#each p.episodes as e}<p class="mt-2 text-sm">{e.date} · {e.kind} · {e.text}</p>{/each}
</details>
{/each}
<h2 class="my-4 text-lg font-bold">답장 작업 {data.queue.length}건</h2>
{#each [...new Set(data.queue.map(j=>j.status))] as state}
<p>{state} · {data.queue.filter(j=>j.status===state).length}건</p>
{/each}
{#each data.queue as job}
<p class="my-2">#{job.id} · {job.persona} · 사용자 #{job.user} · {job.status} · 시도 {job.attempt}회</p>
<p class="text-sm">{job.error||'오류 없음'} · 배달 예정 {when(job.due)} · {job.status==='queued'?'다음 시도 '+when(job.next):job.status.endsWith('_hold')?'재개 대기 · 기록 시각 '+when(job.next):'자동 재시도 없음'}</p>
{/each}
<h2 class="my-4 text-lg font-bold">호출 감사 · {filtered.length}건</h2>
<div class="grid grid-cols-2 gap-2">
<select aria-label="사용자" class={field} bind:value={user}><option value="">사용자 전체</option>{#each data.users as u}<option value={u.id}>{u.name||u.id}</option>{/each}</select>
<select aria-label="펜팔" class={field} bind:value={persona}><option value="">펜팔 전체</option>{#each data.people as p}<option value={p.id}>{p.id}</option>{/each}</select>
<select aria-label="사유" class={field} bind:value={reason}><option value="">사유 전체</option>{#each [...new Set(calls.map(c=>c.reason))] as v}<option>{v}</option>{/each}</select>
<select aria-label="상태" class={field} bind:value={status}><option value="">상태 전체</option>{#each [...new Set(calls.map(c=>c.status))] as v}<option>{v}</option>{/each}</select>
</div>
{#each filtered as c}
<details class="border-b border-hairline py-4 text-sm">
<summary>{c.reason} · {c.persona} · {usd(c.cost??0)}</summary>
<p>{when(c.time)} · {c.user?c.name+' @'+c.handle+' #'+c.user:'공용 · 유저 무관'}</p>
<p>{c.model} · {c.status} · {c.error||'—'} · 작업 {c.ref} · 시도 {c.attempt}</p>
<p>{c.catchup?'공백 요약 · ':''}편지 {c.letters}통 · 사진 {c.photos??0}장 · 입력 {c.input??0} · 출력 {c.output??0} · 사고 {c.thinking??0} · {c.latency??0}ms</p>
</details>
{/each}
{/if}
