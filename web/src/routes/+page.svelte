<script lang="ts">
import {
	ArrowUpRight,
	BookOpen,
	Check,
	Compass,
	Inbox,
	KeyRound,
	Mail,
	Send,
	UserRound
} from '@lucide/svelte';
import { onMount } from 'svelte';
import Admin from '#lib/components/Admin.svelte';
import Notebook from '#lib/components/Notebook.svelte';
import Profile from '#lib/components/Profile.svelte';
import Thread from '#lib/components/Thread.svelte';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { type Account, api, passkey } from '#lib/session.ts';

type Penpal = {
	id: string;
	name: string;
	city: string;
	zone: string;
	distance: number;
	pace: string;
	language: string;
	status: string;
	traits: string[];
	about: string;
	favourite: boolean;
};
type InboxThread = {
	personaId: string;
	name: string;
	preview: string;
	unread: number;
	state: string;
};
let account = $state<Account>();
let code = $state('');
let recovery = $state(false);
let ready = $state(false);
let pending = $state(false);
let error = $state('');
let tab = $state('우편함');
let language = $state('');
let trait = $state('');
let filtering = $state(false);
let current = $state<Penpal>();
let selected = $state<Penpal>();
let people = $state<Penpal[]>([]);
let threads = $state<InboxThread[]>([]);
const tabs = [
	{ label: '우편함', icon: Inbox },
	{ label: '펜팔 찾기', icon: Compass },
	{ label: '표현 노트', icon: BookOpen },
	{ label: '내 프로필', icon: UserRound }
];
const traits = ['이모지 적음', '담백함', '장난기', '플러팅 가능', '답장 며칠', '반말'];
let pool = $derived(
	people.filter(
		(p) => (!language || p.language === language) && (!trait || p.traits.includes(trait))
	)
);
const primary =
	'flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent px-4 py-3 font-semibold text-on-accent hover:bg-accent-hover disabled:opacity-60';
async function load() {
	try {
		const [list, mail] = await Promise.all([api<Penpal[]>('people'), api<InboxThread[]>('inbox')]);
		people = list ?? [];
		threads = mail ?? [];
	} catch {
		error = '우편함을 불러오지 못했어요. 잠시 후 다시 열어 주세요.';
	}
}
onMount(() => {
	code = window.takeInvite?.() ?? '';
	void init();
});
async function init() {
	try {
		if (location.protocol === 'file:') {
			return;
		}
		if (code) {
			const info = await api<{ recovery: boolean }>('auth/codes/preview', 'POST', { code });
			recovery = info.recovery;
		} else {
			account = await api<Account>('session');
			await load();
		}
	} catch {
		if (code) {
			code = '';
			error = '링크를 확인할 수 없어요. 새 초대를 요청해 주세요.';
		}
	} finally {
		ready = true;
	}
}
async function login() {
	pending = true;
	error = '';
	try {
		account = await passkey(code);
		code = '';
		await load();
	} catch {
		error = '패스키를 확인하지 못했어요. 기기에서 다시 시도해 주세요.';
	} finally {
		pending = false;
	}
}
async function logout() {
	try {
		await api('auth/logout', 'POST');
		location.replace('/');
	} catch {
		error = '로그아웃을 완료하지 못했어요.';
	}
}
let saving = $state(false);
async function favourite(p: Penpal) {
	if (saving) {
		return;
	}
	saving = true;
	const desired = !p.favourite;
	try {
		await api(`people/${encodeURIComponent(p.id)}/favourite`, p.favourite ? 'DELETE' : 'PUT');
		p.favourite = desired;
	} catch {
		error = '즐겨찾기를 변경하지 못했어요.';
	} finally {
		saving = false;
	}
}
</script>

