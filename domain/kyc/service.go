package kyc

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
)

// Service handles KYC identification, signings, and screener hits.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// CreatePersonIdentification creates a KYC session for a person.
func (s *Service) CreatePersonIdentification(ctx context.Context, personID string, params CreateParams) (*Identification, error) {
	var out Identification
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/identifications", params, &out, nil)
}

// ListPersonIdentifications lists all identification sessions for a person.
func (s *Service) ListPersonIdentifications(ctx context.Context, personID string) ([]Identification, error) {
	var out []Identification
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/identifications", &out, nil)
	return out, err
}

// GetPersonIdentification retrieves a specific identification session.
func (s *Service) GetPersonIdentification(ctx context.Context, personID, identificationID string) (*Identification, error) {
	var out Identification
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/identifications/%s", personID, identificationID), &out, nil)
}

// CreatePersonSigning initiates a document signing session for a person.
func (s *Service) CreatePersonSigning(ctx context.Context, personID string, params map[string]string) (*Signing, error) {
	var out Signing
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/signings", params, &out, nil)
}

// ListPersonSignings lists all signings for a person.
func (s *Service) ListPersonSignings(ctx context.Context, personID string) ([]Signing, error) {
	var out []Signing
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/signings", &out, nil)
	return out, err
}

// GetPersonSigning retrieves a specific signing.
func (s *Service) GetPersonSigning(ctx context.Context, personID, signingID string) (*Signing, error) {
	var out Signing
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/signings/%s", personID, signingID), &out, nil)
}

// CreateBusinessIdentification creates a KYC session for a business.
func (s *Service) CreateBusinessIdentification(ctx context.Context, businessID string, params CreateParams) (*Identification, error) {
	var out Identification
	return &out, s.http.Post(ctx, "/v1/businesses/"+businessID+"/identifications", params, &out, nil)
}

// ListBusinessIdentifications lists all identification sessions for a business.
func (s *Service) ListBusinessIdentifications(ctx context.Context, businessID string) ([]Identification, error) {
	var out []Identification
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/identifications", &out, nil)
	return out, err
}

// GetBusinessIdentification retrieves a specific business identification session.
func (s *Service) GetBusinessIdentification(ctx context.Context, businessID, identificationID string) (*Identification, error) {
	var out Identification
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/identifications/%s", businessID, identificationID), &out, nil)
}

// ListScreenerHits lists AML/sanctions screener hits for a business.
func (s *Service) ListScreenerHits(ctx context.Context, businessID string) ([]ScreenerHit, error) {
	var out []ScreenerHit
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/screener_hits", &out, nil)
	return out, err
}

// GetScreenerHit retrieves a specific screener hit.
func (s *Service) GetScreenerHit(ctx context.Context, businessID, hitID string) (*ScreenerHit, error) {
	var out ScreenerHit
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/screener_hits/%s", businessID, hitID), &out, nil)
}

// ResolveScreenerHit acknowledges/resolves a screener hit.
func (s *Service) ResolveScreenerHit(ctx context.Context, businessID, hitID string, params map[string]interface{}) (*ScreenerHit, error) {
	var out ScreenerHit
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/businesses/%s/screener_hits/%s", businessID, hitID), params, &out, nil)
}

// SandboxIdentifyWithRobot runs IDnow robot identification. Sandbox only.
func (s *Service) SandboxIdentifyWithRobot(ctx context.Context, robotName string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/idnow/identify_with_robot", &out,
		&transport.RequestOptions{Query: map[string]string{"robot": robotName}})
	return out, err
}

// SandboxSignWithRobot runs IDnow robot signing. Sandbox only.
func (s *Service) SandboxSignWithRobot(ctx context.Context, robotName string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/idnow/sign_with_robot", &out,
		&transport.RequestOptions{Query: map[string]string{"robot": robotName}})
	return out, err
}
