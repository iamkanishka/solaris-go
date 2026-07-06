package card

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles card issuance, lifecycle, 3DS, tokenization, and credit cards.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// CreatePersonCard issues a new card for a person's account.
func (s *Service) CreatePersonCard(ctx context.Context, personID, accountID string, params CreateParams) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/cards", personID, accountID), params, &out, nil)
}

// ListPersonCards lists all cards for a person's account.
func (s *Service) ListPersonCards(_ context.Context, personID, accountID string, params transport.ListParams) *pagination.PageIter[Card] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Card], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Card]
		return &page, s.http.ListPage(ctx,
			fmt.Sprintf("/v1/persons/%s/accounts/%s/cards", personID, accountID), q, &page)
	})
}

// GetPersonCard retrieves a specific card for a person.
func (s *Service) GetPersonCard(ctx context.Context, personID, accountID, cardID string) (*Card, error) {
	var out Card
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/cards/%s", personID, accountID, cardID), &out, nil)
}

// CreateBusinessCard issues a card for a business account.
func (s *Service) CreateBusinessCard(ctx context.Context, businessID, accountID string, params CreateParams) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/cards", businessID, accountID), params, &out, nil)
}

// Activate activates a card.
func (s *Service) Activate(ctx context.Context, cardID string) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/activate", map[string]string{}, &out, nil)
}

// Block temporarily blocks a card.
func (s *Service) Block(ctx context.Context, cardID string, params map[string]interface{}) (*Card, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/block", params, &out, nil)
}

// Unblock unblocks a previously blocked card.
func (s *Service) Unblock(ctx context.Context, cardID string) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/unblock", map[string]string{}, &out, nil)
}

// ReportLost reports a card as lost.
func (s *Service) ReportLost(ctx context.Context, cardID string, params map[string]interface{}) (*Card, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/report_lost", params, &out, nil)
}

// ReportStolen reports a card as stolen.
func (s *Service) ReportStolen(ctx context.Context, cardID string, params map[string]interface{}) (*Card, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/report_stolen", params, &out, nil)
}

// Close permanently closes a card.
func (s *Service) Close(ctx context.Context, cardID string) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/close", map[string]string{}, &out, nil)
}

// Update updates card attributes.
func (s *Service) Update(ctx context.Context, cardID string, params map[string]interface{}) (*Card, error) {
	var out Card
	return &out, s.http.Patch(ctx, "/v1/cards/"+cardID, params, &out, nil)
}

// ChangePin changes the PIN of a card.
func (s *Service) ChangePin(ctx context.Context, cardID, pin string) (*Card, error) {
	var out Card
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/change_pin",
		map[string]string{"pin": pin}, &out, nil)
}

// GetLimits retrieves spending limits for a card.
func (s *Service) GetLimits(ctx context.Context, cardID string) (*Limits, error) {
	var out Limits
	return &out, s.http.Get(ctx, "/v1/cards/"+cardID+"/limits", &out, nil)
}

// UpdateLimits updates spending limits for a card.
func (s *Service) UpdateLimits(ctx context.Context, cardID string, params Limits) (*Limits, error) {
	var out Limits
	return &out, s.http.Put(ctx, "/v1/cards/"+cardID+"/limits", params, &out, nil)
}

// GetAuthorization retrieves a pending 3DS challenge.
func (s *Service) GetAuthorization(ctx context.Context, authorizationID string) (*Authorization, error) {
	var out Authorization
	return &out, s.http.Get(ctx, "/v1/card_authorizations/"+authorizationID, &out, nil)
}

// AuthorizeChallenge approves a 3DS card authorization challenge.
func (s *Service) AuthorizeChallenge(ctx context.Context, authorizationID string, params map[string]interface{}) (*Authorization, error) {
	var out Authorization
	return &out, s.http.Post(ctx, "/v1/card_authorizations/"+authorizationID+"/authorize",
		params, &out, nil)
}

// DeclineChallenge declines a 3DS card authorization challenge.
func (s *Service) DeclineChallenge(ctx context.Context, authorizationID string, params map[string]interface{}) (*Authorization, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Authorization
	return &out, s.http.Post(ctx, "/v1/card_authorizations/"+authorizationID+"/decline",
		params, &out, nil)
}

// CreateToken initiates card tokenization for a digital wallet.
func (s *Service) CreateToken(ctx context.Context, cardID string, params CreateTokenParams) (*Token, error) {
	var out Token
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/tokens", params, &out, nil)
}

// ListTokens lists tokenization records for a card.
func (s *Service) ListTokens(ctx context.Context, cardID string) ([]Token, error) {
	var out []Token
	err := s.http.Get(ctx, "/v1/cards/"+cardID+"/tokens", &out, nil)
	return out, err
}

// GetToken retrieves a specific card token.
func (s *Service) GetToken(ctx context.Context, cardID, tokenID string) (*Token, error) {
	var out Token
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/cards/%s/tokens/%s", cardID, tokenID), &out, nil)
}

// SuspendToken suspends a card token.
func (s *Service) SuspendToken(ctx context.Context, cardID, tokenID string) (*Token, error) {
	var out Token
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/cards/%s/tokens/%s/suspend", cardID, tokenID),
		map[string]string{}, &out, nil)
}

// ResumeToken resumes a suspended card token.
func (s *Service) ResumeToken(ctx context.Context, cardID, tokenID string) (*Token, error) {
	var out Token
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/cards/%s/tokens/%s/resume", cardID, tokenID),
		map[string]string{}, &out, nil)
}

// DeleteToken revokes a card token.
func (s *Service) DeleteToken(ctx context.Context, cardID, tokenID string) error {
	return s.http.Delete(ctx, fmt.Sprintf("/v1/cards/%s/tokens/%s", cardID, tokenID), nil)
}

// CreateCreditCardApplication applies for a business credit card.
func (s *Service) CreateCreditCardApplication(ctx context.Context, businessID string, params map[string]interface{}) (*CreditCardApplication, error) {
	var out CreditCardApplication
	return &out, s.http.Post(ctx,
		"/v1/businesses/"+businessID+"/credit_card_applications", params, &out, nil)
}

// GetCreditCardApplication retrieves a credit card application.
func (s *Service) GetCreditCardApplication(ctx context.Context, businessID, applicationID string) (*CreditCardApplication, error) {
	var out CreditCardApplication
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/credit_card_applications/%s", businessID, applicationID), &out, nil)
}

// SandboxSimulateAuthorization simulates a card authorization. Sandbox only.
func (s *Service) SandboxSimulateAuthorization(ctx context.Context, cardID string, amount transport.AmountCents, currency transport.Currency) (*Authorization, error) {
	var out Authorization
	return &out, s.http.Post(ctx, "/v1/cards/"+cardID+"/test_authorization",
		map[string]interface{}{"amount": amount, "currency": currency}, &out, nil)
}

// SandboxSimulateSettlement simulates a card settlement. Sandbox only.
func (s *Service) SandboxSimulateSettlement(ctx context.Context, authorizationID string, params map[string]interface{}) (*Authorization, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Authorization
	return &out, s.http.Post(ctx,
		"/v1/card_authorizations/"+authorizationID+"/test_settlement", params, &out, nil)
}
