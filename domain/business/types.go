// Package business defines the Business aggregate and its value objects.
package business

import "github.com/iamkanishka/solaris-go/internal/transport"

// LegalForm classifies the legal structure of a business.
type LegalForm string

// Legal form constants.
const (
	LegalFormGmbH           LegalForm = "GMBH"
	LegalFormAG             LegalForm = "AG"
	LegalFormUG             LegalForm = "UG"
	LegalFormOHG            LegalForm = "OHG"
	LegalFormKG             LegalForm = "KG"
	LegalFormIndividual     LegalForm = "INDIVIDUAL"
	LegalFormSoleProprietor LegalForm = "SOLE_PROPRIETOR"
	LegalFormOther          LegalForm = "OTHER"
)

// Status represents the lifecycle state of a business record.
type Status string

// Business status constants.
const (
	StatusInactive Status = "INACTIVE"
	StatusActive   Status = "ACTIVE"
	StatusBlocked  Status = "BLOCKED"
	StatusClosed   Status = "CLOSED"
)

// RepresentationType describes how a legal representative may act.
type RepresentationType string

// Representation type constants.
const (
	RepresentationAlone                 RepresentationType = "ALONE"
	RepresentationJointly               RepresentationType = "JOINTLY"
	RepresentationSinglePowerOfAttorney RepresentationType = "SINGLE_POWER_OF_ATTORNEY"
)

// Business is a Solaris business (company) record.
type Business struct {
	ID                 string                `json:"id"`
	Name               string                `json:"name"`
	LegalForm          LegalForm             `json:"legal_form"`
	RegistrationNumber string                `json:"registration_number,omitempty"`
	RegistrationIssuer string                `json:"registration_issuer,omitempty"`
	Address            transport.Address     `json:"address"`
	Status             Status                `json:"status"`
	TaxCountry         transport.CountryCode `json:"tax_country,omitempty"`
	Website            string                `json:"website,omitempty"`
	Industry           string                `json:"industry,omitempty"`
	CreatedAt          transport.ISODateTime `json:"created_at"`
	UpdatedAt          transport.ISODateTime `json:"updated_at"`
}

// CreateParams are the fields required to create a new business.
type CreateParams struct {
	Name               string                `json:"name"`
	LegalForm          LegalForm             `json:"legal_form"`
	RegistrationNumber string                `json:"registration_number,omitempty"`
	RegistrationIssuer string                `json:"registration_issuer,omitempty"`
	Address            transport.Address     `json:"address"`
	TaxCountry         transport.CountryCode `json:"tax_country"`
	Website            string                `json:"website,omitempty"`
	Industry           string                `json:"industry,omitempty"`
}

// UpdateParams are the fields that may be patched on an existing business.
type UpdateParams struct {
	Name               *string                `json:"name,omitempty"`
	LegalForm          *LegalForm             `json:"legal_form,omitempty"`
	RegistrationNumber *string                `json:"registration_number,omitempty"`
	RegistrationIssuer *string                `json:"registration_issuer,omitempty"`
	Address            *transport.Address     `json:"address,omitempty"`
	TaxCountry         *transport.CountryCode `json:"tax_country,omitempty"`
	Website            *string                `json:"website,omitempty"`
	Industry           *string                `json:"industry,omitempty"`
}

// LegalRepresentative links a person to a business as a legal representative.
type LegalRepresentative struct {
	ID                 string             `json:"id"`
	PersonID           string             `json:"person_id"`
	RepresentationType RepresentationType `json:"representation_type"`
}

// CreateLegalRepresentativeParams creates a legal representative link.
type CreateLegalRepresentativeParams struct {
	PersonID           string             `json:"person_id"`
	RepresentationType RepresentationType `json:"representation_type"`
}

// BeneficialOwner links a person to a business as a beneficial owner.
type BeneficialOwner struct {
	ID                  string  `json:"id"`
	PersonID            string  `json:"person_id"`
	OwnershipPercentage float64 `json:"ownership_percentage,omitempty"`
	IsSilentPartner     *bool   `json:"is_silent_partner,omitempty"`
}

// CreateBeneficialOwnerParams creates a beneficial owner record.
type CreateBeneficialOwnerParams struct {
	PersonID            string  `json:"person_id"`
	OwnershipPercentage float64 `json:"ownership_percentage,omitempty"`
	IsSilentPartner     *bool   `json:"is_silent_partner,omitempty"`
}
