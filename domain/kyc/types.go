// Package kyc defines KYC identification, signing, and AML screener types.
package kyc

import "github.com/iamkanishka/solaris-go/internal/transport"

// Method is the KYC flow used for a given identification session.
type Method string

// Identification method constants.
const (
	MethodIDNow      Method = "idnow"
	MethodBankIdent  Method = "bank_ident"
	MethodFourthline Method = "fourthline"
	MethodAutoIdent  Method = "auto_ident"
)

// Status represents the KYC session state.
type Status string

// Identification status constants.
const (
	StatusPending           Status = "pending"
	StatusPendingSuccessful Status = "pending_successful"
	StatusPendingFailed     Status = "pending_failed"
	StatusSuccessful        Status = "successful"
	StatusFailed            Status = "failed"
	StatusExpired           Status = "expired"
	StatusCreated           Status = "created"
)

// Identification is a KYC identification session.
type Identification struct {
	ID          string                 `json:"id"`
	Status      Status                 `json:"status"`
	Method      Method                 `json:"method"`
	URL         string                 `json:"url,omitempty"`
	CompletedAt *transport.ISODateTime `json:"completed_at,omitempty"`
	CreatedAt   transport.ISODateTime  `json:"created_at"`
}

// CreateParams creates a new KYC identification session.
type CreateParams struct {
	Method      Method `json:"method"`
	Language    string `json:"language,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
}

// Signing represents a document signing session.
type Signing struct {
	ID         string                `json:"id"`
	Status     string                `json:"status"`
	URL        string                `json:"url,omitempty"`
	DocumentID string                `json:"document_id,omitempty"`
	CreatedAt  transport.ISODateTime `json:"created_at"`
}

// ScreenerHit is an AML/sanctions hit from Solaris's screening service.
type ScreenerHit struct {
	ID        string                `json:"id"`
	Status    string                `json:"status"`
	HitType   string                `json:"hit_type"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}
