// Package solaris provides a complete, production-grade Go client for the
// Solaris Embedded Finance API (https://docs.solarisbank.com/).
//
// # Quick Start
//
//	client, err := solaris.NewClient(solaris.Config{
//	    ClientID:     os.Getenv("SOLARIS_CLIENT_ID"),
//	    ClientSecret: os.Getenv("SOLARIS_CLIENT_SECRET"),
//	    Environment:  solaris.Sandbox,
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	person, err := client.Persons.Create(ctx, solaris.CreatePersonParams{...})
//
// # Error Handling
//
// All methods return *SolarisError on failure, which carries the HTTP status,
// Solaris error code, request ID, and structured error details:
//
//	var sErr *solaris.SolarisError
//	if errors.As(err, &sErr) {
//	    fmt.Println(sErr.Code, sErr.Status, sErr.RequestID)
//	}
//
// # Pagination
//
// List methods return *pagination.Page[T]. Use PageIter for lazy traversal:
//
//	iter := client.Persons.List(ctx, solaris.ListParams{})
//	for iter.Next(ctx) {
//	    for _, p := range iter.Page().Data { ... }
//	}
//
// # Webhook Verification
//
//	err := solaris.VerifyWebhookSignature(rawBody, signatureHeader, secret)
package solaris

import (
	"fmt"
	"net/http"
	"time"

	"github.com/iamkanishka/solaris-go/domain/account"
	"github.com/iamkanishka/solaris-go/domain/business"
	"github.com/iamkanishka/solaris-go/domain/card"
	"github.com/iamkanishka/solaris-go/domain/fraud"
	"github.com/iamkanishka/solaris-go/domain/kyc"
	"github.com/iamkanishka/solaris-go/domain/lending"
	"github.com/iamkanishka/solaris-go/domain/payment"
	"github.com/iamkanishka/solaris-go/domain/person"
	"github.com/iamkanishka/solaris-go/domain/postbox"
	"github.com/iamkanishka/solaris-go/domain/sandbox"
	"github.com/iamkanishka/solaris-go/domain/sca"
	"github.com/iamkanishka/solaris-go/internal/auth"
	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
	"github.com/iamkanishka/solaris-go/pkg/telemetry"
	"github.com/iamkanishka/solaris-go/pkg/webhook"
)

// ── Environment ───────────────────────────────────────────────────────────────

// Environment selects the Solaris API tier.
type Environment = transport.Environment

const (
	// Sandbox targets https://api.solaris-sandbox.de — safe for testing.
	Sandbox = transport.Sandbox
	// Production targets https://api.solarisbank.de.
	Production = transport.Production
)

// ── Config ────────────────────────────────────────────────────────────────────

// Config holds all configuration for a Client.
type Config struct {
	// ClientID is your OAuth2 client ID. Required.
	ClientID string
	// ClientSecret is your OAuth2 client secret. Required.
	ClientSecret string
	// Environment selects the API tier (default: Sandbox).
	Environment Environment
	// BaseURL overrides the computed base URL — useful for tests.
	BaseURL string
	// Timeout is the per-request HTTP timeout (default: 30s).
	Timeout time.Duration
	// MaxRetries is the maximum retry attempts on 429/5xx (default: 3).
	MaxRetries int
	// HTTPClient overrides the default *http.Client.
	HTTPClient *http.Client
	// UserAgent overrides the default User-Agent header.
	UserAgent string
	// DefaultAPIVersion sets the Solaris-Version header on every request.
	DefaultAPIVersion string
	// Tracer is an optional APM tracer. Defaults to a no-op.
	// See telemetry.Tracer for the OpenTelemetry integration example.
	Tracer telemetry.Tracer
}

// ── Re-exported types ─────────────────────────────────────────────────────────

// Shared value types.
type (
	// Money represents a monetary amount with its currency and unit.
	Money = transport.Money
	// Address is a postal address.
	Address = transport.Address
	// ListParams holds optional pagination query parameters.
	ListParams = transport.ListParams
	// RequestOptions are per-call overrides.
	RequestOptions = transport.RequestOptions
)

// Error types.
type (
	// SolarisError is returned by all client methods on API or transport failure.
	SolarisError = transport.SolarisError
	// ErrorCode is the Solaris-specific error classification.
	ErrorCode = transport.ErrorCode
	// ErrorDetail holds a single structured error from the Solaris API.
	ErrorDetail = transport.ErrorDetail
)

