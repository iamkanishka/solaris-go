// Package transport contains shared API primitives: value types, errors,
// the HTTP client, and configuration. It is internal to the solaris-go module.
package transport

// ── Primitive aliases ─────────────────────────────────────────────────────────

// ISODate is an ISO 8601 date string, e.g. "1990-01-15".
type ISODate = string

// ISODateTime is an ISO 8601 datetime string, e.g. "2024-01-15T12:00:00Z".
type ISODateTime = string

// CountryCode is an ISO 3166-1 alpha-2 country code, e.g. "DE".
type CountryCode = string

// Currency is an ISO 4217 currency code, e.g. "EUR".
type Currency = string

// E164Phone is an E.164-formatted phone number, e.g. "+491701234567".
type E164Phone = string

// IBAN is an International Bank Account Number.
type IBAN = string

// BIC is a Bank Identifier Code / SWIFT code.
type BIC = string

// AmountCents is a monetary amount expressed in minor units (cents).
type AmountCents = int64

// ── Shared value objects ──────────────────────────────────────────────────────

// Money represents a monetary amount with its currency and unit.
type Money struct {
	Amount   AmountCents `json:"amount"`
	Currency Currency    `json:"currency"`
	Unit     string      `json:"unit"` // always "cents"
}

// Address is a postal address.
type Address struct {
	Line1      string      `json:"line_1"`
	Line2      string      `json:"line_2,omitempty"`
	PostalCode string      `json:"postal_code"`
	City       string      `json:"city"`
	Country    CountryCode `json:"country"`
	State      string      `json:"state,omitempty"`
}

// ── Pagination params ─────────────────────────────────────────────────────────

// ListParams holds optional pagination query parameters for list endpoints.
type ListParams struct {
	Page    *int    `json:"-"`
	PerPage *int    `json:"-"`
	After   *string `json:"-"`
	Before  *string `json:"-"`
}

// ToQuery converts ListParams into a string map for use as URL query params.
func (p ListParams) ToQuery() map[string]string {
	q := make(map[string]string, 4)
	if p.Page != nil {
		q["page"] = Itoa(*p.Page)
	}
	if p.PerPage != nil {
		q["per_page"] = Itoa(*p.PerPage)
	}
	if p.After != nil {
		q["after"] = *p.After
	}
	if p.Before != nil {
		q["before"] = *p.Before
	}
	return q
}

// RequestOptions are per-call overrides supplied to HTTP methods.
type RequestOptions struct {
	// Query parameters merged into the request URL.
	Query map[string]string
	// IdempotencyKey overrides the auto-generated idempotency key.
	IdempotencyKey string
	// APIVersion sets the Solaris-Version header for this request only.
	APIVersion string
}
