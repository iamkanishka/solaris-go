// Package person defines the Person aggregate and its value objects.
package person

import "github.com/iamkanishka/solaris-go/internal/transport"

// Salutation represents a personal title.
type Salutation string

// Salutation constants.
const (
	SalutationMr      Salutation = "MR"
	SalutationMs      Salutation = "MS"
	SalutationDiverse Salutation = "DIVERSE"
	SalutationUnknown Salutation = "UNKNOWN"
)

// Status represents the lifecycle state of a person record.
type Status string

// Person status constants.
const (
	StatusInactive Status = "INACTIVE"
	StatusActive   Status = "ACTIVE"
	StatusBlocked  Status = "BLOCKED"
	StatusDeceased Status = "DECEASED"
	StatusClosed   Status = "CLOSED"
)

// DocumentType classifies an uploaded document.
type DocumentType string

// Document type constants.
const (
	DocumentTypeBankStatement       DocumentType = "BANK_STATEMENT"
	DocumentTypeTaxCertificate      DocumentType = "TAX_CERTIFICATE"
	DocumentTypePassport            DocumentType = "PASSPORT"
	DocumentTypeNationalIDCard      DocumentType = "NATIONAL_ID_CARD"
	DocumentTypeDriversLicense      DocumentType = "DRIVERS_LICENSE"
	DocumentTypeArticlesAssociation DocumentType = "ARTICLES_OF_ASSOCIATION"
	DocumentTypeFinancialStatement  DocumentType = "FINANCIAL_STATEMENT"
	DocumentTypeOther               DocumentType = "OTHER"
)

// Person is a Solaris consumer record.
type Person struct {
	ID                          string                 `json:"id"`
	FirstName                   string                 `json:"first_name"`
	LastName                    string                 `json:"last_name"`
	Email                       string                 `json:"email"`
	BirthDate                   transport.ISODate      `json:"birth_date"`
	Nationality                 transport.CountryCode  `json:"nationality"`
	Salutation                  *Salutation            `json:"salutation,omitempty"`
	Address                     *transport.Address     `json:"address,omitempty"`
	MobileNumber                *transport.E164Phone   `json:"mobile_number,omitempty"`
	Status                      Status                 `json:"status"`
	FatcaRelevant               *bool                  `json:"fatca_relevant,omitempty"`
	FatcaCrsConfirmedAt         *transport.ISODateTime `json:"fatca_crs_confirmed_at,omitempty"`
	ExpectedMonthlyRevenueCents *transport.AmountCents `json:"expected_monthly_revenue_cents,omitempty"`
	BusinessPurpose             string                 `json:"business_purpose,omitempty"`
	Industry                    string                 `json:"industry,omitempty"`
	TaxCountry                  transport.CountryCode  `json:"tax_country,omitempty"`
	BirthCity                   string                 `json:"birth_city,omitempty"`
	BirthCountry                transport.CountryCode  `json:"birth_country,omitempty"`
	CreatedAt                   transport.ISODateTime  `json:"created_at"`
	UpdatedAt                   transport.ISODateTime  `json:"updated_at"`
}

// CreateParams are the fields required to create a new person.
type CreateParams struct {
	FirstName                   string                 `json:"first_name"`
	LastName                    string                 `json:"last_name"`
	Email                       string                 `json:"email"`
	BirthDate                   transport.ISODate      `json:"birth_date"`
	Nationality                 transport.CountryCode  `json:"nationality"`
	Salutation                  *Salutation            `json:"salutation,omitempty"`
	Address                     *transport.Address     `json:"address,omitempty"`
	MobileNumber                *transport.E164Phone   `json:"mobile_number,omitempty"`
	FatcaRelevant               *bool                  `json:"fatca_relevant,omitempty"`
	FatcaCrsConfirmedAt         *transport.ISODateTime `json:"fatca_crs_confirmed_at,omitempty"`
	ExpectedMonthlyRevenueCents *transport.AmountCents `json:"expected_monthly_revenue_cents,omitempty"`
	BusinessPurpose             string                 `json:"business_purpose,omitempty"`
	Industry                    string                 `json:"industry,omitempty"`
	TaxCountry                  transport.CountryCode  `json:"tax_country,omitempty"`
	BirthCity                   string                 `json:"birth_city,omitempty"`
	BirthCountry                transport.CountryCode  `json:"birth_country,omitempty"`
}

// UpdateParams are the fields that may be patched on an existing person.
type UpdateParams struct {
	FirstName                   *string                `json:"first_name,omitempty"`
	LastName                    *string                `json:"last_name,omitempty"`
	Email                       *string                `json:"email,omitempty"`
	BirthDate                   *transport.ISODate     `json:"birth_date,omitempty"`
	Nationality                 *transport.CountryCode `json:"nationality,omitempty"`
	Salutation                  *Salutation            `json:"salutation,omitempty"`
	Address                     *transport.Address     `json:"address,omitempty"`
	MobileNumber                *transport.E164Phone   `json:"mobile_number,omitempty"`
	FatcaRelevant               *bool                  `json:"fatca_relevant,omitempty"`
	ExpectedMonthlyRevenueCents *transport.AmountCents `json:"expected_monthly_revenue_cents,omitempty"`
	BusinessPurpose             *string                `json:"business_purpose,omitempty"`
	Industry                    *string                `json:"industry,omitempty"`
	TaxCountry                  *transport.CountryCode `json:"tax_country,omitempty"`
}

// MobileNumber represents a person's registered mobile phone number.
type MobileNumber struct {
	Number transport.E164Phone `json:"number"`
	Status string              `json:"status"`
}

// TaxIdentification holds a person's tax identifier in one country.
type TaxIdentification struct {
	ID             string                 `json:"id"`
	Country        transport.CountryCode  `json:"country"`
	Number         string                 `json:"number,omitempty"`
	Primary        bool                   `json:"primary"`
	ReasonNoNumber string                 `json:"reason_no_number,omitempty"`
	ValidUntil     *transport.ISODate     `json:"valid_until,omitempty"`
	DeletedAt      *transport.ISODateTime `json:"deleted_at,omitempty"`
}

// CreateTaxIdentificationParams creates a new tax identification record.
type CreateTaxIdentificationParams struct {
	Country        transport.CountryCode `json:"country"`
	Number         string                `json:"number,omitempty"`
	Primary        bool                  `json:"primary"`
	ReasonNoNumber string                `json:"reason_no_number,omitempty"`
	ValidUntil     *transport.ISODate    `json:"valid_until,omitempty"`
}

// Document is document metadata returned by the API.
type Document struct {
	ID                 string                 `json:"id"`
	DocumentType       DocumentType           `json:"document_type"`
	Name               string                 `json:"name"`
	ContentType        string                 `json:"content_type"`
	CustomerAccessible bool                   `json:"customer_accessible"`
	CreatedAt          transport.ISODateTime  `json:"created_at"`
	DeletedAt          *transport.ISODateTime `json:"deleted_at,omitempty"`
}

// UploadDocumentParams configures a document upload.
type UploadDocumentParams struct {
	Data               []byte
	Filename           string
	ContentType        string
	DocumentType       DocumentType
	CustomerAccessible bool
}

// UploadIDDocumentParams configures an identification document upload.
type UploadIDDocumentParams struct {
	Data         []byte
	Filename     string
	ContentType  string
	DocumentType DocumentType
	Side         string // "front" | "back"
}
