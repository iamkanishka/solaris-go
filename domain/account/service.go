package account

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles all account, booking, statement, and IBAN endpoints.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// List returns a lazy page iterator over all accounts.
func (s *Service) List(_ context.Context, params transport.ListParams) *pagination.PageIter[Account] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Account], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Account]
		return &page, s.http.ListPage(ctx, "/v1/accounts", q, &page)
	})
}

// Get retrieves a specific account by ID.
func (s *Service) Get(ctx context.Context, accountID string) (*Account, error) {
	var out Account
	return &out, s.http.Get(ctx, "/v1/accounts/"+accountID, &out, nil)
}

// GetBalance retrieves the booked and available balances for an account.
func (s *Service) GetBalance(ctx context.Context, accountID string) (*Balance, error) {
	var out Balance
	return &out, s.http.Get(ctx, "/v1/accounts/"+accountID+"/balance", &out, nil)
}

// GetAverageDailyBalance returns the average daily balance over a date range.
func (s *Service) GetAverageDailyBalance(ctx context.Context, accountID, from, to string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/average_daily_balance", &out,
		&transport.RequestOptions{Query: map[string]string{"from": from, "to": to}})
	return out, err
}

// ListPersonAccounts lists all accounts for a person.
func (s *Service) ListPersonAccounts(ctx context.Context, personID string) ([]Account, error) {
	var out []Account
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/accounts", &out, nil)
	return out, err
}

// GetPersonAccount retrieves a specific account for a person.
func (s *Service) GetPersonAccount(ctx context.Context, personID, accountID string) (*Account, error) {
	var out Account
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s", personID, accountID), &out, nil)
}

// UpdatePersonAccount updates a person's account.
func (s *Service) UpdatePersonAccount(ctx context.Context, personID, accountID string, params map[string]interface{}) (*Account, error) {
	var out Account
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s", personID, accountID), params, &out, nil)
}

// ListBusinessAccounts lists all accounts for a business.
func (s *Service) ListBusinessAccounts(ctx context.Context, businessID string) ([]Account, error) {
	var out []Account
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/accounts", &out, nil)
	return out, err
}

// GetBusinessAccount retrieves a specific account for a business.
func (s *Service) GetBusinessAccount(ctx context.Context, businessID, accountID string) (*Account, error) {
	var out Account
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s", businessID, accountID), &out, nil)
}

// ListBookings returns a lazy page iterator over bookings for an account.
func (s *Service) ListBookings(_ context.Context, accountID string, params ListBookingsParams) *pagination.PageIter[Booking] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Booking], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Booking]
		return &page, s.http.ListPage(ctx,
			fmt.Sprintf("/v1/accounts/%s/bookings", accountID), q, &page)
	})
}

// ListReservations lists outstanding reservations for an account.
func (s *Service) ListReservations(ctx context.Context, accountID string) (*pagination.Page[Reservation], error) {
	var out pagination.Page[Reservation]
	return &out, s.http.Get(ctx, "/v1/accounts/"+accountID+"/reservations", &out, nil)
}

// ListSeizures lists seizures for an account.
func (s *Service) ListSeizures(ctx context.Context, accountID string) ([]Seizure, error) {
	var out []Seizure
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/seizures", &out, nil)
	return out, err
}

// CreateClosureRequest creates an account closure request.
func (s *Service) CreateClosureRequest(ctx context.Context, accountID string, params map[string]interface{}) (*ClosureRequest, error) {
	if params == nil {
		params = map[string]interface{}{}
	}
	var out ClosureRequest
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/closure_requests", params, &out, nil)
}

// ListClosureRequests lists all closure requests.
func (s *Service) ListClosureRequests(ctx context.Context) ([]ClosureRequest, error) {
	var out []ClosureRequest
	err := s.http.Get(ctx, "/v1/account_closure_requests", &out, nil)
	return out, err
}

// GetClosureRequest retrieves a specific closure request.
func (s *Service) GetClosureRequest(ctx context.Context, requestID string) (*ClosureRequest, error) {
	var out ClosureRequest
	return &out, s.http.Get(ctx, "/v1/account_closure_requests/"+requestID, &out, nil)
}

// CreatePersonReferenceAccount adds a reference account to a person's account.
func (s *Service) CreatePersonReferenceAccount(ctx context.Context, personID, accountID string, params map[string]string) (*ReferenceAccount, error) {
	var out ReferenceAccount
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/reference_accounts", personID, accountID),
		params, &out, nil)
}

// ListPersonReferenceAccounts lists reference accounts for a person's account.
func (s *Service) ListPersonReferenceAccounts(ctx context.Context, personID, accountID string) ([]ReferenceAccount, error) {
	var out []ReferenceAccount
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/reference_accounts", personID, accountID), &out, nil)
	return out, err
}

// CreateBusinessReferenceAccount adds a reference account to a business account.
func (s *Service) CreateBusinessReferenceAccount(ctx context.Context, businessID, accountID string, params map[string]string) (*ReferenceAccount, error) {
	var out ReferenceAccount
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/reference_accounts", businessID, accountID),
		params, &out, nil)
}

// ListBusinessReferenceAccounts lists reference accounts for a business account.
func (s *Service) ListBusinessReferenceAccounts(ctx context.Context, businessID, accountID string) ([]ReferenceAccount, error) {
	var out []ReferenceAccount
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/accounts/%s/reference_accounts", businessID, accountID), &out, nil)
	return out, err
}

