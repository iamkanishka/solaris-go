// Package sandbox exposes Solaris sandbox simulation helpers.
// All methods in this package are ONLY available in the Sandbox environment.
package sandbox

import (
	"context"

	"github.com/iamkanishka/solaris-go/domain/account"
	"github.com/iamkanishka/solaris-go/domain/kyc"
	"github.com/iamkanishka/solaris-go/domain/lending"
	"github.com/iamkanishka/solaris-go/internal/transport"
)

// Service exposes Solaris sandbox simulation helpers.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// SimulateBookingParams configures a simulated incoming booking.
type SimulateBookingParams struct {
	AccountID  string                `json:"account_id"`
	Amount     transport.AmountCents `json:"amount"`
	Currency   transport.Currency    `json:"currency"`
	SenderName string                `json:"sender_name,omitempty"`
	SenderIBAN transport.IBAN        `json:"sender_iban,omitempty"`
	Reference  string                `json:"reference,omitempty"`
	EndToEndID string                `json:"end_to_end_id,omitempty"`
}

// SimulateIncomingBooking simulates an incoming SEPA credit transfer. Triggers BOOKING webhook.
func (s *Service) SimulateIncomingBooking(ctx context.Context, params SimulateBookingParams) (*account.Booking, error) {
	var out account.Booking
	return &out, s.http.Post(ctx, "/v1/transactions/sepa_credit_transfers/simulate", params, &out, nil)
}

// SimulateInstantSCTReachability sets whether an IBAN is reachable for Instant SCT.
func (s *Service) SimulateInstantSCTReachability(ctx context.Context, iban transport.IBAN, reachable bool) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/instant_sepa_credit_transfer_reachability/simulate",
		map[string]interface{}{"iban": iban, "reachable": reachable}, &out, nil)
	return out, err
}

// SimulateDirectDebitReturn simulates a returned/rejected direct debit.
func (s *Service) SimulateDirectDebitReturn(ctx context.Context, transactionID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		"/v1/transactions/sepa_direct_debits/"+transactionID+"/simulate_return",
		map[string]string{}, &out, nil)
	return out, err
}

// SimulateIdentificationStatus sets the status of a KYC identification. Sandbox only.
func (s *Service) SimulateIdentificationStatus(ctx context.Context, identificationID string, status kyc.Status) (*kyc.Identification, error) {
	var out kyc.Identification
	return &out, s.http.Patch(ctx, "/v1/identifications/"+identificationID+"/callback",
		map[string]kyc.Status{"status": status}, &out, nil)
}

// SimulateOverdraftInterestAccrual forces an interest accrual calculation.
func (s *Service) SimulateOverdraftInterestAccrual(ctx context.Context, accountID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		"/v1/accounts/"+accountID+"/overdraft/simulate_interest_accrual",
		map[string]string{}, &out, nil)
	return out, err
}

// SimulateInterestCompounding triggers a savings interest compounding calculation.
func (s *Service) SimulateInterestCompounding(ctx context.Context, accountID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		"/v1/accounts/"+accountID+"/simulate_interest_compounding",
		map[string]string{}, &out, nil)
	return out, err
}

// SimulateAccountSnapshotCompleted marks an account snapshot session as completed.
func (s *Service) SimulateAccountSnapshotCompleted(ctx context.Context, snapshotID string) (*lending.AccountSnapshot, error) {
	var out lending.AccountSnapshot
	return &out, s.http.Post(ctx, "/v1/account_snapshots/"+snapshotID+"/simulate_complete",
		map[string]string{}, &out, nil)
}

// SimulateLoanRepayment simulates a manual loan repayment.
func (s *Service) SimulateLoanRepayment(ctx context.Context, loanID string, amount transport.AmountCents, currency transport.Currency) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/loans/"+loanID+"/simulate_repayment",
		map[string]interface{}{"amount": amount, "currency": currency}, &out, nil)
	return out, err
}

// GetSandboxCardPIN retrieves the PIN for a sandbox card. Sandbox only.
func (s *Service) GetSandboxCardPIN(ctx context.Context, cardID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/v1/cards/"+cardID+"/sandbox_pin", &out, nil)
	return out, err
}
