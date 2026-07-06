package lending

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles consumer loans, overdraft, Splitpay, account snapshots, and trade finance.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// ListLoans lists all loans across all customers.
func (s *Service) ListLoans(_ context.Context, params ListLoansParams) *pagination.PageIter[Loan] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Loan], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Loan]
		return &page, s.http.ListPage(ctx, "/v1/loans", q, &page)
	})
}

// GetLoan retrieves a specific loan.
func (s *Service) GetLoan(ctx context.Context, loanID string) (*Loan, error) {
	var out Loan
	return &out, s.http.Get(ctx, "/v1/loans/"+loanID, &out, nil)
}

// GetRepaymentSchedule returns the full repayment schedule for a loan.
func (s *Service) GetRepaymentSchedule(ctx context.Context, loanID string) (*RepaymentSchedule, error) {
	var out RepaymentSchedule
	return &out, s.http.Get(ctx, "/v1/loans/"+loanID+"/repayment_schedule", &out, nil)
}

// ListDunningCases lists all dunning cases.
func (s *Service) ListDunningCases(_ context.Context, params transport.ListParams) *pagination.PageIter[DunningCase] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[DunningCase], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[DunningCase]
		return &page, s.http.ListPage(ctx, "/v1/dunning_cases", q, &page)
	})
}

// GetDunningCase retrieves a specific dunning case.
func (s *Service) GetDunningCase(ctx context.Context, dunningCaseID string) (*DunningCase, error) {
	var out DunningCase
	return &out, s.http.Get(ctx, "/v1/dunning_cases/"+dunningCaseID, &out, nil)
}

// GetAnonymousOffer returns a non-binding pre-qualification offer.
func (s *Service) GetAnonymousOffer(ctx context.Context, params GetAnonymousOfferParams) ([]LoanOffer, error) {
	var out []LoanOffer
	err := s.http.Post(ctx, "/v1/anonymous_consumer_loan_offers", params, &out, nil)
	return out, err
}

// GetTwoThirdsRates returns representative 2/3 interest rates per loan term.
func (s *Service) GetTwoThirdsRates(ctx context.Context) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/v1/consumer_loans/two_thirds_rates", &out, nil)
	return out, err
}

// CreateConsumerLoanApplication creates a consumer loan application.
func (s *Service) CreateConsumerLoanApplication(ctx context.Context, personID string, params CreateConsumerLoanApplicationParams) (*ConsumerLoanApplication, error) {
	var out ConsumerLoanApplication
	return &out, s.http.Post(ctx,
		"/v1/persons/"+personID+"/consumer_loan_applications", params, &out, nil)
}

// GetConsumerLoanApplication retrieves a consumer loan application.
func (s *Service) GetConsumerLoanApplication(ctx context.Context, personID, applicationID string) (*ConsumerLoanApplication, error) {
	var out ConsumerLoanApplication
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/consumer_loan_applications/%s", personID, applicationID), &out, nil)
}

// LinkAccountSnapshot links an account snapshot for final credit scoring.
func (s *Service) LinkAccountSnapshot(ctx context.Context, personID, applicationID, snapshotID string) (*ConsumerLoanApplication, error) {
	var out ConsumerLoanApplication
	return &out, s.http.Put(ctx,
		fmt.Sprintf("/v1/persons/%s/consumer_loan_applications/%s/account_snapshot", personID, applicationID),
		map[string]string{"account_snapshot_id": snapshotID}, &out, nil)
}

// SkipAccountSnapshot skips the account snapshot step.
func (s *Service) SkipAccountSnapshot(ctx context.Context, personID, applicationID string) (*ConsumerLoanApplication, error) {
	var out ConsumerLoanApplication
	return &out, s.http.Put(ctx,
		fmt.Sprintf("/v1/persons/%s/consumer_loan_applications/%s/skip_account_snapshot", personID, applicationID),
		map[string]string{}, &out, nil)
}

// UploadPurchaseContract uploads a purchase contract for a financed good.
func (s *Service) UploadPurchaseContract(ctx context.Context, personID, applicationID string, data []byte, filename string) (*ConsumerLoanApplication, error) {
	if filename == "" {
		filename = "contract.pdf"
	}
	var out ConsumerLoanApplication
	return &out, s.http.Upload(ctx,
		fmt.Sprintf("/v1/persons/%s/consumer_loan_applications/%s/upload_purchase_contract", personID, applicationID),
		nil, "file", filename, "application/pdf", data, &out)
}

// CreateLoan creates the loan and initiates payout after offer acceptance.
func (s *Service) CreateLoan(ctx context.Context, personID, applicationID string, params CreateLoanParams) (*Loan, error) {
	var out Loan
	return &out, s.http.Put(ctx,
		fmt.Sprintf("/v1/persons/%s/consumer_loan_applications/%s/consumer_loan", personID, applicationID),
		params, &out, nil)
}

