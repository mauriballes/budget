<script lang="ts">
	import { cn } from '#lib/utils.js';

	let { class: className }: { class?: string } = $props();
</script>

<span class={cn('text-foreground inline-flex items-center gap-2 text-lg font-bold tracking-tight', className)}>
	<img src="/favicon.svg" alt="" class="size-[1.6em] shrink-0" />
	Budget
</span>
