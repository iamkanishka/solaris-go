// Package auth implements OAuth2 client-credentials token management for
// the Solaris API. It is internal to the solaris-go module.
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/iamkanishka/solaris-go/internal/transport"
)

const (
	tokenRefreshBuffer = 60 * time.Second
	tokenFetchTimeout  = 10 * time.Second
)

// TokenCache manages OAuth2 Bearer tokens for the Solaris API.
// Reads are O(1) under a read lock; only cache misses and expiry trigger HTTP.
// It implements transport.TokenProvider.
type TokenCache struct {
	mu        sync.RWMutex
	token     string
	expiresAt time.Time
	cfg       transport.Config
}

// NewTokenCache creates a TokenCache from a validated, defaulted Config.
func NewTokenCache(cfg transport.Config) *TokenCache {
	return &TokenCache{cfg: cfg}
}

// Get returns a valid Bearer token, fetching a fresh one when the cached
// token is absent or within tokenRefreshBuffer of expiry.
func (tc *TokenCache) Get(ctx context.Context) (string, error) {
	tc.mu.RLock()
	tok := tc.token
	valid := time.Now().Before(tc.expiresAt.Add(-tokenRefreshBuffer))
	tc.mu.RUnlock()

	if valid && tok != "" {
		return tok, nil
	}
	return tc.fetch(ctx)
}

// fetch performs the OAuth2 client-credentials exchange under the write lock.
func (tc *TokenCache) fetch(ctx context.Context) (string, error) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// Double-checked locking: another goroutine may have refreshed since we read.
	if time.Now().Before(tc.expiresAt.Add(-tokenRefreshBuffer)) && tc.token != "" {
		return tc.token, nil
	}

	fetchCtx, cancel := context.WithTimeout(ctx, tokenFetchTimeout)
	defer cancel()

	tokenURL := tc.cfg.BaseURL + "/oauth2/token"
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {tc.cfg.ClientID},
		"client_secret": {tc.cfg.ClientSecret},
	}

	req, err := http.NewRequestWithContext(fetchCtx, http.MethodPost, tokenURL,
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", transport.ErrorNetwork(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", tc.cfg.UserAgent)

	resp, err := tc.cfg.HTTPClient.Do(req)
	if err != nil {
		if fetchCtx.Err() != nil {
			return "", transport.ErrorTimeout()
		}
		return "", transport.ErrorNetwork(err)
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return "", transport.ErrorNetwork(readErr)
	}

	if resp.StatusCode != http.StatusOK {
		return "", transport.ErrorFromResponse(resp.StatusCode, body, resp.Header)
	}

	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err = json.Unmarshal(body, &tok); err != nil {
		return "", &transport.SolarisError{
			Code:    transport.ErrorCodeUnknown,
			Message: fmt.Sprintf("failed to parse token response: %v", err),
		}
	}

	tc.token = tok.AccessToken
	tc.expiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	return tc.token, nil
}

// Invalidate forces the next Get() call to fetch a fresh token.
func (tc *TokenCache) Invalidate() {
	tc.mu.Lock()
	tc.expiresAt = time.Time{}
	tc.mu.Unlock()
}
