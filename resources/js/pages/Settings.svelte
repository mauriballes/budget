<script lang="ts">
	import CategoryForms from '#components/settings/category-forms.svelte';
	import CategoryList from '#components/settings/category-list.svelte';
	import PasswordForm from '#components/settings/password-form.svelte';
	import TokenManager from '#components/settings/token-manager.svelte';
	import * as Card from '#components/ui/card/index.js';
	import type { Group, Token } from '#lib/types.js';

	let { groups, tokens }: { groups: Group[]; tokens: Token[] } = $props();
</script>

<svelte:head><title>Settings · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<h2 class="text-xl font-semibold">Settings</h2>

	<Card.Root>
		<Card.Header>
			<Card.Title>Categories</Card.Title>
			<Card.Description>A category only takes money in its own currency.</Card.Description>
		</Card.Header>
		<Card.Content class="flex flex-col gap-6"><CategoryList {groups} /><CategoryForms {groups} /></Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Agent tokens</Card.Title>
			<Card.Description>
				Notes only saves drafts and reads balances through MCP. Full access can also change your accounts, transactions,
				and budget through <code>/v1</code>. No token can manage tokens, users, or your password.
			</Card.Description>
		</Card.Header>
		<Card.Content><TokenManager {tokens} /></Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Password</Card.Title>
			<Card.Description>Other devices are signed out. Agent tokens keep working.</Card.Description>
		</Card.Header>
		<Card.Content><PasswordForm /></Card.Content>
	</Card.Root>
</div>
