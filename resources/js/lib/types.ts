export type Currency = 'BOB' | 'USD';
export const CURRENCIES: Currency[] = ['BOB', 'USD'];

export type AccountType = 'checking' | 'savings' | 'cash';
export const ACCOUNT_TYPES: AccountType[] = ['checking', 'savings', 'cash'];

export type Lab = 'year_plan' | 'rebalance';

export type User = {
	id: number;
	email: string;
	is_admin: boolean;
	labs: Record<Lab, boolean>;
};

export type Budget = { id: number; name: string; access: 'owner' | 'edit' | 'view'; owner_email: string };

export type DeletedBudget = { id: number; name: string; restorable_until: string };

export type Member = { user_id: number; email: string; access: 'edit' | 'view'; status: ManagedUser['status'] };

export type Invitation = {
	id: number;
	budget_name: string;
	owner_email: string;
	email: string;
	access: 'edit' | 'view';
	expires_at: string;
};

export type ManagedUser = Omit<User, 'labs'> & { status: 'pending' | 'active' | 'rejected' | 'suspended'; created_at: string };

export type Account = {
	id: number;
	name: string;
	type: AccountType;
	currency: Currency;
	balance: number;
	closed: boolean;
};

export type GoalProgress = { saved: number; to_go: number; needed: number };

export type Category = {
	id: number;
	group_id: number;
	name: string;
	currency: Currency;
	hidden: boolean;
	target: number;
	due_day: number;
	due_date?: string;
	goal: number;
	goal_date: string;
	goal_progress?: GoalProgress;
	assigned: number;
	activity: number;
	available: number;
};

export type Group = { id: number; name: string; categories: Category[] };

export type DuePayment = { category_id: number; name: string; currency: Currency; missing: number; date: string };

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

export type Activity = { category_id: number; transactions: Transaction[] };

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
	ready_to_assign: number;
	month: string;
	category_name: string;
	account_name: string;
};

export type YearMonth = {
	month: string;
	income: number;
	own_income: number | null;
	planned: number;
	left: number;
	running_total: number;
};

export type YearItem = {
	id: number;
	category_id: number | null;
	name: string;
	kind: 'monthly' | 'total';
	amount: number;
	start_month: string;
	end_month: string;
	months: (number | null)[];
};

export type YearPlan = {
	id: number;
	currency: Currency;
	start_month: string;
	starting_money: number;
	monthly_income: number;
	months: YearMonth[];
	items: YearItem[];
	outside: YearItem[];
};

export type YearPlanCategory = { id: number; name: string; hidden: boolean };

export type ReflectPeriod = { currency: Currency; month: string; first: string; current: string; today: string };

export type ReflectMonth = { month: string; has_data: boolean; money_in: number; spent: number };

export type ReflectSpending = { id: number; name: string; spent: number; usual: number | null };

export type ReflectGroup = ReflectSpending & { categories: ReflectSpending[] };

export type ReflectPoint = {
	kind: 'rise' | 'one_purchase' | 'target' | 'bills';
	category_id?: number;
	name?: string;
	amount: number;
	spent: number;
	usual: number;
	purchases: number;
	percent: number;
};

export type ReflectPace = { spent: number[]; usual: number[] };

export type ReflectTarget = { category_id: number; name: string; target: number; typical: number };

export type Reflection = {
	period: ReflectPeriod;
	comparable: boolean;
	months: ReflectMonth[];
	starting: number;
	adjustments: number;
	groups: ReflectGroup[];
	points: ReflectPoint[];
	pace: ReflectPace | null;
	targets_ready: boolean;
	targets: ReflectTarget[];
	targets_close: number;
};

export type CategoryReflection = {
	period: ReflectPeriod;
	id: number;
	name: string;
	target: number;
	usual: number | null;
	months: { month: string; has_data: boolean; spent: number; purchases: number; typical: number }[];
	transactions: Transaction[];
};

export type Token = {
	id: number;
	name: string;
	prefix: string;
	permission: 'notes' | 'full';
	created_at: string;
	budget_id: number;
	budget_name: string;
};
