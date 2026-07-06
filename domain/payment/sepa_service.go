package payment

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// SEPAService handles SEPA Credit Transfers (standard + instant) and Direct Debits.
type SEPAService struct {
	http *transport.HTTPClient
}

// NewSEPAService creates a SEPAService backed by the given HTTP client.
func NewSEPAService(hc *transport.HTTPClient) *SEPAService { return &SEPAService{http: hc} }

// CreatePersonCreditTransfer creates a SEPA Credit Transfer for a person's account.
func (s *SEPAService) CreatePersonCreditTransfer(ctx context.Context, personID, accountID string, params CreateCreditTransferParams) (*CreditTransfer, error) {
	var out CreditTransfer
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/transactions/sepa_credit_transfer", personID, accountID),
		params, &out, nil)
}

// ListPersonCreditTransfers lists SEPA credit transfers for a person's account.
func (s *SEPAService) ListPersonCreditTransfers(_ context.Context, personID, accountID string, params transport.ListParams) *pagination.PageIter[CreditTransfer] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[CreditTransfer], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[CreditTransfer]
		return &page, s.http.ListPage(ctx,
			fmt.Sprintf("/v1/persons/%s/accounts/%s/transactions/sepa_credit_transfer", personID, accountID),
			q, &page)
	})
}

// CreateBusinessCreditTransfer creates a SEPA Credit Transfer for a business account.
func (s *SEPAService) CreateBusinessCreditTransfer(ctx context.Context, businessID, accountID string, params CreateCreditTransferParams) (*CreditTransfer, error) {
	var out CreditTransfer
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/transactions/sepa_credit_transfer", businessID, accountID),
		params, &out, nil)
}

// CheckInstantReachability checks whether a recipient bank supports Instant SEPA.
func (s *SEPAService) CheckInstantReachability(ctx context.Context, iban string) (*InstantReachability, error) {
	var out InstantReachability
	return &out, s.http.Get(ctx, "/v1/instant_sepa_credit_transfer_reachability", &out,
		&transport.RequestOptions{Query: map[string]string{"iban": iban}})
}

// CreateInstantPersonTransfer creates an Instant SEPA Credit Transfer for a person.
func (s *SEPAService) CreateInstantPersonTransfer(ctx context.Context, personID, accountID string, params CreateCreditTransferParams) (*CreditTransfer, error) {
	var out CreditTransfer
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/transactions/instant_sepa_credit_transfer", personID, accountID),
		params, &out, nil)
}

// CreateInstantBusinessTransfer creates an Instant SEPA Credit Transfer for a business.
func (s *SEPAService) CreateInstantBusinessTransfer(ctx context.Context, businessID, accountID string, params CreateCreditTransferParams) (*CreditTransfer, error) {
	var out CreditTransfer
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/transactions/instant_sepa_credit_transfer", businessID, accountID),
		params, &out, nil)
}

// CreatePersonMandate creates a SEPA Direct Debit mandate for a person's account.
func (s *SEPAService) CreatePersonMandate(ctx context.Context, personID, accountID string, params CreateMandateParams) (*Mandate, error) {
	var out Mandate
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/mandates", personID, accountID),
		params, &out, nil)
}

// ListPersonMandates lists mandates for a person's account.
func (s *SEPAService) ListPersonMandates(ctx context.Context, personID, accountID string) ([]Mandate, error) {
	var out []Mandate
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/mandates", personID, accountID), &out, nil)
	return out, err
}

// GetPersonMandate retrieves a specific mandate.
func (s *SEPAService) GetPersonMandate(ctx context.Context, personID, accountID, mandateID string) (*Mandate, error) {
	var out Mandate
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/mandates/%s", personID, accountID, mandateID), &out, nil)
}

// SignPersonMandate signs a mandate, activating it for SDD use.
func (s *SEPAService) SignPersonMandate(ctx context.Context, personID, accountID, mandateID string) (*Mandate, error) {
	var out Mandate
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/mandates/%s/sign", personID, accountID, mandateID),
		map[string]string{}, &out, nil)
}

// CreatePersonDirectDebit creates a SEPA Direct Debit from a person's account.
func (s *SEPAService) CreatePersonDirectDebit(ctx context.Context, personID, accountID string, params CreateDirectDebitParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/transactions/sepa_direct_debit", personID, accountID),
		params, &out, nil)
	return out, err
}

// CreateBusinessMandate creates a SEPA Direct Debit mandate for a business account.
func (s *SEPAService) CreateBusinessMandate(ctx context.Context, businessID, accountID string, params CreateMandateParams) (*Mandate, error) {
	var out Mandate
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/mandates", businessID, accountID),
		params, &out, nil)
}

// ListBusinessMandates lists mandates for a business account.
func (s *SEPAService) ListBusinessMandates(ctx context.Context, businessID, accountID string) ([]Mandate, error) {
	var out []Mandate
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/mandates", businessID, accountID), &out, nil)
	return out, err
}

// CreateBusinessDirectDebit creates a SEPA Direct Debit from a business account.
func (s *SEPAService) CreateBusinessDirectDebit(ctx context.Context, businessID, accountID string, params CreateDirectDebitParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/transactions/sepa_direct_debit", businessID, accountID),
		params, &out, nil)
	return out, err
}
