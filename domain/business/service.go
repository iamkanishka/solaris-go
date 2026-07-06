package business

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles all /v1/businesses API endpoints.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// Create creates a new business.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Business, error) {
	var out Business
	return &out, s.http.Post(ctx, "/v1/businesses", params, &out, nil)
}

// Get retrieves a business by ID.
func (s *Service) Get(ctx context.Context, businessID string) (*Business, error) {
	var out Business
	return &out, s.http.Get(ctx, "/v1/businesses/"+businessID, &out, nil)
}

// Update patches an existing business.
func (s *Service) Update(ctx context.Context, businessID string, params UpdateParams) (*Business, error) {
	var out Business
	return &out, s.http.Patch(ctx, "/v1/businesses/"+businessID, params, &out, nil)
}

// List returns a lazy page iterator over all businesses.
func (s *Service) List(_ context.Context, params transport.ListParams) *pagination.PageIter[Business] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Business], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Business]
		return &page, s.http.ListPage(ctx, "/v1/businesses", q, &page)
	})
}

// CreateAnnualTurnover records annual turnover for a business.
func (s *Service) CreateAnnualTurnover(ctx context.Context, businessID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/businesses/"+businessID+"/annual_turnover", params, &out, nil)
	return out, err
}

// SearchRegistration searches for a commercial registration by name and country.
func (s *Service) SearchRegistration(ctx context.Context, name, country, city string) (map[string]interface{}, error) {
	var out map[string]interface{}
	q := map[string]string{"name": name, "country": country}
	if city != "" {
		q["city"] = city
	}
	err := s.http.Get(ctx, "/v1/commercial_registrations/search_by_name", &out,
		&transport.RequestOptions{Query: q})
	return out, err
}

// CreateTaxIdentification creates a tax identification for a business.
func (s *Service) CreateTaxIdentification(ctx context.Context, businessID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/businesses/"+businessID+"/tax_identifications", params, &out, nil)
	return out, err
}

// ListTaxIdentifications lists all tax identifications for a business.
func (s *Service) ListTaxIdentifications(ctx context.Context, businessID string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/tax_identifications", &out, nil)
	return out, err
}

// CreateLegalRepresentative creates a legal representative for a business.
func (s *Service) CreateLegalRepresentative(ctx context.Context, businessID string, params CreateLegalRepresentativeParams) (*LegalRepresentative, error) {
	var out LegalRepresentative
	return &out, s.http.Post(ctx, "/v1/businesses/"+businessID+"/legal_representatives", params, &out, nil)
}

// ListLegalRepresentatives lists all legal representatives for a business.
func (s *Service) ListLegalRepresentatives(ctx context.Context, businessID string) ([]LegalRepresentative, error) {
	var out []LegalRepresentative
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/legal_representatives", &out, nil)
	return out, err
}

// UpdateLegalRepresentative updates a legal representative.
func (s *Service) UpdateLegalRepresentative(ctx context.Context, businessID, repID string, params CreateLegalRepresentativeParams) (*LegalRepresentative, error) {
	var out LegalRepresentative
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/businesses/%s/legal_representatives/%s", businessID, repID), params, &out, nil)
}

// DeleteLegalRepresentative removes a legal representative.
func (s *Service) DeleteLegalRepresentative(ctx context.Context, businessID, repID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/businesses/%s/legal_representatives/%s", businessID, repID), nil)
}

// CreateBeneficialOwner creates a beneficial owner record.
func (s *Service) CreateBeneficialOwner(ctx context.Context, businessID string, params CreateBeneficialOwnerParams) (*BeneficialOwner, error) {
	var out BeneficialOwner
	return &out, s.http.Post(ctx, "/v1/businesses/"+businessID+"/beneficial_owners", params, &out, nil)
}

// ListBeneficialOwners lists all beneficial owners for a business.
func (s *Service) ListBeneficialOwners(ctx context.Context, businessID string) ([]BeneficialOwner, error) {
	var out []BeneficialOwner
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/beneficial_owners", &out, nil)
	return out, err
}

// UpdateBeneficialOwner updates a beneficial owner.
func (s *Service) UpdateBeneficialOwner(ctx context.Context, businessID, ownerID string, params CreateBeneficialOwnerParams) (*BeneficialOwner, error) {
	var out BeneficialOwner
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/businesses/%s/beneficial_owners/%s", businessID, ownerID), params, &out, nil)
}

// AddAuthorizedPerson adds an authorized person to a business.
func (s *Service) AddAuthorizedPerson(ctx context.Context, businessID, personID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/businesses/"+businessID+"/authorized_persons",
		map[string]string{"person_id": personID}, &out, nil)
	return out, err
}

// ListAuthorizedPersons lists authorized persons on a business account.
func (s *Service) ListAuthorizedPersons(ctx context.Context, businessID string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/authorized_persons", &out, nil)
	return out, err
}

// RemoveAuthorizedPerson removes an authorized person.
func (s *Service) RemoveAuthorizedPerson(ctx context.Context, businessID, personID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/businesses/%s/authorized_persons/%s", businessID, personID), nil)
}

// AddSignee adds a person as a signee for a business.
func (s *Service) AddSignee(ctx context.Context, businessID, personID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/businesses/"+businessID+"/signees",
		map[string]string{"person_id": personID}, &out, nil)
	return out, err
}

// ListSignees lists all signees for a business.
func (s *Service) ListSignees(ctx context.Context, businessID string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/signees", &out, nil)
	return out, err
}

// RemoveSignee removes a signee.
func (s *Service) RemoveSignee(ctx context.Context, businessID, personID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/businesses/%s/signees/%s", businessID, personID), nil)
}
