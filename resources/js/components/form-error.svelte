<script lang="ts">
	import { firstError } from '#lib/notify.js';

	let { errors, class: className = '' }: { errors: Record<string, string | string[] | undefined>; class?: string } = $props();
	const message = $derived(firstError(errors));
</script>

{#if message}<p role="alert" class="text-destructive text-sm {className}">{message}</p>{/if}
