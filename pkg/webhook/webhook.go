// Package webhook provides Solaris webhook signature verification and event parsing.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// EventType is the event category emitted by Solaris.
type EventType string

// Known Solaris webhook event types.
const (
	EventIdentification                  EventType = "IDENTIFICATION"
	EventPersonChanged                   EventType = "PERSON_CHANGED"
	EventBooking                         EventType = "BOOKING"
	EventSCAChallenge                    EventType = "SCA_CHALLENGE"
	EventInstantSEPACreditTransferFailed EventType = "INSTANT_SEPA_CREDIT_TRANSFER_FAILED"
	EventCashOperationStatusChanged      EventType = "CASH_OPERATION_STATUS_CHANGED"
	EventConsumerLoanApplication         EventType = "CONSUMER_LOAN_APPLICATION"
	EventCreditCardApplication           EventType = "CREDIT_CARD_APPLICATION"
	EventBusinessIdentification          EventType = "BUSINESS_IDENTIFICATION"
	EventPostboxItemCreated              EventType = "POSTBOX_ITEM_CREATED"
	EventTaxExemptionUtilization         EventType = "TAX_EXEMPTION_UTILIZATION"
	EventAccountSnapshotCompleted        EventType = "ACCOUNT_SNAPSHOT_COMPLETED"
	EventAccountClosureRequest           EventType = "ACCOUNT_CLOSURE_REQUEST"
	EventTradeFinanceApplication         EventType = "TRADE_FINANCE_APPLICATION"
	EventTradeFinanceTrade               EventType = "TRADE_FINANCE_TRADE"
	EventSigningCompleted                EventType = "SIGNING_COMPLETED"
	EventCardFraudCasePending            EventType = "CARD_FRAUD_CASE_PENDING"
	EventCardFraudCaseTimeout            EventType = "CARD_FRAUD_CASE_TIMEOUT"
	EventOverdraftApplication            EventType = "OVERDRAFT_APPLICATION"
	EventSplitpayPlan                    EventType = "SPLITPAY_PLAN"
)

// Event is a parsed inbound Solaris webhook payload.
type Event struct {
	EventType  EventType              `json:"event_type"`
	DeliveryID string                 `json:"delivery_id"`
	Payload    map[string]interface{} `json:"payload"`
	ReceivedAt time.Time              `json:"received_at"`
}

// KnownEventTypes returns all known Solaris webhook event type strings.
func KnownEventTypes() []EventType {
	return []EventType{
		EventIdentification,
		EventPersonChanged,
		EventBooking,
		EventSCAChallenge,
		EventInstantSEPACreditTransferFailed,
		EventCashOperationStatusChanged,
		EventConsumerLoanApplication,
		EventCreditCardApplication,
		EventBusinessIdentification,
		EventPostboxItemCreated,
		EventTaxExemptionUtilization,
		EventAccountSnapshotCompleted,
		EventAccountClosureRequest,
		EventTradeFinanceApplication,
		EventTradeFinanceTrade,
		EventSigningCompleted,
		EventCardFraudCasePending,
		EventCardFraudCaseTimeout,
		EventOverdraftApplication,
		EventSplitpayPlan,
	}
}

// VerifySignature verifies the HMAC-SHA256 signature on an inbound Solaris webhook.
// rawBody must be the unmodified request bytes before any decoding.
// signature is the value of the "solaris-webhook-signature" HTTP header.
func VerifySignature(rawBody []byte, signature, secret string) error {
	if signature == "" {
		return &signatureError{msg: "missing solaris-webhook-signature header"}
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(strings.ToLower(signature))) {
		return &signatureError{msg: "webhook signature verification failed"}
	}
	return nil
}

// ParseEvent parses a raw webhook JSON body into an Event.
// Does NOT verify the signature — call VerifySignature first.
func ParseEvent(rawBody []byte) (*Event, error) {
	var payload map[string]interface{}
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("solaris webhook: failed to parse payload: %w", err)
	}

	eventType := stringField(payload, "event", "event_type")
	deliveryID := stringField(payload, "delivery_id")

	return &Event{
		EventType:  EventType(eventType),
		DeliveryID: deliveryID,
		Payload:    payload,
		ReceivedAt: time.Now().UTC(),
	}, nil
}

// VerifyAndParse verifies the signature and parses the event in one call.
func VerifyAndParse(rawBody []byte, signature, secret string) (*Event, error) {
	if err := VerifySignature(rawBody, signature, secret); err != nil {
		return nil, err
	}
	return ParseEvent(rawBody)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func stringField(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok2 := v.(string); ok2 {
				return s
			}
		}
	}
	return ""
}

// signatureError is a sentinel error for webhook signature failures.
type signatureError struct{ msg string }

func (e *signatureError) Error() string { return "solaris webhook: " + e.msg }
