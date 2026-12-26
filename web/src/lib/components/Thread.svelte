<script lang="ts">
import Notebook from '#lib/components/Notebook.svelte';

let selectedNote = $state<string>();

import { ArrowLeft, Paperclip, PenLine, Send, X } from '@lucide/svelte';
import { onDestroy, onMount, tick } from 'svelte';
import { downsize } from '#lib/attachments.ts';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { api } from '#lib/session.ts';

type Mark = { id: string; paragraph: number; sentence: number };
type Letter = {
	id: string;
	from: string;
	sent: string;
	read: string | null;
	body: string[][];
	photos: string[];
	notes: Mark[];
};
type Thread = { state: string; due: string | null; letters: Letter[] };
let { id, name, zone, close }: { id: string; name: string; zone: string; close: () => void } =
	$props();
let thread = $state<Thread>();
let viewing = $state('');
let writing = $state(false);
let text = $state('');
let photos = $state<{ blob: Blob; src: string }[]>([]);
let error = $state('');
let busy = $state(false);
let count = $derived(Array.from(text).length);
const button =
	'inline-flex min-h-12 items-center justify-center gap-2 rounded-full bg-accent px-5 font-semibold text-on-accent disabled:opacity-50';
function local(date: string, timeZone?: string) {
	return new Intl.DateTimeFormat('ko-KR', {
		timeZone,
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit'
	}).format(new Date(date));
}
let version = 0;
let there = $state(false);
async function load() {
	const request = ++version;
	try {
		const result = await api<Thread>(`threads/${id}`);
		if (request !== version) {
			return;
		}
		thread = result;
		thread.letters ??= [];
		await tick();
		if (request !== version) {
			return;
		}
		const last = thread.letters.at(-1);
		if (last && thread.letters.some((letter) => letter.from === 'persona' && !letter.read)) {
			await api(`threads/${id}/read/${last.id}`, 'PUT');
		}
	} catch {
		if (request !== version) {
			return;
		}
		error = '편지를 불러오지 못했어요. 잠시 뒤 다시 열어 주세요.';
	}
}
onMount(() => {
	void load();
});
function remove(src: string) {
	URL.revokeObjectURL(src);
	photos = photos.filter((p) => p.src !== src);
}
function clear() {
	for (const p of photos) {
		URL.revokeObjectURL(p.src);
	}
	photos = [];
}
onDestroy(() => {
	version++;
	clear();
});
async function select(input: HTMLInputElement) {
	const files = Array.from(input.files ?? []);
	input.value = '';
	if (files.length + photos.length > 2) {
		error = '사진은 두 장까지 첨부할 수 있어요.';
		return;
	}
	busy = true;
	error = '';
	try {
		for (const f of files) {
			const blob = await downsize(f);
			photos.push({ blob, src: URL.createObjectURL(blob) });
		}
	} catch {
		error = '사진을 열지 못했어요. 20MB 이하, 가로세로 비율 4대1 이내의 사진을 골라 주세요.';
	} finally {
		busy = false;
	}
}
async function send() {
	if (busy || count > 2000 || (!text.trim() && !photos.length)) {
		return;
	}
	busy = true;
	error = '';
	const body = new FormData();
	body.set('text', new Blob([text], { type: 'text/plain' }), 'letter.txt');
	for (const p of photos) {
		body.append('photos', p.blob, 'attachment.jpg');
	}
	try {
		await api(`threads/${id}`, 'POST', body);
		clear();
		text = '';
		writing = false;
		await load();
	} catch {
		error = '전송을 확인하지 못했어요. 우편함을 확인한 뒤 다시 시도해 주세요.';
	} finally {
		busy = false;
	}
}
</script>

