package payment

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// TransactionsService handles cash ops, top-ups, remittances, and transfer requests.
type TransactionsService struct {
	http *transport.HTTPClient
}

// NewTransactionsService creates a TransactionsService backed by the given HTTP client.
func NewTransactionsService(hc *transport.HTTPClient) *TransactionsService {
	return &TransactionsService{http: hc}
}

// CreateCashOperation creates a Viacash barcode operation for an account.
func (s *TransactionsService) CreateCashOperation(ctx context.Context, accountID string, params CreateCashOperationParams) (*CashOperation, error) {
	var out CashOperation
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/cash_operations", params, &out, nil)
}

// GetCashOperation retrieves a specific cash operation.
func (s *TransactionsService) GetCashOperation(ctx context.Context, accountID, operationID string) (*CashOperation, error) {
	var out CashOperation
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/accounts/%s/cash_operations/%s", accountID, operationID), &out, nil)
}

// ListCashOperations lists cash operations for an account.
func (s *TransactionsService) ListCashOperations(_ context.Context, accountID string, params transport.ListParams) *pagination.PageIter[CashOperation] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[CashOperation], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[CashOperation]
		return &page, s.http.ListPage(ctx, "/v1/accounts/"+accountID+"/cash_operations", q, &page)
	})
}

// CancelCashOperation cancels a cash operation.
func (s *TransactionsService) CancelCashOperation(ctx context.Context, accountID, operationID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/accounts/%s/cash_operations/%s", accountID, operationID), nil)
}

// SandboxSetCashOperationStatus manually sets a cash operation status. Sandbox only.
func (s *TransactionsService) SandboxSetCashOperationStatus(ctx context.Context, accountID, operationID string, status CashOperationStatus) (*CashOperation, error) {
	var out CashOperation
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/accounts/%s/cash_operations/%s", accountID, operationID),
		map[string]CashOperationStatus{"status": status}, &out, nil)
}

// CreateInstantTopUp creates an instant top-up via card acquirer.
func (s *TransactionsService) CreateInstantTopUp(ctx context.Context, accountID string, params CreateInstantTopUpParams) (*InstantTopUp, error) {
	var out InstantTopUp
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/instant_top_ups", params, &out, nil)
}

// ListInstantTopUps lists instant top-ups for an account.
func (s *TransactionsService) ListInstantTopUps(_ context.Context, accountID string, params transport.ListParams) *pagination.PageIter[InstantTopUp] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[InstantTopUp], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[InstantTopUp]
		return &page, s.http.ListPage(ctx, "/v1/accounts/"+accountID+"/instant_top_ups", q, &page)
	})
}

// GetInstantTopUp retrieves a specific instant top-up.
func (s *TransactionsService) GetInstantTopUp(ctx context.Context, accountID, topUpID string) (*InstantTopUp, error) {
	var out InstantTopUp
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/accounts/%s/instant_top_ups/%s", accountID, topUpID), &out, nil)
}

// CancelInstantTopUp cancels an instant top-up.
func (s *TransactionsService) CancelInstantTopUp(ctx context.Context, accountID, topUpID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/accounts/%s/instant_top_ups/%s", accountID, topUpID), nil)
}

// CreateIntraCustomerTransfer transfers funds between a customer's own accounts.
func (s *TransactionsService) CreateIntraCustomerTransfer(ctx context.Context, params CreateIntraCustomerTransferParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/intra_customer_transfers", params, &out, nil)
	return out, err
}

// CreatePartnerRemittance creates a partner remittance.
func (s *TransactionsService) CreatePartnerRemittance(ctx context.Context, params CreatePartnerRemittanceParams) (*PartnerRemittance, error) {
	var out PartnerRemittance
	return &out, s.http.Post(ctx, "/v1/partner_remittances", params, &out, nil)
}

// GetPartnerRemittance retrieves a partner remittance.
func (s *TransactionsService) GetPartnerRemittance(ctx context.Context, remittanceID string) (*PartnerRemittance, error) {
	var out PartnerRemittance
	return &out, s.http.Get(ctx, "/v1/partner_remittances/"+remittanceID, &out, nil)
}

// ListPartnerRemittances lists all partner remittances.
func (s *TransactionsService) ListPartnerRemittances(_ context.Context, params transport.ListParams) *pagination.PageIter[PartnerRemittance] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[PartnerRemittance], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[PartnerRemittance]
		return &page, s.http.ListPage(ctx, "/v1/partner_remittances", q, &page)
	})
}

// RefundPartnerRemittance refunds a completed partner remittance.
func (s *TransactionsService) RefundPartnerRemittance(ctx context.Context, remittanceID string) (*PartnerRemittance, error) {
	var out PartnerRemittance
	return &out, s.http.Post(ctx, "/v1/partner_remittances/"+remittanceID+"/refund",
		map[string]string{}, &out, nil)
}

// CreatePersonReferencePayout initiates a payout to a person's reference account.
func (s *TransactionsService) CreatePersonReferencePayout(ctx context.Context, personID, accountID string, params CreateReferencePayoutParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/transactions/reference_account_payout", personID, accountID),
		params, &out, nil)
	return out, err
}

// CreateBusinessReferencePayout initiates a payout to a business's reference account.
func (s *TransactionsService) CreateBusinessReferencePayout(ctx context.Context, businessID, accountID string, params CreateReferencePayoutParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/transactions/reference_account_payout", businessID, accountID),
		params, &out, nil)
	return out, err
}

// CreateTransferRequest creates a reservation and transfer request atomically.
func (s *TransactionsService) CreateTransferRequest(ctx context.Context, params CreateTransferRequestParams) (*TransferRequest, error) {
	var out TransferRequest
	return &out, s.http.Post(ctx, "/v1/transfer_requests", params, &out, nil)
}

// ExecuteTransferRequest executes a transfer request (can be partial).
func (s *TransactionsService) ExecuteTransferRequest(ctx context.Context, requestID string, params map[string]interface{}) (*TransferRequest, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out TransferRequest
	return &out, s.http.Post(ctx, "/v1/transfer_requests/"+requestID+"/execute", params, &out, nil)
}

// ResolveTransferRequest releases the reservation of a transfer request.
func (s *TransactionsService) ResolveTransferRequest(ctx context.Context, requestID string) (*TransferRequest, error) {
	var out TransferRequest
	return &out, s.http.Post(ctx, "/v1/transfer_requests/"+requestID+"/resolve",
		map[string]string{}, &out, nil)
}

// PrepaidTopUp tops up a prepaid card from a pooling account.
func (s *TransactionsService) PrepaidTopUp(ctx context.Context, accountID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/accounts/"+accountID+"/transactions/prepaid_top_up",
		params, &out, nil)
	return out, err
}

// PrepaidPayOut pays out from a prepaid card.
func (s *TransactionsService) PrepaidPayOut(ctx context.Context, accountID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/accounts/"+accountID+"/transactions/prepaid_pay_out",
		params, &out, nil)
	return out, err
}
