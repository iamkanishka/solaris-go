package sca

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
)

// Service handles SCA change request authorization flows and device management.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// Get retrieves a change request and its current status.
func (s *Service) Get(ctx context.Context, changeRequestID string) (*ChangeRequest, error) {
	var out ChangeRequest
	return &out, s.http.Get(ctx, "/v1/change_requests/"+changeRequestID, &out, nil)
}

// AuthorizeWithToken authorizes a change request using an SMS OTP token.
func (s *Service) AuthorizeWithToken(ctx context.Context, changeRequestID, token, personID string) (*ChangeRequest, error) {
	body := map[string]string{"token": token}
	if personID != "" {
		body["person_id"] = personID
	}
	var out ChangeRequest
	return &out, s.http.Post(ctx, "/v1/change_requests/"+changeRequestID+"/authorize", body, &out, nil)
}

// RequestToken sends an OTP SMS to the person's verified mobile number.
func (s *Service) RequestToken(ctx context.Context, changeRequestID string) error {
	return s.http.Post(ctx,
		"/v1/change_requests/"+changeRequestID+"/request_token", map[string]string{}, nil, nil)
}

// Confirm completes the change request after successful authorization.
func (s *Service) Confirm(ctx context.Context, changeRequestID string) (*ChangeRequest, error) {
	var out ChangeRequest
	return &out, s.http.Post(ctx,
		"/v1/change_requests/"+changeRequestID+"/confirm", map[string]string{}, &out, nil)
}

// Deny explicitly denies a change request.
func (s *Service) Deny(ctx context.Context, changeRequestID string) (*ChangeRequest, error) {
	var out ChangeRequest
	return &out, s.http.Post(ctx,
		"/v1/change_requests/"+changeRequestID+"/deny", map[string]string{}, &out, nil)
}

// GetDeviceChallenge creates a signing challenge for device-based SCA.
func (s *Service) GetDeviceChallenge(ctx context.Context, changeRequestID string) (*DeviceChallenge, error) {
	var out DeviceChallenge
	return &out, s.http.Post(ctx,
		"/v1/change_requests/"+changeRequestID+"/device_challenge", map[string]string{}, &out, nil)
}

// AuthorizeWithDevice authorizes a change request using a device-signed challenge.
func (s *Service) AuthorizeWithDevice(ctx context.Context, changeRequestID, deviceID, signature string) (*ChangeRequest, error) {
	var out ChangeRequest
	return &out, s.http.Post(ctx, "/v1/change_requests/"+changeRequestID+"/device_authorize",
		map[string]string{"device_id": deviceID, "signature": signature}, &out, nil)
}

// CreatePersonDevice registers a new SCA device for a person.
func (s *Service) CreatePersonDevice(ctx context.Context, personID string, params CreateDeviceParams) (*Device, error) {
	var out Device
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/devices", params, &out, nil)
}

// ListPersonDevices lists all registered devices for a person.
func (s *Service) ListPersonDevices(ctx context.Context, personID string) ([]Device, error) {
	var out []Device
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/devices", &out, nil)
	return out, err
}

// GetPersonDevice retrieves a specific device.
func (s *Service) GetPersonDevice(ctx context.Context, personID, deviceID string) (*Device, error) {
	var out Device
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/devices/%s", personID, deviceID), &out, nil)
}

// ActivatePersonDevice activates a pending device.
func (s *Service) ActivatePersonDevice(ctx context.Context, personID, deviceID string, params map[string]string) (*Device, error) {
	if params == nil {
		params = map[string]string{}
	}
	var out Device
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/devices/%s/activate", personID, deviceID), params, &out, nil)
}

// DeletePersonDevice removes a registered device.
func (s *Service) DeletePersonDevice(ctx context.Context, personID, deviceID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/persons/%s/devices/%s", personID, deviceID), nil)
}

// CreateBusinessDevice registers a new SCA device for a business.
func (s *Service) CreateBusinessDevice(ctx context.Context, businessID string, params CreateDeviceParams) (*Device, error) {
	var out Device
	return &out, s.http.Post(ctx, "/v1/businesses/"+businessID+"/devices", params, &out, nil)
}

// ListBusinessDevices lists all registered devices for a business.
func (s *Service) ListBusinessDevices(ctx context.Context, businessID string) ([]Device, error) {
	var out []Device
	err := s.http.Get(ctx, "/v1/businesses/"+businessID+"/devices", &out, nil)
	return out, err
}

// DeleteBusinessDevice removes a registered business device.
func (s *Service) DeleteBusinessDevice(ctx context.Context, businessID, deviceID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/businesses/%s/devices/%s", businessID, deviceID), nil)
}

// SandboxAuthorizeChangeRequest immediately authorizes a change request. Sandbox only.
func (s *Service) SandboxAuthorizeChangeRequest(ctx context.Context, changeRequestID string) (*ChangeRequest, error) {
	var out ChangeRequest
	return &out, s.http.Post(ctx, "/v1/change_requests/"+changeRequestID+"/authorize",
		map[string]string{"token": "000000"}, &out, nil)
}
