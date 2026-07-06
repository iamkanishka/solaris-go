// Package sca defines Strong Customer Authentication change request types.
package sca

import "github.com/iamkanishka/solaris-go/internal/transport"

// Status represents the state of an SCA change request.
type Status string

// Change request status constants.
const (
	StatusAuthorizationRequired Status = "AUTHORIZATION_REQUIRED"
	StatusCompleted             Status = "COMPLETED"
	StatusFailed                Status = "FAILED"
	StatusExpired               Status = "EXPIRED"
)

// ChangeRequest represents a pending SCA/2FA action.
type ChangeRequest struct {
	ID                string                 `json:"id"`
	Status            Status                 `json:"status"`
	ChangeRequestType string                 `json:"change_request_type"`
	CreatedAt         transport.ISODateTime  `json:"created_at"`
	ExpiresAt         *transport.ISODateTime `json:"expires_at,omitempty"`
}

// DeviceChallenge holds a signing challenge for device-based SCA.
type DeviceChallenge struct {
	ID        string                `json:"id"`
	Challenge string                `json:"challenge"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// Device is a registered physical device for Tan-on-Device SCA.
type Device struct {
	ID        string                `json:"id"`
	Name      string                `json:"name,omitempty"`
	Status    string                `json:"status"`
	CreatedAt transport.ISODateTime `json:"created_at"`
}

// CreateDeviceParams configures a new SCA device.
type CreateDeviceParams struct {
	PublicKey string `json:"public_key"`
	Name      string `json:"name,omitempty"`
}
