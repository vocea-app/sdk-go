package vocea

import (
	"context"
	"errors"
)

// UsersService handles operations on the authenticated user.
type UsersService struct {
	http *httpClient
}

// Me returns the user's profile.
func (s *UsersService) Me(ctx context.Context) (*User, error) {
	var out User
	return &out, s.http.requestJSON(ctx, "GET", "/users/me", nil, nil, &out)
}

// Update changes the profile. Only the fields you set travel, so updating the
// name alone leaves the language untouched.
//
// An empty request is rejected here rather than sent: a PATCH with no fields
// spends a round trip to change nothing. Clone already worked this way, and
// the Python SDK does the same.
func (s *UsersService) Update(ctx context.Context, req UpdateUserRequest) (*User, error) {
	if req.FullName == "" && req.PreferredLanguage == "" {
		return nil, errors.New("vocea: Update requires at least one field to change")
	}
	var out User
	return &out, s.http.requestJSON(ctx, "PATCH", "/users/me", nil, req, &out)
}

// Balance returns the user's available balance, in USD dollars.
func (s *UsersService) Balance(ctx context.Context) (*UsdBalance, error) {
	var out UsdBalance
	return &out, s.http.requestJSON(ctx, "GET", "/users/me/balance", nil, nil, &out)
}

// APIKeyStatus reports whether the account already has a key issued. It says
// nothing about the key itself: the backend stores only a hash.
func (s *UsersService) APIKeyStatus(ctx context.Context) (*APIKeyStatus, error) {
	var out APIKeyStatus
	return &out, s.http.requestJSON(ctx, "GET", "/users/me/api-key/status", nil, nil, &out)
}

// CreateAPIKey issues a new API key and returns it.
//
// This is the only time the key is readable: only its hash is stored, so a
// lost key cannot be recovered, only replaced. Creating one replaces any
// previous key.
func (s *UsersService) CreateAPIKey(ctx context.Context) (*APIKeyCreated, error) {
	var out APIKeyCreated
	return &out, s.http.requestJSON(ctx, "POST", "/users/me/api-key", nil, nil, &out)
}

// DeleteAPIKey revokes the current API key.
func (s *UsersService) DeleteAPIKey(ctx context.Context) (string, error) {
	var out struct {
		Message string `json:"message"`
	}
	err := s.http.requestJSON(ctx, "DELETE", "/users/me/api-key", nil, nil, &out)
	return out.Message, err
}

// DeleteAccount deletes the account. The remaining balance is lost and cannot
// be recovered.
func (s *UsersService) DeleteAccount(ctx context.Context) error {
	return s.http.requestJSON(ctx, "DELETE", "/users/me", nil, nil, nil)
}