// AddTrustedIBAN adds a trusted IBAN for an account. Triggers a change request.
func (s *Service) AddTrustedIBAN(ctx context.Context, accountID, iban, name string) (*TrustedIBAN, error) {
	var out TrustedIBAN
	body := map[string]string{"iban": iban}
	if name != "" {
		body["name"] = name
	}
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/trusted_ibans", body, &out, nil)
}

// ListTrustedIBANs lists trusted IBANs for an account.
func (s *Service) ListTrustedIBANs(ctx context.Context, accountID string) ([]TrustedIBAN, error) {
	var out []TrustedIBAN
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/trusted_ibans", &out, nil)
	return out, err
}

// DeleteTrustedIBAN deletes a trusted IBAN. Triggers a change request.
func (s *Service) DeleteTrustedIBAN(ctx context.Context, accountID, ibanID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/accounts/%s/trusted_ibans/%s", accountID, ibanID), nil)
}

// CreateVirtualIBAN creates a virtual IBAN for an account.
func (s *Service) CreateVirtualIBAN(ctx context.Context, accountID string) (*VirtualIBAN, error) {
	var out VirtualIBAN
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/virtual_ibans",
		map[string]string{}, &out, nil)
}

// ListVirtualIBANs lists virtual IBANs for an account.
func (s *Service) ListVirtualIBANs(ctx context.Context, accountID string) ([]VirtualIBAN, error) {
	var out []VirtualIBAN
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/virtual_ibans", &out, nil)
	return out, err
}

// EnableVirtualIBAN enables a virtual IBAN.
func (s *Service) EnableVirtualIBAN(ctx context.Context, accountID, virtualIBANID string) (*VirtualIBAN, error) {
	var out VirtualIBAN
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/accounts/%s/virtual_ibans/%s/enable", accountID, virtualIBANID),
		map[string]string{}, &out, nil)
}

// DisableVirtualIBAN disables a virtual IBAN.
func (s *Service) DisableVirtualIBAN(ctx context.Context, accountID, virtualIBANID string) (*VirtualIBAN, error) {
	var out VirtualIBAN
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/accounts/%s/virtual_ibans/%s/disable", accountID, virtualIBANID),
		map[string]string{}, &out, nil)
}

// ValidateIBAN validates an IBAN and returns associated bank details.
func (s *Service) ValidateIBAN(ctx context.Context, iban string) (*IBANLookupResult, error) {
	var out IBANLookupResult
	return &out, s.http.Post(ctx, "/v1/iban_lookups",
		map[string]string{"iban": iban}, &out, nil)
}

// CreateBankStatement generates a bank statement for a date range.
func (s *Service) CreateBankStatement(ctx context.Context, accountID, fromDate, toDate string) (*BankStatement, error) {
	var out BankStatement
	return &out, s.http.Post(ctx, "/v1/accounts/"+accountID+"/bank_statements",
		map[string]string{"from_date": fromDate, "to_date": toDate}, &out, nil)
}

// ListBankStatements lists bank statements for an account.
func (s *Service) ListBankStatements(ctx context.Context, accountID string) ([]BankStatement, error) {
	var out []BankStatement
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/bank_statements", &out, nil)
	return out, err
}

// ListBankStatementBookings lists bookings within a specific bank statement.
func (s *Service) ListBankStatementBookings(ctx context.Context, accountID, statementID string) ([]Booking, error) {
	var out []Booking
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/accounts/%s/bank_statements/%s/bookings", accountID, statementID), &out, nil)
	return out, err
}

// CreateFee debits a fee from a customer's account.
func (s *Service) CreateFee(ctx context.Context, accountID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/accounts/"+accountID+"/transactions/fees", params, &out, nil)
	return out, err
}

// ListFees lists fee transactions for an account.
func (s *Service) ListFees(ctx context.Context, accountID string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := s.http.Get(ctx, "/v1/accounts/"+accountID+"/transactions/fees", &out, nil)
	return out, err
}

// CreateTaxExemption creates a tax exemption order (Freistellungsauftrag).
func (s *Service) CreateTaxExemption(ctx context.Context, personID string, params map[string]interface{}) (*TaxExemption, error) {
	var out TaxExemption
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/tax_exemptions", params, &out, nil)
}

// GetTaxExemption retrieves a tax exemption.
func (s *Service) GetTaxExemption(ctx context.Context, personID, exemptionID string) (*TaxExemption, error) {
	var out TaxExemption
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/tax_exemptions/%s", personID, exemptionID), &out, nil)
}

// UpdateTaxExemption updates a tax exemption.
func (s *Service) UpdateTaxExemption(ctx context.Context, personID, exemptionID string, params map[string]interface{}) (*TaxExemption, error) {
	var out TaxExemption
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/persons/%s/tax_exemptions/%s", personID, exemptionID), params, &out, nil)
}

// CloseTaxExemption closes a tax exemption order.
func (s *Service) CloseTaxExemption(ctx context.Context, personID, exemptionID string) (*TaxExemption, error) {
	var out TaxExemption
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/tax_exemptions/%s/close", personID, exemptionID),
		map[string]string{}, &out, nil)
}

// SavingsPayIn transfers funds from a current account to a savings account.
func (s *Service) SavingsPayIn(ctx context.Context, mainAccountID, savingsAccountID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/accounts/%s/savings_accounts/%s/pay_in", mainAccountID, savingsAccountID),
		params, &out, nil)
	return out, err
}

// SavingsPayOut transfers funds from a savings account to a current account.
func (s *Service) SavingsPayOut(ctx context.Context, mainAccountID, savingsAccountID string, params map[string]interface{}) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/accounts/%s/savings_accounts/%s/pay_out", mainAccountID, savingsAccountID),
		params, &out, nil)
	return out, err
}
