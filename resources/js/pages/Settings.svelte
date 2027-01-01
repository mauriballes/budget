<script lang="ts">
	import BudgetNameForm from '#components/settings/budget-name-form.svelte';
	import CategoryForms from '#components/settings/category-forms.svelte';
	import CategoryList from '#components/settings/category-list.svelte';
	import DeletedBudgets from '#components/settings/deleted-budgets.svelte';
	import DeleteBudgetForm from '#components/settings/delete-budget-form.svelte';
	import Labs from '#components/settings/labs.svelte';
	import PasswordForm from '#components/settings/password-form.svelte';
	import SharedWithYou from '#components/settings/shared-with-you.svelte';
	import Sharing from '#components/settings/sharing.svelte';
	import TokenManager from '#components/settings/token-manager.svelte';
	import * as Card from '#components/ui/card/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { DeletedBudget, Group, Invitation, Member, Token } from '#lib/types.js';

	let {
		groups,
		tokens,
		deletedBudgets,
		members,
		invitations
	}: { groups: Group[]; tokens: Token[]; deletedBudgets: DeletedBudget[]; members?: Member[]; invitations?: Invitation[] } = $props();
</script>

<svelte:head><title>Settings · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<h2 class="text-xl font-semibold">Settings</h2>

	{#if shared.budget}
		<Card.Root>
			<Card.Header>
				<Card.Title>Budget</Card.Title>
				<Card.Description>Each budget has its own accounts, categories, inbox, and agent tokens.</Card.Description>
			</Card.Header>
			<Card.Content>
				{#key shared.budget.id}
					{#if shared.budget.access === 'owner'}<BudgetNameForm budget={shared.budget} />{:else}<SharedWithYou />{/if}
				{/key}
			</Card.Content>
		</Card.Root>
	{/if}

	{#if members && invitations}
		<Card.Root>
			<Card.Header>
				<Card.Title>Sharing</Card.Title>
				<Card.Description>
					Create a link and send it yourself. It works once, for 7 days, and only for that email. Someone new also needs
					an admin's approval.
				</Card.Description>
			</Card.Header>
			<Card.Content>{#key shared.budget?.id}<Sharing {members} {invitations} />{/key}</Card.Content>
		</Card.Root>
	{/if}

	<Card.Root>
		<Card.Header>
			<Card.Title>Labs</Card.Title>
			<Card.Description>Experiments that may change or go away. Your choice applies only to you, in every budget you open.</Card.Description>
		</Card.Header>
		<Card.Content><Labs /></Card.Content>
	</Card.Root>

	{#if shared.canEdit}
		<Card.Root>
			<Card.Header>
				<Card.Title>Categories</Card.Title>
				<Card.Description>A category only takes money in its own currency.</Card.Description>
			</Card.Header>
			<Card.Content class="flex flex-col gap-6"><CategoryList {groups} /><CategoryForms {groups} /></Card.Content>
		</Card.Root>
	{/if}

	<Card.Root>
		<Card.Header>
			<Card.Title>Agent tokens</Card.Title>
			<Card.Description>
				A Notes only token can add drafts and read balances. A Full access token can also change your accounts,
				transactions, and budget. {#if shared.canEdit}A new token works only in {shared.budget?.name}.{:else}You need edit access to create one for this budget.{/if} No token can manage tokens, users, or your password.
			</Card.Description>
		</Card.Header>
		<Card.Content><TokenManager {tokens} /></Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Password</Card.Title>
			<Card.Description>Changing it signs out your other devices. Agent tokens keep working.</Card.Description>
		</Card.Header>
		<Card.Content><PasswordForm /></Card.Content>
	</Card.Root>

	{#if shared.budget?.access === 'owner'}
		<Card.Root>
			<Card.Header>
				<Card.Title>Delete budget</Card.Title>
				<Card.Description>
					{shared.budget.name} closes for you and everyone you share it with, and its agent tokens stop working. You can
					restore it for 30 days. After that it is erased for good.
				</Card.Description>
			</Card.Header>
			<Card.Content>{#key shared.budget.id}<DeleteBudgetForm budget={shared.budget} />{/key}</Card.Content>
		</Card.Root>
	{/if}

	{#if deletedBudgets.length}
		<Card.Root>
			<Card.Header>
				<Card.Title>Deleted budgets</Card.Title>
				<Card.Description>Restoring one also brings back its members and agent tokens.</Card.Description>
			</Card.Header>
			<Card.Content><DeletedBudgets budgets={deletedBudgets} /></Card.Content>
		</Card.Root>
	{/if}
</div>
