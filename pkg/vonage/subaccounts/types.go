package subaccounts

// Account describes a primary account or subaccount.
type Account struct {
	APIKey                   string   `json:"api_key"`
	Name                     string   `json:"name"`
	Secret                   string   `json:"secret,omitempty"`
	PrimaryAccountAPIKey     string   `json:"primary_account_api_key"`
	UsePrimaryAccountBalance bool     `json:"use_primary_account_balance"`
	Suspended                bool     `json:"suspended"`
	Balance                  *float64 `json:"balance"`
	CreditLimit              *float64 `json:"credit_limit"`
	CreatedAt                string   `json:"created_at"`
}

// SubaccountsList is the result of listing subaccounts.
type SubaccountsList struct {
	PrimaryAccount *Account
	Subaccounts    []Account
}

// listResponse is the wire format of the subaccounts listing.
type listResponse struct {
	Embedded struct {
		PrimaryAccount *Account  `json:"primary_account"`
		Subaccounts    []Account `json:"subaccounts"`
	} `json:"_embedded"`
}

// CreateSubaccountRequest is the request body for creating a subaccount.
type CreateSubaccountRequest struct {
	Name                     string `json:"name"`
	Secret                   string `json:"secret,omitempty"`
	UsePrimaryAccountBalance *bool  `json:"use_primary_account_balance,omitempty"`
}

// UpdateSubaccountRequest is the request body for modifying a subaccount.
// Nil fields are left unchanged.
type UpdateSubaccountRequest struct {
	Suspended                *bool   `json:"suspended,omitempty"`
	UsePrimaryAccountBalance *bool   `json:"use_primary_account_balance,omitempty"`
	Name                     *string `json:"name,omitempty"`
}

// TransferRequest is the request body for balance and credit transfers.
type TransferRequest struct {
	// From is the API key of the account the amount is transferred from.
	From string `json:"from"`
	// To is the API key of the account the amount is transferred to.
	To string `json:"to"`
	// Amount is the amount to transfer in EUR.
	Amount float64 `json:"amount"`
	// Reference is an optional free-form reference.
	Reference string `json:"reference,omitempty"`
}

// BalanceTransfer is a completed balance transfer.
type BalanceTransfer struct {
	ID        string  `json:"balance_transfer_id"`
	Amount    float64 `json:"amount"`
	From      string  `json:"from"`
	To        string  `json:"to"`
	Reference string  `json:"reference"`
	CreatedAt string  `json:"created_at"`
}

// CreditTransfer is a completed credit transfer.
type CreditTransfer struct {
	ID        string  `json:"credit_transfer_id"`
	Amount    float64 `json:"amount"`
	From      string  `json:"from"`
	To        string  `json:"to"`
	Reference string  `json:"reference"`
	CreatedAt string  `json:"created_at"`
}

// ListTransfersOptions filters transfer listings. Zero values are omitted.
type ListTransfersOptions struct {
	// StartDate is an ISO 8601 timestamp; only transfers at or after it
	// are returned.
	StartDate string
	// EndDate is an ISO 8601 timestamp; only transfers before it are
	// returned.
	EndDate string
	// Subaccount restricts results to transfers involving this API key.
	Subaccount string
}

// balanceTransfersResponse is the wire format of the balance transfer
// listing.
type balanceTransfersResponse struct {
	Embedded struct {
		BalanceTransfers []BalanceTransfer `json:"balance_transfers"`
	} `json:"_embedded"`
}

// creditTransfersResponse is the wire format of the credit transfer listing.
type creditTransfersResponse struct {
	Embedded struct {
		CreditTransfers []CreditTransfer `json:"credit_transfers"`
	} `json:"_embedded"`
}

// NumberTransferRequest is the request body for transferring a number
// between accounts.
type NumberTransferRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Number  string `json:"number"`
	Country string `json:"country"`
}

// NumberTransfer is the result of a number transfer.
type NumberTransfer struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Number  string `json:"number"`
	Country string `json:"country"`
}
