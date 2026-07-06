// Package card defines the Card aggregate and related value objects.
package card

import "github.com/iamkanishka/solaris-go/internal/transport"

// CardType identifies the card product.
//
// CardType is intentionally named for clarity when re-exported as solaris.CardType.
type CardType string

// Card type constants.
const (
	TypeVirtualVisaBusinessDebit        CardType = "VIRTUAL_VISA_BUSINESS_DEBIT"
	TypeVirtualVisaCredit               CardType = "VIRTUAL_VISA_CREDIT"
	TypePhysicalVisaBusinessDebit       CardType = "PHYSICAL_VISA_BUSINESS_DEBIT"
	TypeVirtualMastercardBusinessDebit  CardType = "VIRTUAL_MASTERCARD_BUSINESS_DEBIT"
	TypePhysicalMastercardBusinessDebit CardType = "PHYSICAL_MASTERCARD_BUSINESS_DEBIT"
)

// Status represents the lifecycle state of a card.
type Status string

// Card status constants.
const (
	StatusProcessing                 Status = "PROCESSING"
	StatusInactive                   Status = "INACTIVE"
	StatusActive                     Status = "ACTIVE"
	StatusBlocked                    Status = "BLOCKED"
	StatusBlockedBySolaris           Status = "BLOCKED_BY_SOLARIS"
	StatusActivationBlockedBySolaris Status = "ACTIVATION_BLOCKED_BY_SOLARIS"
	StatusLost                       Status = "LOST"
	StatusStolen                     Status = "STOLEN"
	StatusClosed                     Status = "CLOSED"
)

// WalletType identifies the digital wallet for card tokenization.
type WalletType string

// Wallet type constants.
const (
	WalletApplePay  WalletType = "APPLE_PAY"
	WalletGooglePay WalletType = "GOOGLE_PAY"
)

// Card is a payment card record.
type Card struct {
	ID         string                `json:"id"`
	Type       CardType              `json:"type"`
	Status     Status                `json:"status"`
	Line1      string                `json:"line_1"`
	MaskedPAN  string                `json:"masked_pan,omitempty"`
	ExpiryDate string                `json:"expiry_date,omitempty"`
	AccountID  string                `json:"account_id"`
	PersonID   string                `json:"person_id,omitempty"`
	BusinessID string                `json:"business_id,omitempty"`
	CreatedAt  transport.ISODateTime `json:"created_at"`
}

// Limits defines spending limits for a card.
type Limits struct {
	DailyATMLimit        *transport.Money `json:"daily_atm_limit,omitempty"`
	DailyPurchaseLimit   *transport.Money `json:"daily_purchase_limit,omitempty"`
	MonthlyATMLimit      *transport.Money `json:"monthly_atm_limit,omitempty"`
	MonthlyPurchaseLimit *transport.Money `json:"monthly_purchase_limit,omitempty"`
}

// Authorization is a pending or settled card transaction.
type Authorization struct {
	ID                   string                `json:"id"`
	CardID               string                `json:"card_id"`
	Amount               transport.Money       `json:"amount"`
	Status               string                `json:"status"`
	MerchantName         string                `json:"merchant_name,omitempty"`
	MerchantCategoryCode string                `json:"merchant_category_code,omitempty"`
	CreatedAt            transport.ISODateTime `json:"created_at"`
}

// Token is a digital wallet tokenization record.
type Token struct {
	ID         string                `json:"id"`
	CardID     string                `json:"card_id"`
	WalletType WalletType            `json:"wallet_type"`
	Status     string                `json:"status"`
	CreatedAt  transport.ISODateTime `json:"created_at"`
}

// CreateParams configures a new card.
type CreateParams struct {
	Type  CardType `json:"type"`
	Line1 string   `json:"line_1"`
}

// CreateTokenParams configures a digital wallet tokenization.
type CreateTokenParams struct {
	WalletType     WalletType `json:"wallet_type"`
	Nonce          string     `json:"nonce,omitempty"`
	NonceSignature string     `json:"nonce_signature,omitempty"`
}

// CreditCardApplication tracks a business credit card application.
type CreditCardApplication struct {
	ID         string                `json:"id"`
	BusinessID string                `json:"business_id"`
	Status     string                `json:"status"`
	CreatedAt  transport.ISODateTime `json:"created_at"`
}
