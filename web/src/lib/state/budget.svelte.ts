import { listAccounts } from '#lib/api/accounts.js';
import { listDrafts } from '#lib/api/drafts.js';
import { getPlan } from '#lib/api/plan.js';
import type { Account, Category, Currency, Draft, Plan } from '#lib/api/types.js';
import { thisMonth } from '#lib/money.js';

// Data more than one screen needs: the shell header (month, Ready to Assign),
// the sidebar (accounts, inbox count), and the plan/inbox/accounts pages.
// Pages call refresh() after any change to the ledger.
class Budget {
	month = $state(thisMonth());
	plan = $state<Plan | null>(null);
	accounts = $state<Account[]>([]);
	drafts = $state<Draft[]>([]);

	categories: Category[] = $derived((this.plan?.groups ?? []).flatMap((g) => g.categories ?? []));

	readyToAssign(currency: Currency): number {
		return this.plan?.ready_to_assign.find((b) => b.currency === currency)?.amount ?? 0;
	}

	async refresh() {
		const [plan, accounts, drafts] = await Promise.all([
			getPlan(this.month),
			listAccounts(),
			listDrafts()
		]);
		this.plan = plan;
		this.accounts = accounts;
		this.drafts = drafts;
	}

	async setMonth(month: string) {
		this.month = month;
		this.plan = await getPlan(month);
	}

	reset() {
		this.plan = null;
		this.accounts = [];
		this.drafts = [];
		this.month = thisMonth();
	}
}

export const budget = new Budget();
