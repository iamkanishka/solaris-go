// Package payment defines SEPA transfers, direct debits, cash operations,
// top-ups, partner remittances, and transfer requests.
package payment

import "github.com/iamkanishka/solaris-go/internal/transport"

// ── SEPA ─────────────────────────────────────────────────────────────────────

// CreateCreditTransferParams initiates a SEPA Credit Transfer.
type CreateCreditTransferParams struct {
	RecipientIBAN transport.IBAN        `json:"recipient_iban"`
	RecipientName string                `json:"recipient_name"`
	Amount        transport.AmountCents `json:"amount"`
	Currency      transport.Currency    `json:"currency"`
	Reference     string                `json:"reference,omitempty"`
	EndToEndID    string                `json:"end_to_end_id,omitempty"`
	BatchID       string                `json:"batch_id,omitempty"`
	BookingDate   transport.ISODate     `json:"booking_date,omitempty"`
}

// CreditTransfer is the result of a SEPA Credit Transfer initiation.
type CreditTransfer struct {
	ID              string                `json:"id"`
	Amount          transport.Money       `json:"amount"`
	RecipientIBAN   transport.IBAN        `json:"recipient_iban"`
	RecipientName   string                `json:"recipient_name"`
	Reference       string                `json:"reference,omitempty"`
	Status          string                `json:"status"`
	CreatedAt       transport.ISODateTime `json:"created_at"`
	ChangeRequestID string                `json:"change_request_id,omitempty"`
}

// InstantReachability indicates whether a bank is reachable for Instant SEPA.
type InstantReachability struct {
	IBAN      transport.IBAN `json:"iban"`
	Reachable bool           `json:"reachable"`
}

// Mandate is a SEPA Direct Debit mandate.
type Mandate struct {
	ID                 string                 `json:"id"`
	CreditorIBAN       transport.IBAN         `json:"creditor_iban"`
	CreditorName       string                 `json:"creditor_name"`
	MandateReference   string                 `json:"mandate_reference"`
	CreditorIdentifier string                 `json:"creditor_identifier"`
	Status             string                 `json:"status"`
	SignedAt           *transport.ISODateTime `json:"signed_at,omitempty"`
	CreatedAt          transport.ISODateTime  `json:"created_at"`
}

// CreateMandateParams creates a SEPA Direct Debit mandate.
type CreateMandateParams struct {
	CreditorIBAN       transport.IBAN `json:"creditor_iban"`
	CreditorName       string         `json:"creditor_name"`
	MandateReference   string         `json:"mandate_reference"`
	CreditorIdentifier string         `json:"creditor_identifier"`
}

// CreateDirectDebitParams initiates a SEPA Direct Debit collection.
type CreateDirectDebitParams struct {
	MandateID      string                `json:"mandate_id"`
	Amount         transport.AmountCents `json:"amount"`
	Currency       transport.Currency    `json:"currency"`
	CollectionDate transport.ISODate     `json:"collection_date"`
	Description    string                `json:"description,omitempty"`
	EndToEndID     string                `json:"end_to_end_id,omitempty"`
}

// ── Cash operations (Viacash) ─────────────────────────────────────────────────

// CashOperationType distinguishes cash-in from cash-out.
type CashOperationType string

// Cash operation type constants.
const (
	CashOperationTypeIn  CashOperationType = "CASH_IN"
	CashOperationTypeOut CashOperationType = "CASH_OUT"
)

// CashOperationStatus represents the lifecycle state of a cash operation.
type CashOperationStatus string

// Cash operation status constants.
const (
	CashOperationStatusCreated  CashOperationStatus = "CREATED"
	CashOperationStatusPending  CashOperationStatus = "PENDING"
	CashOperationStatusPaid     CashOperationStatus = "PAID"
	CashOperationStatusCanceled CashOperationStatus = "CANCELED"
	CashOperationStatusExpired  CashOperationStatus = "EXPIRED"
)

// CashOperation represents a Viacash barcode cash-in or cash-out operation.
type CashOperation struct {
	ID            string                 `json:"id"`
	OperationType CashOperationType      `json:"operation_type"`
	Amount        transport.Money        `json:"amount"`
	Barcode       string                 `json:"barcode,omitempty"`
	Status        CashOperationStatus    `json:"status"`
	ExpiresAt     *transport.ISODateTime `json:"expires_at,omitempty"`
	CreatedAt     transport.ISODateTime  `json:"created_at"`
}

// CreateCashOperationParams configures a Viacash cash operation.
type CreateCashOperationParams struct {
	OperationType CashOperationType     `json:"operation_type"`
	Amount        transport.AmountCents `json:"amount"`
	Currency      transport.Currency    `json:"currency"`
}

// ── Instant top-ups ───────────────────────────────────────────────────────────

// InstantTopUp is a card-funded instant top-up.
type InstantTopUp struct {
	ID           string                `json:"id"`
	Amount       transport.Money       `json:"amount"`
	Status       string                `json:"status"`
	ClientSecret string                `json:"client_secret,omitempty"`
	CreatedAt    transport.ISODateTime `json:"created_at"`
}

// CreateInstantTopUpParams configures an instant top-up.
type CreateInstantTopUpParams struct {
	Amount          transport.AmountCents `json:"amount"`
	Currency        transport.Currency    `json:"currency"`
	PaymentMethodID string                `json:"payment_method_id,omitempty"`
}

// ── Partner remittances ───────────────────────────────────────────────────────

// PartnerRemittance is a transfer from a partner to a customer account.
type PartnerRemittance struct {
	ID          string                `json:"id"`
	Amount      transport.Money       `json:"amount"`
	Description string                `json:"description,omitempty"`
	Status      string                `json:"status"`
	CreatedAt   transport.ISODateTime `json:"created_at"`
}

// CreatePartnerRemittanceParams configures a partner remittance.
type CreatePartnerRemittanceParams struct {
	AccountID   string                `json:"account_id"`
	Amount      transport.AmountCents `json:"amount"`
	Currency    transport.Currency    `json:"currency"`
	Description string                `json:"description,omitempty"`
}

// ── Transfer requests ─────────────────────────────────────────────────────────

// TransferRequest is a reserved transfer that may be executed partially.
type TransferRequest struct {
	ID             string                `json:"id"`
	Amount         transport.Money       `json:"amount"`
	Status         string                `json:"status"`
	ExecutedAmount *transport.Money      `json:"executed_amount,omitempty"`
	CreatedAt      transport.ISODateTime `json:"created_at"`
}

// CreateTransferRequestParams configures a transfer request.
type CreateTransferRequestParams struct {
	AccountID string                `json:"account_id"`
	Amount    transport.AmountCents `json:"amount"`
	Currency  transport.Currency    `json:"currency"`
}

// ── Intra-customer ────────────────────────────────────────────────────────────

// CreateIntraCustomerTransferParams configures an intra-customer transfer.
type CreateIntraCustomerTransferParams struct {
	SenderAccountID   string                `json:"sender_account_id"`
	ReceiverAccountID string                `json:"receiver_account_id"`
	Amount            transport.AmountCents `json:"amount"`
	Currency          transport.Currency    `json:"currency"`
	Reference         string                `json:"reference,omitempty"`
}

// ── Reference payouts ─────────────────────────────────────────────────────────

// CreateReferencePayoutParams configures a reference account payout.
type CreateReferencePayoutParams struct {
	Amount    transport.AmountCents `json:"amount"`
	Currency  transport.Currency    `json:"currency"`
	Reference string                `json:"reference,omitempty"`
}