<div class="flex flex-wrap items-center justify-between gap-3">
<button class="inline-flex min-h-11 items-center gap-2 text-ink-2" onclick={close}><ArrowLeft aria-hidden="true"/>돌아가기</button>
<button class={button} onclick={()=>{error='';writing=true}}><PenLine aria-hidden="true"/>편지 쓰기</button>
</div>
<h1 class="mt-6 font-serif text-3xl">{name}</h1>
<p class="mb-5 mt-1 text-sm text-ink-2">현지 시각 {local(new Date().toISOString(),zone)}</p>
<button class="min-h-11 text-sm text-accent" aria-pressed={there} onclick={()=>there=!there}>{there?'내 시각으로 보기':'상대 시각으로 보기'}</button>
{#if error&&!writing}<p role="alert">{error}</p>{/if}
{#if thread}
{#each thread.letters as letter (letter.id)}
<article class="my-4 rounded-panel border border-hairline p-4 {letter.from==='user'?'bg-tile':'bg-card'}">
<header class="mb-4 flex flex-wrap items-center justify-between gap-1 text-sm text-ink-2">
<strong>{letter.from==='user'?'나':name}</strong><time datetime={letter.sent}>{local(letter.sent,there?zone:undefined)}</time>
</header>
{#each letter.body as paragraph,i}
<p class="mb-3 font-serif leading-loose">{#each paragraph as sentence,j}{#each letter.notes.filter(n=>n.paragraph===i+1&&n.sentence===j+1) as mark}<button class="min-h-8 min-w-8 text-accent" aria-label="표현 노트" onclick={()=>selectedNote=mark.id}>●</button>{/each}{sentence}{' '}{/each}</p>
{/each}
{#if letter.photos.length}
<div class="grid grid-cols-2 gap-2">{#each letter.photos as photo}
<button aria-label="첨부 사진 크게 보기" onclick={()=>viewing=photo}><Photo photo={{src:'/api/photos/'+photo+'?size=thumb'}} alt="편지에 첨부된 사진" class="aspect-4/3 w-full rounded-tile"/></button>
{/each}</div>
{/if}
{#if letter.from==='user'}<p class="mt-2 text-right text-caption text-ink-2">{letter.read?'읽음':'보냄'}</p>{/if}
</article>
{:else}<p class="py-10 text-center text-ink-2">첫 편지에 오늘의 작은 장면을 담아 보세요.</p>{/each}
{#if thread.state!=='empty'&&thread.state!=='delivered'}
<p class="rounded-panel bg-accent-soft p-4 text-sm text-accent">{thread.state==='delayed'?'답장이 평소보다 조금 늦어지고 있어요.':thread.due?local(thread.due)+' 도착 예정':'편지를 전달하고 있어요.'}</p>
{/if}
{/if}
<ModalDialog open={writing} label="편지 쓰기" placement="bottom" onClose={()=>{if(!busy){writing=false}}}>
<div class="grid max-h-[90dvh] grid-cols-[minmax(0,1fr)] gap-4 overflow-auto rounded-t-sheet bg-card p-5 [overflow-wrap:anywhere]">
<header class="flex items-center justify-between gap-2"><h2 class="font-serif text-2xl">{name}에게</h2><button aria-label="닫기" disabled={busy} onclick={()=>writing=false}><X/></button></header>
<textarea class="min-h-48 w-full resize-y rounded-panel border border-hairline bg-tile p-4 leading-relaxed" aria-label="편지 내용" bind:value={text} disabled={busy} placeholder="오늘은 이런 일이 있었어…"></textarea>
<p class="text-right text-sm {count>2000?'text-error-ink':'text-ink-2'}">{count} / 2,000자</p>
<div class="flex flex-wrap gap-3">
{#each photos as photo,i (photo.src)}
<button class="relative" aria-label={i+1+'번째 사진 삭제'} disabled={busy} onclick={()=>remove(photo.src)}><Photo photo={photo} class="size-20 rounded-tile" alt=""/><X class="absolute right-1 top-1 rounded-full bg-card p-1"/></button>
{/each}
<label class="flex min-h-12 cursor-pointer items-center gap-2 rounded-tile border border-dashed border-accent px-3 focus-within:ring-2"><Paperclip aria-hidden="true"/>사진 {photos.length}/2<input class="sr-only" type="file" accept="image/*" multiple disabled={busy||photos.length>=2} onchange={e=>select(e.currentTarget)}/></label>
</div>
{#if error}<p role="alert" class="text-error-ink">{error}</p>{/if}
<button class={button} disabled={busy||count>2000||(!text.trim()&&!photos.length)} onclick={send}><Send aria-hidden="true"/>{busy?'처리 중…':'편지 보내기'}</button>
</div>
</ModalDialog>

<ModalDialog open={!!viewing} label="첨부 사진" placement="center" onClose={()=>viewing=''}>
<div class="grid max-h-[90dvh] w-full max-w-lg min-w-0 grid-cols-[minmax(0,1fr)] gap-3 overflow-auto rounded-panel bg-card p-3">
{#if viewing}<Photo photo={{src:'/api/photos/'+viewing+'?size=full'}} alt="첨부 사진" class="h-[65dvh] w-full rounded-tile !object-contain"/>{/if}
<button class="min-h-11 text-accent" onclick={()=>viewing=''}>닫기</button>
</div></ModalDialog>

{#if selectedNote}<Notebook target={selectedNote} close={()=>selectedNote=undefined}/>{/if}
