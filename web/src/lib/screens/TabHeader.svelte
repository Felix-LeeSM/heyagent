<script lang="ts">
import { Bell } from '@lucide/svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';

interface Props {
	title: string;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	heading?: HTMLHeadingElement;
	focusable?: boolean;
}

let {
	title,
	unreadNotices = 0,
	onOpenAlerts,
	heading = $bindable(),
	focusable = false
}: Props = $props();
</script>

<ActionBar class="min-h-13 bg-card py-1.5 lg:px-6">
	{#if focusable}
		<h1
			bind:this={heading}
			tabindex="-1"
			class="truncate text-lg font-bold tracking-tight text-ink-1"
		>
			{title}
		</h1>
	{:else}
		<h1 class="truncate text-lg font-bold tracking-tight text-ink-1">
			{title}
		</h1>
	{/if}
	{#if onOpenAlerts}
		<Button
			variant="ghost"
			size="icon"
			class="relative -mr-2 lg:hidden"
			aria-label={unreadNotices > 0 ? `알림 (읽지 않음 ${unreadNotices}건)` : '알림'}
			onclick={onOpenAlerts}
		>
			<Bell size={19} strokeWidth={2} aria-hidden="true" />
			{#if unreadNotices > 0}
				<span class="absolute top-2.5 right-2.5 size-2 rounded-full bg-accent ring-2 ring-card" aria-hidden="true"></span>
			{/if}
		</Button>
	{/if}
</ActionBar>