// Error code constants.
const (
	ErrorCodeUnauthorized        = transport.ErrorCodeUnauthorized
	ErrorCodeForbidden           = transport.ErrorCodeForbidden
	ErrorCodeNotFound            = transport.ErrorCodeNotFound
	ErrorCodeConflict            = transport.ErrorCodeConflict
	ErrorCodeUnprocessableEntity = transport.ErrorCodeUnprocessableEntity
	ErrorCodeRateLimited         = transport.ErrorCodeRateLimited
	ErrorCodeInternalServerError = transport.ErrorCodeInternalServerError
	ErrorCodeServiceUnavailable  = transport.ErrorCodeServiceUnavailable
	ErrorCodeBadGateway          = transport.ErrorCodeBadGateway
	ErrorCodeTimeout             = transport.ErrorCodeTimeout
	ErrorCodeNetworkError        = transport.ErrorCodeNetworkError
	ErrorCodeInvalidParams       = transport.ErrorCodeInvalidParams
	ErrorCodeValidationError     = transport.ErrorCodeValidationError
	ErrorCodeUnknown             = transport.ErrorCodeUnknown
)

// Pagination types.
type (
	// PaginationMeta contains cursor metadata for a paginated response.
	PaginationMeta = pagination.Meta
)

// Webhook types.
type (
	// WebhookEvent is a parsed inbound webhook payload from Solaris.
	WebhookEvent = webhook.Event
	// WebhookEventType is the event category emitted by Solaris.
	WebhookEventType = webhook.EventType
)

// Person domain types.
type (
	Person                        = person.Person
	CreatePersonParams            = person.CreateParams
	UpdatePersonParams            = person.UpdateParams
	Salutation                    = person.Salutation
	PersonStatus                  = person.Status
	MobileNumber                  = person.MobileNumber
	TaxIdentification             = person.TaxIdentification
	CreateTaxIdentificationParams = person.CreateTaxIdentificationParams
	DocumentType                  = person.DocumentType
	Document                      = person.Document
	UploadDocumentParams          = person.UploadDocumentParams
	UploadIDDocumentParams        = person.UploadIDDocumentParams
)

// Business domain types.
type (
	Business                        = business.Business
	CreateBusinessParams            = business.CreateParams
	UpdateBusinessParams            = business.UpdateParams
	LegalForm                       = business.LegalForm
	BusinessStatus                  = business.Status
	LegalRepresentative             = business.LegalRepresentative
	CreateLegalRepresentativeParams = business.CreateLegalRepresentativeParams
	RepresentationType              = business.RepresentationType
	BeneficialOwner                 = business.BeneficialOwner
	CreateBeneficialOwnerParams     = business.CreateBeneficialOwnerParams
)

// Account domain types.
type (
	Account            = account.Account
	AccountType        = account.AccountType
	AccountStatus      = account.Status
	Balance            = account.Balance
	Booking            = account.Booking
	ListBookingsParams = account.ListBookingsParams
	Reservation        = account.Reservation
	Seizure            = account.Seizure
	BankStatement      = account.BankStatement
	TrustedIBAN        = account.TrustedIBAN
	VirtualIBAN        = account.VirtualIBAN
	IBANLookupResult   = account.IBANLookupResult
	ReferenceAccount   = account.ReferenceAccount
	TaxExemption       = account.TaxExemption
	ClosureRequest     = account.ClosureRequest
)

// Payment domain types.
type (
	CreateCreditTransferParams = payment.CreateCreditTransferParams
	CreditTransfer             = payment.CreditTransfer
	InstantReachability        = payment.InstantReachability
	Mandate                    = payment.Mandate
	CreateMandateParams        = payment.CreateMandateParams
	CreateDirectDebitParams    = payment.CreateDirectDebitParams
)

// Card domain types.
type (
	Card                  = card.Card
	CardType              = card.CardType
	CardStatus            = card.Status
	CardLimits            = card.Limits
	CardAuthorization     = card.Authorization
	WalletType            = card.WalletType
	CardToken             = card.Token
	CreateCardParams      = card.CreateParams
	CreateTokenParams     = card.CreateTokenParams
	CreditCardApplication = card.CreditCardApplication
)

