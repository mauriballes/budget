<script lang="ts">
	import CategoryForms from '#lib/components/settings/category-forms.svelte';
	import TokenManager from '#lib/components/settings/token-manager.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
</script>

<svelte:head><title>Settings · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<h2 class="text-xl font-semibold">Settings</h2>

	<Card.Root>
		<Card.Header>
			<Card.Title>Categories</Card.Title>
			<Card.Description>A category only takes money in its own currency.</Card.Description>
		</Card.Header>
		<Card.Content><CategoryForms /></Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Agent tokens</Card.Title>
			<Card.Description>
				Agents send notes with <code>POST /v1/notes</code> and <code>Authorization: Bearer &lt;token&gt;</code>.
			</Card.Description>
		</Card.Header>
		<Card.Content><TokenManager /></Card.Content>
	</Card.Root>
</div>
