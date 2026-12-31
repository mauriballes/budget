<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';

	let confirming = $state(false);
	const leave = () => router.delete(`/members/${shared.user?.id}`, toastErrors);
</script>

<div class="flex flex-col items-start gap-3 text-sm">
	<p class="break-words">
		{shared.budget?.owner_email} shares this budget with you. You can {shared.canEdit ? 'view and edit it' : 'view it, but not change it'}.
	</p>
	{#if confirming}
		<p>You will need a new invitation to come back. Your agent tokens for this budget will stop working.</p>
		<div class="flex gap-2">
			<Button size="sm" variant="destructive" onclick={leave}>Leave this budget</Button>
			<Button size="sm" variant="ghost" onclick={() => (confirming = false)}>Stay</Button>
		</div>
	{:else}
		<Button size="sm" variant="outline" onclick={() => (confirming = true)}>Leave budget</Button>
	{/if}
</div>
