package ynab

// Plan holds the parts of GET /plans/{id} the import reads. Amounts are
// milliunits: 1000 is one unit of the plan's currency.
type Plan struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	CurrencyFormat struct {
		ISOCode string `json:"iso_code"`
	} `json:"currency_format"`
	Accounts        []Account        `json:"accounts"`
	CategoryGroups  []CategoryGroup  `json:"category_groups"`
	Categories      []Category       `json:"categories"`
	Payees          []Payee          `json:"payees"`
	Transactions    []Transaction    `json:"transactions"`
	Subtransactions []Subtransaction `json:"subtransactions"`
	Months          []Month          `json:"months"`
}

type Account struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	OnBudget bool   `json:"on_budget"`
	Closed   bool   `json:"closed"`
	Balance  int64  `json:"balance"`
	Deleted  bool   `json:"deleted"`
}

type CategoryGroup struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Hidden  bool   `json:"hidden"`
	Deleted bool   `json:"deleted"`
}

type Category struct {
	ID              string `json:"id"`
	CategoryGroupID string `json:"category_group_id"`
	Name            string `json:"name"`
	Hidden          bool   `json:"hidden"`
	Deleted         bool   `json:"deleted"`
}

type Payee struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Transaction struct {
	ID                    string  `json:"id"`
	Date                  string  `json:"date"`
	Amount                int64   `json:"amount"`
	Memo                  *string `json:"memo"`
	AccountID             string  `json:"account_id"`
	PayeeID               *string `json:"payee_id"`
	CategoryID            *string `json:"category_id"`
	TransferAccountID     *string `json:"transfer_account_id"`
	TransferTransactionID *string `json:"transfer_transaction_id"`
	Deleted               bool    `json:"deleted"`
}

type Subtransaction struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

type Month struct {
	Month        string          `json:"month"` // YYYY-MM-01
	ToBeBudgeted int64           `json:"to_be_budgeted"`
	Categories   []MonthCategory `json:"categories"`
}

type MonthCategory struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Budgeted int64  `json:"budgeted"`
	Balance  int64  `json:"balance"`
	Deleted  bool   `json:"deleted"`
}
