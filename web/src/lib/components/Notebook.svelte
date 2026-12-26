<script lang="ts">
import { onMount } from 'svelte';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import { api } from '#lib/session.ts';

type Entry = {
	id: string;
	persona: string;
	kind: string;
	original: string;
	suggestion: string;
	alternative: string;
	tone: string;
	explanation: string;
	saved: boolean;
};
let { target, close }: { target?: string; close?: () => void } = $props();
let saved = $state<Entry[]>([]);
let entry = $state<Entry>();
let heading = $state<HTMLElement>();
let busy = $state(false);
let error = $state('');
onMount(() => {
	void load();
});
async function load() {
	try {
		if (target) {
			entry = await api<Entry>(`notes/${target}`);
		} else {
			saved = (await api<Entry[]>('notes')) ?? [];
		}
	} catch {
		error = '노트를 불러오지 못했어요.';
	}
}
async function toggle(note: Entry) {
	if (busy) {
		return;
	}
	busy = true;
	error = '';
	try {
		await api(`notes/${note.id}`, note.saved ? 'DELETE' : 'PUT');
		note.saved = !note.saved;
		if (!target) {
			await load();
		}
	} catch {
		error = '보관함을 변경하지 못했어요.';
	} finally {
		busy = false;
	}
}
</script>
{#if !target}
<h1 bind:this={heading} tabindex="-1" class="mb-6 text-2xl font-bold">표현 노트</h1>
{#each saved as note (note.id)}
<button class="mb-3 grid w-full grid-cols-[minmax(0,1fr)] gap-2 rounded-panel border border-hairline p-4 text-left" onclick={()=>{error='';entry=note}}>
<span class="text-caption text-accent">{note.persona} · {note.kind==='correction'?'다듬은 문장':'표현의 어감'}</span>
<strong class="text-lg">{note.suggestion}</strong>
</button>
{:else}
<p class="py-12 text-center text-ink-2">편지 속 문장 앞의 점을 눌러 기억할 표현을 저장해 보세요.</p>
{/each}
{#if error&&!entry}<p role="alert">{error}</p>{/if}
{/if}
<ModalDialog fallbackFocus={heading} open={!!target||!!entry} label="표현 노트" placement="bottom" onClose={()=>{entry=undefined;close?.()}}>
<section class="grid max-h-[85dvh] grid-cols-[minmax(0,1fr)] gap-4 overflow-auto rounded-t-sheet bg-card p-5 [overflow-wrap:anywhere]">
{#if entry}
{@const note=entry}
<h2 class="text-xl font-bold">{note.kind==='correction'?'이렇게 써 볼까요?':'이런 느낌이에요'}</h2>
<p class="text-ink-2">{note.original}</p>
<p class="rounded-panel bg-accent-soft p-4 text-xl text-accent">{note.suggestion}</p>
{#if note.alternative}<p>{note.alternative}</p>{/if}
{#if note.tone}<strong>{note.tone}</strong>{/if}
<p class="leading-relaxed">{note.explanation}</p>
<button class="min-h-12 rounded-full bg-accent px-5 font-bold text-on-accent" disabled={busy} onclick={()=>toggle(note)}>{note.saved?'보관함에서 삭제':'표현 저장'}</button>
{/if}
{#if error}<p role="alert">{error}</p>{/if}
<button class="min-h-11" onclick={()=>{entry=undefined;close?.()}}>닫기</button>
</section></ModalDialog>
