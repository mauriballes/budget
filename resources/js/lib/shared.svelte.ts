import { usePage } from '@inertiajs/svelte';
import type { Account, Balance, Budget, Currency, User } from '#lib/types.js';

type Shared = {
	auth: { user: User | null };
	month: string;
	budget?: Budget;
	budgets?: Budget[];
	accounts?: Account[];
	readyToAssign?: Balance[];
	inboxCount?: number;
};

const page = usePage();

export const shared = {
	get props() {
		return page.props as unknown as Shared;
	},
	get user() {
		return this.props.auth?.user ?? null;
	},
	get month() {
		return this.props.month;
	},
	get budget() {
		return this.props.budget;
	},
	get canEdit() {
		return !!this.budget && this.budget.access !== 'view';
	},
	get budgets() {
		return this.props.budgets ?? [];
	},
	get accounts() {
		return this.props.accounts ?? [];
	},
	get inboxCount() {
		return this.props.inboxCount ?? 0;
	},
	get path() {
		return page.url.split(/[?#]/)[0];
	},
	readyToAssign(currency: Currency) {
		return this.props.readyToAssign?.find((b) => b.currency === currency)?.amount ?? 0;
	}
};
