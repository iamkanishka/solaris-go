package fraud

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles card fraud cases and chargebacks.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// Get retrieves a specific fraud case.
func (s *Service) Get(ctx context.Context, fraudCaseID string) (*Case, error) {
	var out Case
	return &out, s.http.Get(ctx, "/v1/fraud_cases/"+fraudCaseID, &out, nil)
}

// ListByCard lists all fraud cases for a card.
func (s *Service) ListByCard(_ context.Context, cardID string, params transport.ListParams) *pagination.PageIter[Case] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Case], error) {
		q := params.ToQuery()
		q["card_id"] = cardID
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Case]
		return &page, s.http.ListPage(ctx, "/v1/fraud_cases", q, &page)
	})
}

// ConfirmFraud confirms that a fraud case represents genuine fraud.
func (s *Service) ConfirmFraud(ctx context.Context, fraudCaseID string, params map[string]interface{}) (*Case, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Case
	return &out, s.http.Post(ctx, "/v1/fraud_cases/"+fraudCaseID+"/confirm", params, &out, nil)
}

// DeclineFraud declines a fraud case — the customer confirms the transaction was legitimate.
func (s *Service) DeclineFraud(ctx context.Context, fraudCaseID string, params map[string]interface{}) (*Case, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out Case
	return &out, s.http.Post(ctx, "/v1/fraud_cases/"+fraudCaseID+"/decline", params, &out, nil)
}

// GetChargeback retrieves a chargeback record.
func (s *Service) GetChargeback(ctx context.Context, chargebackID string) (*Chargeback, error) {
	var out Chargeback
	return &out, s.http.Get(ctx, "/v1/chargebacks/"+chargebackID, &out, nil)
}

// ListChargebacks lists chargebacks, optionally filtered by card or account.
func (s *Service) ListChargebacks(_ context.Context, filter map[string]string, params transport.ListParams) *pagination.PageIter[Chargeback] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Chargeback], error) {
		q := params.ToQuery()
		for k, v := range filter {
			if v != "" {
				q[k] = v
			}
		}
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Chargeback]
		return &page, s.http.ListPage(ctx, "/v1/chargebacks", q, &page)
	})
}

// UploadChargebackEvidence attaches supporting evidence to a chargeback.
func (s *Service) UploadChargebackEvidence(ctx context.Context, chargebackID string, data []byte, filename string) (*Chargeback, error) {
	if filename == "" {
		filename = "evidence.pdf"
	}
	var out Chargeback
	return &out, s.http.Upload(ctx,
		fmt.Sprintf("/v1/chargebacks/%s/evidence", chargebackID),
		nil, "file", filename, "application/pdf", data, &out)
}

// SandboxCreateFraudCase creates a test fraud case. Sandbox only.
func (s *Service) SandboxCreateFraudCase(ctx context.Context, cardID string, amount transport.AmountCents, currency transport.Currency) (*Case, error) {
	var out Case
	return &out, s.http.Post(ctx, "/v1/fraud_cases/test",
		map[string]interface{}{"card_id": cardID, "amount": amount, "currency": currency}, &out, nil)
}