// CreateOverdraftApplication creates an overdraft application for a person.
func (s *Service) CreateOverdraftApplication(ctx context.Context, personID string, params map[string]interface{}) (*OverdraftApplication, error) {
	var out OverdraftApplication
	return &out, s.http.Post(ctx,
		"/v1/persons/"+personID+"/overdraft_applications", params, &out, nil)
}

// GetOverdraftApplication retrieves an overdraft application.
func (s *Service) GetOverdraftApplication(ctx context.Context, personID, applicationID string) (*OverdraftApplication, error) {
	var out OverdraftApplication
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/overdraft_applications/%s", personID, applicationID), &out, nil)
}

// GetOverdraft retrieves the current overdraft facility for an account.
func (s *Service) GetOverdraft(ctx context.Context, personID, accountID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/overdraft", personID, accountID), &out, nil)
	return out, err
}

// ActivateOverdraft activates a granted overdraft on an account.
func (s *Service) ActivateOverdraft(ctx context.Context, personID, accountID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/accounts/%s/overdraft/activate", personID, accountID),
		map[string]string{}, &out, nil)
	return out, err
}

// CreateSplitpayPlan creates a Splitpay installment plan for an eligible booking.
func (s *Service) CreateSplitpayPlan(ctx context.Context, personID, bookingID string, installments int) (*SplitpayPlan, error) {
	var out SplitpayPlan
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/bookings/%s/splitpay_plans", personID, bookingID),
		map[string]int{"installments": installments}, &out, nil)
}

// ListSplitpayPlans lists Splitpay plans for a person.
func (s *Service) ListSplitpayPlans(ctx context.Context, personID string) ([]SplitpayPlan, error) {
	var out []SplitpayPlan
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/splitpay_plans", &out, nil)
	return out, err
}

// CancelSplitpayPlan cancels a Splitpay plan.
func (s *Service) CancelSplitpayPlan(ctx context.Context, personID, planID string) (*SplitpayPlan, error) {
	var out SplitpayPlan
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/splitpay_plans/%s/cancel", personID, planID),
		map[string]string{}, &out, nil)
}

// CreateAccountSnapshot creates an account snapshot session.
func (s *Service) CreateAccountSnapshot(ctx context.Context, personID, redirectURL string) (*AccountSnapshot, error) {
	body := map[string]string{}
	if redirectURL != "" {
		body["redirect_url"] = redirectURL
	}
	var out AccountSnapshot
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/account_snapshots", body, &out, nil)
}

// GetAccountSnapshot retrieves an account snapshot.
func (s *Service) GetAccountSnapshot(ctx context.Context, personID, snapshotID string) (*AccountSnapshot, error) {
	var out AccountSnapshot
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/account_snapshots/%s", personID, snapshotID), &out, nil)
}

// CreateTradeFinanceApplication applies for a trade finance credit line.
func (s *Service) CreateTradeFinanceApplication(ctx context.Context, businessID string, params CreateTradeFinanceApplicationParams) (*TradeFinanceApplication, error) {
	var out TradeFinanceApplication
	return &out, s.http.Post(ctx,
		"/v1/businesses/"+businessID+"/trade_finance_applications", params, &out, nil)
}

// GetTradeFinanceApplication retrieves a trade finance application.
func (s *Service) GetTradeFinanceApplication(ctx context.Context, businessID, applicationID string) (*TradeFinanceApplication, error) {
	var out TradeFinanceApplication
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/trade_finance_applications/%s", businessID, applicationID), &out, nil)
}

// CreateTrade creates a trade against the business's approved credit line.
func (s *Service) CreateTrade(ctx context.Context, businessID string, params CreateTradeParams) (*Trade, error) {
	var out Trade
	return &out, s.http.Post(ctx,
		"/v1/businesses/"+businessID+"/trade_credit_line/trades", params, &out, nil)
}

// GetTrade retrieves a specific trade.
func (s *Service) GetTrade(ctx context.Context, businessID, tradeID string) (*Trade, error) {
	var out Trade
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/trade_credit_line/trades/%s", businessID, tradeID), &out, nil)
}

// ListTrades lists all trades for a business.
func (s *Service) ListTrades(ctx context.Context, businessID string) ([]Trade, error) {
	var out []Trade
	err := s.http.Get(ctx,
		"/v1/businesses/"+businessID+"/trade_credit_line/trades", &out, nil)
	return out, err
}

// SetPaybackPlan adds a payback plan to a trade, triggering supplier payout.
func (s *Service) SetPaybackPlan(ctx context.Context, businessID, tradeID string, params SetPaybackPlanParams) (*Trade, error) {
	var out Trade
	return &out, s.http.Put(ctx,
		fmt.Sprintf("/v1/businesses/%s/trade_credit_line/trades/%s/payback_plan", businessID, tradeID),
		params, &out, nil)
}
