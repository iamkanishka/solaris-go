// Package account defines the Account aggregate and related value objects.
package account

import "github.com/iamkanishka/solaris-go/internal/transport"

// AccountType classifies what kind of account this is.
//
// AccountType is intentionally named for clarity when re-exported as solaris.AccountType.
type AccountType string

// Account type constants.
const (
	TypeCheckingPersonal     AccountType = "CHECKING_PERSONAL"
	TypeCheckingBusiness     AccountType = "CHECKING_BUSINESS"
	TypeSavingsPersonal      AccountType = "SAVINGS_PERSONAL"
	TypeSavingsBusiness      AccountType = "SAVINGS_BUSINESS"
	TypeEmoneyPrepaid        AccountType = "EMONEY_PREPAID"
	TypeEmoneyPrepaidPooling AccountType = "EMONEY_PREPAID_POOLING"
	TypeEmoneyParking        AccountType = "EMONEY_PARKING"
)

// Status represents the lifecycle state of an account.
type Status string

// Account status constants.
const (
	StatusActive  Status = "ACTIVE"
	StatusBlocked Status = "BLOCKED"
	StatusClosed  Status = "CLOSED"
	StatusClosing Status = "CLOSING"
)

// Account is a Solaris bank account.
type Account struct {
	ID          string                `json:"id"`
	IBAN        transport.IBAN        `json:"iban"`
	BIC         transport.BIC         `json:"bic,omitempty"`
	AccountType AccountType           `json:"account_type"`
	Status      Status                `json:"status"`
	Currency    transport.Currency    `json:"currency"`
	PersonID    string                `json:"person_id,omitempty"`
	BusinessID  string                `json:"business_id,omitempty"`
	CreatedAt   transport.ISODateTime `json:"created_at"`
	UpdatedAt   transport.ISODateTime `json:"updated_at"`
}

// Balance holds the available and booked balances.
type Balance struct {
	Balance          transport.Money `json:"balance"`
	AvailableBalance transport.Money `json:"available_balance"`
}

// Booking is a transaction record on an account.
type Booking struct {
	ID            string                `json:"id"`
	Amount        transport.Money       `json:"amount"`
	ValutaDate    transport.ISODate     `json:"valuta_date"`
	BookingDate   transport.ISODate     `json:"booking_date"`
	Description   string                `json:"description,omitempty"`
	TransactionID string                `json:"transaction_id,omitempty"`
	BookingType   string                `json:"booking_type,omitempty"`
	CreditorIBAN  transport.IBAN        `json:"creditor_iban,omitempty"`
	DebtorIBAN    transport.IBAN        `json:"debtor_iban,omitempty"`
	EndToEndID    string                `json:"end_to_end_id,omitempty"`
	CreatedAt     transport.ISODateTime `json:"created_at"`
}

// ListBookingsParams extends ListParams with booking-specific filters.
type ListBookingsParams struct {
	transport.ListParams
	FromBookingDate string
	ToBookingDate   string
	TransactionType string
}

// ToQuery converts listing params to a query string map.
func (p ListBookingsParams) ToQuery() map[string]string {
	q := p.ListParams.ToQuery()
	if p.FromBookingDate != "" {
		q["from_booking_date"] = p.FromBookingDate
	}
	if p.ToBookingDate != "" {
		q["to_booking_date"] = p.ToBookingDate
	}
	if p.TransactionType != "" {
		q["transaction_type"] = p.TransactionType
	}
	return q
}

// Reservation is an outstanding card authorisation or hold.
type Reservation struct {
	ID        string                 `json:"id"`
	Amount    transport.Money        `json:"amount"`
	ExpiresAt *transport.ISODateTime `json:"expires_at,omitempty"`
	CreatedAt transport.ISODateTime  `json:"created_at"`
}

// Seizure is a court-ordered freeze on account funds.
type Seizure struct {
	ID                string                `json:"id"`
	Amount            transport.Money       `json:"amount"`
	OutstandingAmount transport.Money       `json:"outstanding_amount"`
	Status            string                `json:"status"`
	CreatedAt         transport.ISODateTime `json:"created_at"`
}

// BankStatement represents a generated account statement.
type BankStatement struct {
	ID        string                `json:"id"`
	FromDate  transport.ISODate     `json:"from_date"`
	ToDate    transport.ISODate     `json:"to_date"`
	Status    string                `json:"status"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// TrustedIBAN is an external IBAN allowlisted for 2FA-free transfers.
type TrustedIBAN struct {
	ID     string         `json:"id"`
	IBAN   transport.IBAN `json:"iban"`
	Name   string         `json:"name,omitempty"`
	Status string         `json:"status"`
}

// VirtualIBAN is a virtual IBAN attached to an account for routing purposes.
type VirtualIBAN struct {
	ID        string                `json:"id"`
	IBAN      transport.IBAN        `json:"iban"`
	Status    string                `json:"status"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// IBANLookupResult is the result of validating an IBAN.
type IBANLookupResult struct {
	IBAN     transport.IBAN `json:"iban"`
	BankName string         `json:"bank_name,omitempty"`
	BIC      transport.BIC  `json:"bic,omitempty"`
	Valid    bool           `json:"valid"`
}

// ReferenceAccount is an external IBAN used as a payout destination.
type ReferenceAccount struct {
	ID        string                `json:"id"`
	IBAN      transport.IBAN        `json:"iban"`
	Name      string                `json:"name,omitempty"`
	Status    string                `json:"status"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// TaxExemption is a German Freistellungsauftrag (tax-free savings allowance).
type TaxExemption struct {
	ID          string                `json:"id"`
	AmountCents transport.AmountCents `json:"amount_cents"`
	ValidFrom   transport.ISODate     `json:"valid_from"`
	ValidUntil  *transport.ISODate    `json:"valid_until,omitempty"`
	Status      string                `json:"status"`
}

// ClosureRequest represents a request to close an account.
type ClosureRequest struct {
	ID        string                `json:"id"`
	AccountID string                `json:"account_id"`
	Status    string                `json:"status"`
	Reason    string                `json:"reason,omitempty"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}
