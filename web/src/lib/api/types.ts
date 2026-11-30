// JSON shapes returned by the Go API. Money is always integer minor units.

export type Currency = 'BOB' | 'USD';
export const CURRENCIES: Currency[] = ['BOB', 'USD'];

export type AccountType = 'checking' | 'savings' | 'cash';
export const ACCOUNT_TYPES: AccountType[] = ['checking', 'savings', 'cash'];

export type User = {
	id: number;
	email: string;
	status: 'pending' | 'active' | 'rejected';
	is_admin: boolean;
};

export type Account = {
	id: number;
	name: string;
	type: AccountType;
	currency: Currency;
	balance: number;
	closed: boolean;
};

export type Category = {
	id: number;
	group_id: number;
	name: string;
	currency: Currency;
	hidden: boolean;
	assigned: number;
	activity: number;
	available: number;
};

export type Group = { id: number; name: string; categories: Category[] };

export type Balance = { currency: Currency; amount: number };

export type Plan = { month: string; ready_to_assign: Balance[]; groups: Group[] };

export type Transaction = {
	id: number;
	account_id: number;
	category_id: number | null;
	amount: number;
	currency: Currency;
	date: string;
	payee: string;
	memo: string;
	kind: string;
	transfer_id?: number;
};

export type Draft = {
	id: number;
	raw_text: string;
	amount: number | null;
	currency: Currency | null;
	account_id: number | null;
	suggested_category_id: number | null;
	parse_error: string | null;
	status: string;
	created_at: string;
};

export type ConfirmResult = {
	transaction: Transaction;
	overspent: boolean;
	available: number;
	cover_candidates: Category[];
	/** The category currency's unassigned money; covering from it is assign(). */
	ready_to_assign: number;
};

export type Token = { id: number; name: string; prefix: string; created_at: string };
