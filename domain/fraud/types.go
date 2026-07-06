// Package fraud defines the Card Fraud Case and Chargeback aggregates.
package fraud

import "github.com/iamkanishka/solaris-go/internal/transport"

// CaseStatus represents the lifecycle state of a fraud case.
type CaseStatus string

// Fraud case status constants.
const (
	CaseStatusPending   CaseStatus = "PENDING"
	CaseStatusConfirmed CaseStatus = "CONFIRMED"
	CaseStatusDeclined  CaseStatus = "DECLINED"
	CaseStatusTimedOut  CaseStatus = "TIMED_OUT"
)

// Case represents a card fraud detection case.
type Case struct {
	ID         string                 `json:"id"`
	CardID     string                 `json:"card_id"`
	Status     CaseStatus             `json:"status"`
	Amount     transport.Money        `json:"amount"`
	MerchantID string                 `json:"merchant_id,omitempty"`
	ResolvedAt *transport.ISODateTime `json:"resolved_at,omitempty"`
	CreatedAt  transport.ISODateTime  `json:"created_at"`
}

// Chargeback is a card chargeback record.
type Chargeback struct {
	ID          string                `json:"id"`
	FraudCaseID string                `json:"fraud_case_id,omitempty"`
	Amount      transport.Money       `json:"amount"`
	Status      string                `json:"status"`
	CreatedAt   transport.ISODateTime `json:"created_at"`
}