// Lending domain types.
type (
	Loan                                = lending.Loan
	RepaymentSchedule                   = lending.RepaymentSchedule
	RepaymentInstallment                = lending.RepaymentInstallment
	DunningCase                         = lending.DunningCase
	ConsumerLoanApplication             = lending.ConsumerLoanApplication
	LoanOffer                           = lending.LoanOffer
	CreateConsumerLoanApplicationParams = lending.CreateConsumerLoanApplicationParams
	CreateLoanParams                    = lending.CreateLoanParams
	GetAnonymousOfferParams             = lending.GetAnonymousOfferParams
	OverdraftApplication                = lending.OverdraftApplication
	SplitpayPlan                        = lending.SplitpayPlan
	AccountSnapshot                     = lending.AccountSnapshot
	TradeFinanceApplication             = lending.TradeFinanceApplication
	CreateTradeFinanceApplicationParams = lending.CreateTradeFinanceApplicationParams
	Trade                               = lending.Trade
	CreateTradeParams                   = lending.CreateTradeParams
	SetPaybackPlanParams                = lending.SetPaybackPlanParams
	ListLoansParams                     = lending.ListLoansParams
)

// KYC domain types.
type (
	Identification             = kyc.Identification
	IdentificationMethod       = kyc.Method
	IdentificationStatus       = kyc.Status
	CreateIdentificationParams = kyc.CreateParams
	Signing                    = kyc.Signing
	ScreenerHit                = kyc.ScreenerHit
)

// Fraud domain types.
type (
	FraudCase       = fraud.Case
	FraudCaseStatus = fraud.CaseStatus
	Chargeback      = fraud.Chargeback
)

// SCA domain types.
type (
	ChangeRequest       = sca.ChangeRequest
	ChangeRequestStatus = sca.Status
	DeviceChallenge     = sca.DeviceChallenge
	Device              = sca.Device
	CreateDeviceParams  = sca.CreateDeviceParams
)

// Postbox domain types.
type (
	PostboxItem = postbox.Item
)

// Webhook event type constants.
const (
	WebhookEventIdentification                  = webhook.EventIdentification
	WebhookEventPersonChanged                   = webhook.EventPersonChanged
	WebhookEventBooking                         = webhook.EventBooking
	WebhookEventSCAChallenge                    = webhook.EventSCAChallenge
	WebhookEventInstantSEPACreditTransferFailed = webhook.EventInstantSEPACreditTransferFailed
	WebhookEventCashOperationStatusChanged      = webhook.EventCashOperationStatusChanged
	WebhookEventConsumerLoanApplication         = webhook.EventConsumerLoanApplication
	WebhookEventCreditCardApplication           = webhook.EventCreditCardApplication
	WebhookEventBusinessIdentification          = webhook.EventBusinessIdentification
	WebhookEventPostboxItemCreated              = webhook.EventPostboxItemCreated
	WebhookEventTaxExemptionUtilization         = webhook.EventTaxExemptionUtilization
	WebhookEventAccountSnapshotCompleted        = webhook.EventAccountSnapshotCompleted
	WebhookEventAccountClosureRequest           = webhook.EventAccountClosureRequest
	WebhookEventTradeFinanceApplication         = webhook.EventTradeFinanceApplication
	WebhookEventTradeFinanceTrade               = webhook.EventTradeFinanceTrade
	WebhookEventSigningCompleted                = webhook.EventSigningCompleted
	WebhookEventCardFraudCasePending            = webhook.EventCardFraudCasePending
	WebhookEventCardFraudCaseTimeout            = webhook.EventCardFraudCaseTimeout
	WebhookEventOverdraftApplication            = webhook.EventOverdraftApplication
	WebhookEventSplitpayPlan                    = webhook.EventSplitpayPlan
)

// Person constants.
const (
	SalutationMr      = person.SalutationMr
	SalutationMs      = person.SalutationMs
	SalutationDiverse = person.SalutationDiverse
	SalutationUnknown = person.SalutationUnknown
)

