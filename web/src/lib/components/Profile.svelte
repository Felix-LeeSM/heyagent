<script lang="ts">
import { onMount } from 'svelte';
import { api } from '#lib/session.ts';

type Profile = Record<'display_name' | 'handle' | 'city' | 'bio', string> &
	Record<'japanese_level' | 'english_level', number> & { interests: string[] };
type Alert = { id: string; read: boolean; kind: string; persona: string; created: string };
const displayName = 'display_name';
const japaneseLevel = 'japanese_level';
const englishLevel = 'english_level';
let profile = $state<Profile>({
	[displayName]: '',
	handle: '',
	city: '',
	bio: '',
	interests: [],
	[japaneseLevel]: 1,
	[englishLevel]: 1
});
let interest = $state('');
let inbox = $state<{ items: Alert[]; unread: number }>({ items: [], unread: 0 });
let message = $state('');
let busy = $state(false);
let view = $state('loading');
const levels = ['기초', '일상', '모국어'];
const field = 'mt-1 block w-full min-w-0 rounded-tile border border-hairline bg-card p-3';
async function notifications() {
	inbox = await api('notifications');
}
async function init() {
	view = 'loading';
	message = '';
	try {
		const current = await api<Profile>('profile');
		interest = '';
		if (current) {
			profile = current;
		} else {
			profile = {
				[displayName]: '',
				handle: '',
				city: '',
				bio: '',
				interests: [],
				[japaneseLevel]: 1,
				[englishLevel]: 1
			};
		}
		view = 'show';
		await notifications();
	} catch {
		if (view === 'loading') {
			view = 'failed';
		}
		message = '프로필과 알림을 불러오지 못했어요.';
	}
}
onMount(() => {
	void init();
});
async function save(event: SubmitEvent) {
	event.preventDefault();
	if (busy) {
		return;
	}
	busy = true;
	try {
		if (interest.trim()) {
			profile.interests.push(interest.trim());
			interest = '';
		}
		if (
			profile.interests.length > 20 ||
			profile.interests.some((item) => Array.from(item).length > 40)
		) {
			message = '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.';
			return;
		}
		profile = await api('profile', 'PUT', profile);
		view = 'show';
		message = '프로필을 저장했어요.';
	} catch {
		message = '이름과 아이디를 확인해 주세요. 아이디는 영문, 숫자, 밑줄로 작성해 주세요.';
	} finally {
		busy = false;
	}
}
async function read(id: string) {
	if (busy) {
		return;
	}
	busy = true;
	try {
		await api(`notifications/${id}`, 'PUT');
		await notifications();
	} catch {
		message = '읽음 표시를 하지 못했어요.';
	} finally {
		busy = false;
	}
}
</script>
<h1 class="text-2xl font-bold">내 프로필</h1>
<p role="status">{message}</p>
{#if view==='loading'}<p>불러오는 중…</p>
{:else if view==='failed'}<button onclick={init}>다시 불러오기</button>
{:else if view==='show'}
<section class="my-6 grid min-w-0 gap-3 rounded-panel bg-tile p-5">
{#if profile.handle}
<strong class="text-xl">{profile.display_name}</strong>
<p>@{profile.handle} · {profile.city}</p>
<p class="whitespace-pre-wrap">{profile.bio}</p>
<p>{profile.interests.join(' · ')}</p>
<p>일본어 {levels[profile.japanese_level-1]} · 영어 {levels[profile.english_level-1]}</p>
{:else}<p>관심사와 언어 수준을 알려 주세요. 펜팔이 답장을 쓸 때 참고해요.</p>{/if}
<button class="min-h-12 rounded-full bg-accent text-on-accent" onclick={()=>{view='edit';message=''}}>프로필 수정</button>
<button class="min-h-11 text-accent" onclick={()=>view='alerts'}>알림함 · 미열람 {inbox.unread}</button>
</section>
{:else if view==='edit'}
<form onsubmit={save}><fieldset disabled={busy} class="my-6 grid grid-cols-[minmax(0,1fr)] gap-4">
<label>이름<input class={field} required maxlength="64" bind:value={profile.display_name}/></label>
<label>아이디<input class={field} required pattern="[A-Za-z0-9_]+" maxlength="32" bind:value={profile.handle}/></label>
<label>사는 도시<input class={field} maxlength="100" bind:value={profile.city}/></label>
<label>소개<textarea class={field} maxlength="1000" bind:value={profile.bio}></textarea></label>
<div class="grid min-w-0 gap-2">
<label>관심사<input class={field} placeholder="한 번에 하나씩 추가해 주세요" bind:value={interest} disabled={profile.interests.length>=20}/></label>
<button type="button" class="min-h-11 text-accent" disabled={!interest.trim()||profile.interests.length>=20} onclick={()=>{profile.interests.push(interest.trim());interest=''}}>관심사 추가</button>
{#each profile.interests as tag,i}<button type="button" class="min-h-11 rounded-tile bg-tile p-2" onclick={()=>profile.interests.splice(i,1)}>{tag} 삭제</button>{/each}
</div>
{#each ['japanese_level','english_level'] as key}
<label>{key==='japanese_level'?'일본어':'영어'} 수준<select class={field} bind:value={profile[key as 'english_level'|'japanese_level']}>
{#each levels as title,i}<option value={i+1}>{title}</option>{/each}
</select></label>
{/each}
<button disabled={busy} class="min-h-12 rounded-full bg-accent font-bold text-on-accent">저장하기</button>
<button class="min-h-11" onclick={init} type="button">취소</button></fieldset></form>
{:else}
<button class="min-h-11 text-accent" onclick={()=>view='show'}>프로필로 돌아가기</button>
<h2 class="mt-8 text-xl font-bold">알림함 · 미열람 {inbox.unread}</h2>
{#each inbox.items??[] as alert (alert.id)}
<button class="w-full border-b border-hairline py-4 text-left" disabled={busy||alert.read} onclick={()=>read(alert.id)}>
<span class="text-sm text-ink-2">{alert.read?'읽음':'새 알림'} · {new Date(alert.created).toLocaleDateString('ko-KR')}</span>
<p>{alert.persona} · {alert.kind==='delivered'?'답장이 도착했어요.':'답장이 평소보다 조금 늦어지고 있어요.'}</p>
</button>
{:else}<p class="py-4 text-ink-2">아직 알림이 없어요.</p>{/each}
{/if}
