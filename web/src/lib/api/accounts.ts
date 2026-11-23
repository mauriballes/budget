import { get, patch, post } from './client';
import type { Account, AccountType, Currency, Transaction } from './types';

export const listAccounts = () => get<Account[]>('/v1/accounts');

export const createAccount = (a: {
	name: string;
	type: AccountType;
	currency: Currency;
	starting_balance: number;
	date: string;
}) => post<Account>('/v1/accounts', a);

/** Only a zero-balance account can close; reopening always works. */
export const setAccountClosed = (id: number, closed: boolean) => patch<Account>(`/v1/accounts/${id}`, { closed });

export const listTransactions = (accountId: number) =>
	get<Transaction[]>(`/v1/accounts/${accountId}/transactions`);

/** amount is signed: positive inflow, negative outflow. category_id null = Ready to Assign. */
export const createTransaction = (t: {
	account_id: number;
	category_id: number | null;
	amount: number;
	date: string;
	payee?: string;
	memo?: string;
}) => post<Transaction>('/v1/transactions', t);

export const transfer = (t: {
	from_account_id: number;
	to_account_id: number;
	amount: number;
	date: string;
	memo?: string;
}) => post('/v1/transfers', t);

export const reconcile = (accountId: number, balance: number, date: string) =>
	post<Account>(`/v1/accounts/${accountId}/reconcile`, { balance, date });