// Document type constants.
const (
	DocumentTypeBankStatement       = person.DocumentTypeBankStatement
	DocumentTypeTaxCertificate      = person.DocumentTypeTaxCertificate
	DocumentTypePassport            = person.DocumentTypePassport
	DocumentTypeNationalIDCard      = person.DocumentTypeNationalIDCard
	DocumentTypeDriversLicense      = person.DocumentTypeDriversLicense
	DocumentTypeArticlesAssociation = person.DocumentTypeArticlesAssociation
	DocumentTypeFinancialStatement  = person.DocumentTypeFinancialStatement
	DocumentTypeOther               = person.DocumentTypeOther
)

// Account type constants.
const (
	AccountTypeCheckingPersonal     = account.TypeCheckingPersonal
	AccountTypeCheckingBusiness     = account.TypeCheckingBusiness
	AccountTypeSavingsPersonal      = account.TypeSavingsPersonal
	AccountTypeSavingsBusiness      = account.TypeSavingsBusiness
	AccountTypeEmoneyPrepaid        = account.TypeEmoneyPrepaid
	AccountTypeEmoneyPrepaidPooling = account.TypeEmoneyPrepaidPooling
	AccountTypeEmoneyParking        = account.TypeEmoneyParking
)

// Card type constants.
const (
	CardTypeVirtualVisaBusinessDebit        = card.TypeVirtualVisaBusinessDebit
	CardTypeVirtualVisaCredit               = card.TypeVirtualVisaCredit
	CardTypePhysicalVisaBusinessDebit       = card.TypePhysicalVisaBusinessDebit
	CardTypeVirtualMastercardBusinessDebit  = card.TypeVirtualMastercardBusinessDebit
	CardTypePhysicalMastercardBusinessDebit = card.TypePhysicalMastercardBusinessDebit
)

// Wallet type constants.
const (
	WalletTypeApplePay  = card.WalletApplePay
	WalletTypeGooglePay = card.WalletGooglePay
)

// Identification method constants.
const (
	IdentificationMethodIDNow      = kyc.MethodIDNow
	IdentificationMethodBankIdent  = kyc.MethodBankIdent
	IdentificationMethodFourthline = kyc.MethodFourthline
	IdentificationMethodAutoIdent  = kyc.MethodAutoIdent
)

// Identification status constants.
const (
	IdentificationStatusPending           = kyc.StatusPending
	IdentificationStatusPendingSuccessful = kyc.StatusPendingSuccessful
	IdentificationStatusPendingFailed     = kyc.StatusPendingFailed
	IdentificationStatusSuccessful        = kyc.StatusSuccessful
	IdentificationStatusFailed            = kyc.StatusFailed
	IdentificationStatusExpired           = kyc.StatusExpired
	IdentificationStatusCreated           = kyc.StatusCreated
)

// Transaction domain types (used across payment and transactions).
type (
	CashOperation                     = payment.CashOperation
	CashOperationType                 = payment.CashOperationType
	CashOperationStatus               = payment.CashOperationStatus
	CreateCashOperationParams         = payment.CreateCashOperationParams
	InstantTopUp                      = payment.InstantTopUp
	CreateInstantTopUpParams          = payment.CreateInstantTopUpParams
	PartnerRemittance                 = payment.PartnerRemittance
	CreatePartnerRemittanceParams     = payment.CreatePartnerRemittanceParams
	TransferRequest                   = payment.TransferRequest
	CreateTransferRequestParams       = payment.CreateTransferRequestParams
	CreateIntraCustomerTransferParams = payment.CreateIntraCustomerTransferParams
	CreateReferencePayoutParams       = payment.CreateReferencePayoutParams
)

// Cash operation constants.
const (
	CashOperationTypeIn  = payment.CashOperationTypeIn
	CashOperationTypeOut = payment.CashOperationTypeOut
)

// ── Webhook helpers ───────────────────────────────────────────────────────────

// VerifyWebhookSignature verifies the HMAC-SHA256 signature on an inbound
// Solaris webhook. rawBody must be the unmodified request bytes.
// signature is the value of the "solaris-webhook-signature" HTTP header.
func VerifyWebhookSignature(rawBody []byte, signature, secret string) error {
	return webhook.VerifySignature(rawBody, signature, secret)
}

// ParseWebhookEvent parses a raw webhook JSON body into a WebhookEvent.
// Does NOT verify the signature — call VerifyWebhookSignature first.
func ParseWebhookEvent(rawBody []byte) (*WebhookEvent, error) {
	return webhook.ParseEvent(rawBody)
}

