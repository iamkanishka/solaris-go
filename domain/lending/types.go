// Package lending defines consumer loans, overdraft, Splitpay, account
// snapshots, and trade finance aggregates.
package lending

import "github.com/iamkanishka/solaris-go/internal/transport"

// Loan is an active or past consumer loan.
type Loan struct {
	ID          string                 `json:"id"`
	PersonID    string                 `json:"person_id"`
	Amount      transport.Money        `json:"amount"`
	Status      string                 `json:"status"`
	Purpose     string                 `json:"purpose,omitempty"`
	DisbursedAt *transport.ISODateTime `json:"disbursed_at,omitempty"`
	CreatedAt   transport.ISODateTime  `json:"created_at"`
}

// ListLoansParams extends ListParams with status filter.
type ListLoansParams struct {
	transport.ListParams
	Status string
}

// ToQuery converts the params to a query string map.
func (p ListLoansParams) ToQuery() map[string]string {
	q := p.ListParams.ToQuery()
	if p.Status != "" {
		q["status"] = p.Status
	}
	return q
}

// RepaymentSchedule is the full repayment plan for a loan.
type RepaymentSchedule struct {
	LoanID           string                 `json:"loan_id"`
	Installments     []RepaymentInstallment `json:"installments"`
	TotalAmount      transport.Money        `json:"total_amount"`
	TotalInterest    transport.Money        `json:"total_interest"`
	RemainingBalance transport.Money        `json:"remaining_balance"`
}

// RepaymentInstallment is a single payment within a repayment schedule.
type RepaymentInstallment struct {
	DueDate   transport.ISODate `json:"due_date"`
	Amount    transport.Money   `json:"amount"`
	Principal transport.Money   `json:"principal"`
	Interest  transport.Money   `json:"interest"`
	Fees      *transport.Money  `json:"fees,omitempty"`
	Status    string            `json:"status"`
}

// DunningCase is a collections case for an overdue loan.
type DunningCase struct {
	ID                string                `json:"id"`
	LoanID            string                `json:"loan_id"`
	Status            string                `json:"status"`
	OutstandingAmount transport.Money       `json:"outstanding_amount"`
	CreatedAt         transport.ISODateTime `json:"created_at"`
}

// LoanOffer is a specific loan offer within an application.
type LoanOffer struct {
	ID                   string          `json:"id"`
	Amount               transport.Money `json:"amount"`
	TermMonths           int             `json:"term_months"`
	NominalInterestRate  float64         `json:"nominal_interest_rate"`
	EffectiveAnnualRate  float64         `json:"effective_annual_rate"`
	MonthlyInstallment   transport.Money `json:"monthly_installment"`
	TotalRepaymentAmount transport.Money `json:"total_repayment_amount"`
}

// ConsumerLoanApplication tracks a consumer loan application.
type ConsumerLoanApplication struct {
	ID         string                `json:"id"`
	PersonID   string                `json:"person_id"`
	Amount     transport.Money       `json:"amount"`
	TermMonths int                   `json:"term_months"`
	Purpose    string                `json:"purpose,omitempty"`
	Status     string                `json:"status"`
	Offers     []LoanOffer           `json:"offers,omitempty"`
	CreatedAt  transport.ISODateTime `json:"created_at"`
}

// CreateConsumerLoanApplicationParams initiates a consumer loan application.
type CreateConsumerLoanApplicationParams struct {
	Amount     transport.AmountCents `json:"amount"`
	Currency   transport.Currency    `json:"currency"`
	TermMonths int                   `json:"term_months"`
	Purpose    string                `json:"purpose"`
	KycID      string                `json:"kyc_id,omitempty"`
}

// CreateLoanParams creates the loan after offer acceptance.
type CreateLoanParams struct {
	OfferID   string `json:"offer_id"`
	SigningID string `json:"signing_id,omitempty"`
}

// GetAnonymousOfferParams configures an anonymous pre-qualification request.
type GetAnonymousOfferParams struct {
	Amount             transport.AmountCents `json:"amount"`
	Currency           transport.Currency    `json:"currency"`
	TermMonths         int                   `json:"term_months"`
	MonthlyIncomeCents transport.AmountCents `json:"monthly_income_cents"`
	EmploymentStatus   string                `json:"employment_status"`
}

// OverdraftApplication tracks an overdraft facility application.
type OverdraftApplication struct {
	ID        string                `json:"id"`
	PersonID  string                `json:"person_id"`
	Status    string                `json:"status"`
	Limit     *transport.Money      `json:"limit,omitempty"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// SplitpayPlan is a buy-now-pay-later installment plan.
type SplitpayPlan struct {
	ID           string                `json:"id"`
	BookingID    string                `json:"booking_id"`
	PersonID     string                `json:"person_id"`
	Amount       transport.Money       `json:"amount"`
	Installments int                   `json:"installments"`
	Status       string                `json:"status"`
	CreatedAt    transport.ISODateTime `json:"created_at"`
}

// AccountSnapshot is a third-party bank account snapshot session.
type AccountSnapshot struct {
	ID        string                `json:"id"`
	PersonID  string                `json:"person_id"`
	Status    string                `json:"status"`
	URL       string                `json:"url,omitempty"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// TradeFinanceApplication tracks a trade finance credit line application.
type TradeFinanceApplication struct {
	ID                   string                `json:"id"`
	BusinessID           string                `json:"business_id"`
	Status               string                `json:"status"`
	RequestedCreditLimit *transport.Money      `json:"requested_credit_limit,omitempty"`
	CreatedAt            transport.ISODateTime `json:"created_at"`
}

// CreateTradeFinanceApplicationParams configures a trade finance application.
type CreateTradeFinanceApplicationParams struct {
	RequestedCreditLimit *transport.AmountCents `json:"requested_credit_limit,omitempty"`
	Currency             transport.Currency     `json:"currency,omitempty"`
	Purpose              string                 `json:"purpose,omitempty"`
}

// Trade represents a single trade drawn against a credit line.
type Trade struct {
	ID            string                `json:"id"`
	BusinessID    string                `json:"business_id"`
	Amount        transport.Money       `json:"amount"`
	SupplierName  string                `json:"supplier_name,omitempty"`
	InvoiceNumber string                `json:"invoice_number,omitempty"`
	Status        string                `json:"status"`
	CreatedAt     transport.ISODateTime `json:"created_at"`
}

// CreateTradeParams configures a new trade.
type CreateTradeParams struct {
	Amount        transport.AmountCents `json:"amount"`
	Currency      transport.Currency    `json:"currency"`
	SupplierName  string                `json:"supplier_name,omitempty"`
	InvoiceNumber string                `json:"invoice_number,omitempty"`
}

// SetPaybackPlanParams configures a trade payback plan.
type SetPaybackPlanParams struct {
	RepaymentDate    string `json:"repayment_date"`
	DisbursementDate string `json:"disbursement_date"`
}
