<script lang="ts">
	import { share } from '#lib/reflect.js';
	import { cn } from '#lib/utils.js';

	let { value, mark, top, light = false }: { value: number; mark: number | null; top: number; light?: boolean } = $props();
</script>

<span class="relative block h-2" aria-hidden="true">
	<span class={cn('absolute inset-y-0 left-0', light ? 'bg-foreground/40' : 'bg-foreground/80')} style:width={share(value, top)}></span>
	{#if mark !== null}
		<span class="bg-foreground ring-card absolute -inset-y-0.5 -ml-px w-0.5 ring-1" style:left={share(mark, top)}></span>
	{/if}
</span>