// VerifyAndParseWebhook verifies the signature and parses the event in one call.
func VerifyAndParseWebhook(rawBody []byte, signature, secret string) (*WebhookEvent, error) {
	return webhook.VerifyAndParse(rawBody, signature, secret)
}

// KnownWebhookEventTypes returns all known Solaris webhook event type strings.
func KnownWebhookEventTypes() []WebhookEventType {
	return webhook.KnownEventTypes()
}

// ── Client ────────────────────────────────────────────────────────────────────

// Client is the entry point for the Solaris embedded finance API.
// Construct one with NewClient and reuse across goroutines — it is safe for
// concurrent use and maintains an internal OAuth2 token cache.
//
//	client, err := solaris.NewClient(solaris.Config{
//	    ClientID:     os.Getenv("SOLARIS_CLIENT_ID"),
//	    ClientSecret: os.Getenv("SOLARIS_CLIENT_SECRET"),
//	    Environment:  solaris.Sandbox,
//	})
type Client struct {
	cfg transport.Config

	// Persons handles person onboarding, documents, mobile numbers, and tax IDs.
	Persons *person.Service

	// Businesses handles business onboarding, legal reps, and beneficial owners.
	Businesses *business.Service

	// KYC handles identification sessions, signings, and AML screener hits.
	KYC *kyc.Service

	// Accounts handles accounts, bookings, balances, statements, and IBANs.
	Accounts *account.Service

	// SEPA handles Credit Transfers, Instant SCT, and Direct Debits.
	SEPA *payment.SEPAService

	// Transactions handles cash ops, top-ups, remittances, and transfer requests.
	Transactions *payment.TransactionsService

	// Cards handles card issuance, lifecycle, 3DS, and tokenization.
	Cards *card.Service

	// Lending handles loans, overdraft, Splitpay, and trade finance.
	Lending *lending.Service

	// ChangeRequests handles SCA authorization flows and device management.
	ChangeRequests *sca.Service

	// Postbox handles secure regulatory document delivery.
	Postbox *postbox.Service

	// Fraud handles card fraud cases and chargebacks.
	Fraud *fraud.Service

	// Sandbox exposes sandbox-only simulation helpers.
	Sandbox *sandbox.Service
}

// NewClient creates and validates a new Solaris API client.
func NewClient(cfg Config) (*Client, error) {
	internalCfg := transport.Config{
		ClientID:          cfg.ClientID,
		ClientSecret:      cfg.ClientSecret,
		Environment:       cfg.Environment,
		BaseURL:           cfg.BaseURL,
		Timeout:           cfg.Timeout,
		MaxRetries:        cfg.MaxRetries,
		HTTPClient:        cfg.HTTPClient,
		UserAgent:         cfg.UserAgent,
		DefaultAPIVersion: cfg.DefaultAPIVersion,
		Tracer:            cfg.Tracer,
	}

	if err := internalCfg.Validate(); err != nil {
		return nil, err
	}

	internalCfg = internalCfg.WithDefaults()
	tc := auth.NewTokenCache(internalCfg)
	hc := transport.NewClient(internalCfg, tc)

	return &Client{
		cfg:            internalCfg,
		Persons:        person.NewService(hc),
		Businesses:     business.NewService(hc),
		KYC:            kyc.NewService(hc),
		Accounts:       account.NewService(hc),
		SEPA:           payment.NewSEPAService(hc),
		Transactions:   payment.NewTransactionsService(hc),
		Cards:          card.NewService(hc),
		Lending:        lending.NewService(hc),
		ChangeRequests: sca.NewService(hc),
		Postbox:        postbox.NewService(hc),
		Fraud:          fraud.NewService(hc),
		Sandbox:        sandbox.NewService(hc),
	}, nil
}

// Environment returns the environment this client targets.
func (c *Client) Environment() Environment { return c.cfg.Environment }

// IsSandbox returns true when targeting the Sandbox environment.
func (c *Client) IsSandbox() bool { return c.cfg.Environment == Sandbox }

// BaseURL returns the resolved base URL.
func (c *Client) BaseURL() string { return c.cfg.BaseURL }

// String returns a human-readable description of the client.
func (c *Client) String() string {
	return fmt.Sprintf("solaris.Client{env: %s, base_url: %s}", c.cfg.Environment, c.cfg.BaseURL)
}