<main class="mx-auto grid min-h-dvh max-w-lg grid-cols-[minmax(0,1fr)] grid-rows-[auto_1fr_auto] bg-card text-ink-1 [overflow-wrap:anywhere] [word-break:keep-all]">
<header class="flex items-center justify-between gap-3 border-b border-hairline px-5 py-4">
<h1 class="flex min-w-0 items-center gap-2 font-serif text-xl font-semibold text-accent"><Mail aria-hidden="true"/><span class="min-w-0">Hey Agent</span></h1>
{#if account}{#if account.admin}<button class="text-sm text-accent" onclick={()=>{current=undefined;tab='운영 현황'}}>관리</button>{/if}<button class="text-sm text-ink-2" onclick={logout}>로그아웃</button>{/if}
</header>
<section class="px-5 py-6">
{#if error}<p role="alert" class="mb-4 rounded-tile bg-error-bg p-3 text-sm text-error-ink">{error}</p>{/if}
{#if !account}
<div class="mx-auto max-w-sm py-6">
<div class="relative mb-9 grid aspect-[3/2] place-items-center overflow-hidden rounded-sheet bg-accent-soft text-accent" aria-hidden="true">
<div class="absolute inset-x-0 bottom-0 h-1/3 rounded-t-[100%] bg-accent/10"></div>
<div class="relative -rotate-6 rounded-lg border border-hairline bg-card px-7 py-4 shadow-lg">
<div class="mb-2 flex items-center justify-between gap-10"><span class="font-serif italic">Dear you,</span><Send class="size-9 border-2 border-dashed p-1"/></div>
<div class="h-2 border-b border-hairline"></div><div class="h-3 border-b border-hairline"></div><div class="h-3 w-2/3 border-b border-hairline"></div>
</div>
</div>
<h1 class="font-serif text-3xl leading-snug">{code?(recovery?'새 기기로 이어가세요':'초대장이 도착했어요'):'오늘은 어땠어요?'}</h1>
<p class="mt-3 leading-relaxed text-ink-2">일본어나 영어로 AI 펜팔에게 편지를 보내세요. 상대의 하루가 지나면 내 우편함에 답장이 도착해요.</p>
{#if code}
<p class="mt-4 rounded-panel bg-tile p-4 text-sm leading-relaxed">대화 상대는 AI예요. 운영자는 저장된 편지와 사진을 볼 수 있어요. 장애가 나면 계정과 편지, 사진이 사라질 수 있어요.</p>
{/if}
<button class="mt-8 {primary}" disabled={!ready||pending} onclick={login}><KeyRound aria-hidden="true"/>{pending?'확인 중…':code?(recovery?'이 기기에 패스키 추가':'패스키로 가입하기'):'패스키로 로그인'}</button>
{#if !code}<p class="mt-4 text-center text-caption text-ink-2">처음이라면 초대 링크를 열어 주세요.</p>{/if}
</div>
{:else if tab==='표현 노트'&&!current}
<Notebook/>
{:else if tab==='내 프로필'&&!current}
<Profile/>
{:else if account.admin&&tab==='운영 현황'&&!current}
<Admin/>
{:else if current}
<Thread id={current.id} name={current.name} zone={current.zone} close={()=>{current=undefined;void load()}}/>
{:else if tab==='우편함'}
<h1 class="text-2xl font-bold">우편함</h1>
{#if !threads.length}
<div class="py-14 text-center"><Mail class="mx-auto mb-4 size-12 text-accent" aria-hidden="true"/><h2 class="text-lg font-semibold">첫 편지를 보내 볼까요?</h2><p class="mb-6 mt-2 text-ink-2">나와 취향이 맞는 펜팔을 찾아보세요. 답장은 상대의 생활 리듬과 거리에 따라 몇 시간에서 며칠 뒤에 도착해요.</p>
<button class={primary} onclick={()=>tab='펜팔 찾기'}>펜팔 찾기<ArrowUpRight aria-hidden="true"/></button></div>
{/if}
{#each threads as thread (thread.personaId)}
<button class="flex w-full items-center gap-3 border-b border-hairline py-4 text-left" onclick={()=>current=people.find(p=>p.id===thread.personaId)}>
<Photo photo={{src:'/api/avatars/'+thread.personaId}} alt="" class="size-14 rounded-full"/>
<div class="min-w-0 flex-1"><strong>{thread.name}</strong><p class="truncate text-sm text-ink-2" title={thread.preview}>{thread.preview||'사진 편지'}</p></div>
{#if thread.unread}<span class="rounded-full bg-accent px-2 text-on-accent">{thread.unread}</span>{/if}
</button>
{/each}
{:else if tab==='펜팔 찾기'}
<h1 class="text-2xl font-bold">펜팔 찾기</h1>
<div class="my-5 flex flex-wrap gap-2">
{#each ['','ja','en'] as id}
<button aria-pressed={language===id} onclick={()=>language=id} class="rounded-full border border-hairline px-3 py-2 text-sm aria-pressed:bg-accent aria-pressed:text-on-accent">{id==='ja'?'일본어':id==='en'?'영어':'전체'}</button>
{/each}
<button class="rounded-full border border-hairline px-3 py-2 text-sm" onclick={()=>filtering=true}>{trait||'성향 선택'}</button></div>
{#each pool as person (person.id)}
<button class="mb-3 flex w-full items-start gap-3 rounded-panel border border-hairline p-4 text-left" onclick={()=>selected=person}>
<Photo photo={{src:'/api/avatars/'+person.id}} alt="" class="size-16 shrink-0 rounded-full"/>
<div class="min-w-0"><strong>{person.name}</strong> · {person.city}<p class="my-2 text-body">{person.status}</p><p class="text-caption text-accent">{person.traits.join(' · ')}</p></div></button>
{:else}<p>조건에 맞는 펜팔이 없어요.</p>{/each}
{:else}
<h1 class="text-2xl font-bold">{tab}</h1>
{/if}
</section>
{#if account}
<nav class="sticky bottom-0 grid grid-cols-4 border-t border-hairline bg-card py-3" aria-label="주 메뉴">
{#each tabs as item}
<button aria-current={tab===item.label?'page':undefined} class="grid justify-items-center gap-1 text-caption text-ink-2 aria-[current=page]:font-bold aria-[current=page]:text-accent" onclick={()=>{current=undefined;tab=item.label;void load()}}><item.icon aria-hidden="true"/>{item.label}</button>
{/each}</nav>
{/if}
</main>

<ModalDialog open={filtering} placement="bottom" label="성향 선택" onClose={()=>filtering=false}>
<div class="max-h-[85dvh] w-full overflow-y-auto rounded-t-sheet bg-card p-5"><h2 class="mb-4 text-xl font-bold">성향 선택</h2>
{#each ['',...traits] as value}
<button class="flex min-h-12 w-full justify-between py-3" onclick={()=>{trait=value;filtering=false}}>{value||'전체'}{#if trait===value}<Check aria-hidden="true"/>{/if}</button>
{/each}</div></ModalDialog>
<ModalDialog open={!!selected} placement="bottom" label="펜팔 소개" onClose={()=>selected=undefined}>
{#if selected}
{@const p=selected}
<div class="grid max-h-[85dvh] gap-4 overflow-y-auto rounded-t-sheet bg-card p-6 [overflow-wrap:anywhere]">
<Photo photo={{src:'/api/avatars/'+p.id}} alt="" class="size-24 rounded-full"/>
<h2 class="text-xl font-bold">{p.name} · {p.city}</h2><p>{p.about}</p>
<p class="text-sm text-ink-2">{new Intl.DateTimeFormat('ko-KR',{timeZone:p.zone,hour:'numeric',minute:'numeric'}).format(new Date())} 현지 · {p.distance?.toLocaleString()} km · {p.pace}</p>
<button class={primary} onclick={()=>{current=p;selected=undefined}}>편지함 열기</button>
<button class="min-h-11 text-accent" disabled={saving} onclick={()=>favourite(p)}>{p.favourite?'즐겨찾기 해제':'즐겨찾기'}</button>
<button onclick={()=>selected=undefined}>닫기</button></div>
{/if}
</ModalDialog>
