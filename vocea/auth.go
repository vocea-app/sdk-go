package vocea

import "context"

// AuthService covers the account lifecycle: signing up, signing in and
// recovering access.
//
// These are the only calls that work without an API key, which is the point:
// Register and Login are how an application gets to the credentials the rest
// of the SDK needs. Pass any key (or an empty string) to New when you are only
// going to use this service.
type AuthService struct {
	http *httpClient
}

// Register creates an account. The API replies with a confirmation message,
// not with a session: the address has to be verified before logging in.
//
// Set req.AcceptTerms to true only when the person signing up has accepted
// Vocea's Terms of Service and Privacy Policy; the SDK never does it for them.
// When the API requires acceptance and it is missing, the call fails with an
// *APIError (400/422) whose message is the server's.
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (string, error) {
	var out struct {
		Message string `json:"message"`
	}
	err := s.http.requestJSON(ctx, "POST", "/auth/register", nil, req, &out)
	return out.Message, err
}

// Login exchanges credentials for an access token and the user's profile.
func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	var out LoginResponse
	body := LoginRequest{Email: email, Password: password}
	return &out, s.http.requestJSON(ctx, "POST", "/auth/login", nil, body, &out)
}

// VerifyEmail confirms an address with the token from the verification email.
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	return s.http.requestJSON(ctx, "POST", "/auth/verify-email", nil,
		map[string]string{"token": token}, nil)
}

// ResendVerification sends the verification email again.
func (s *AuthService) ResendVerification(ctx context.Context, email string) error {
	return s.http.requestJSON(ctx, "POST", "/auth/resend-verification", nil,
		map[string]string{"email": email}, nil)
}

// ForgotPassword starts a password reset.
//
// It succeeds whether or not the address exists: telling them apart would let
// anyone check which emails are registered.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	return s.http.requestJSON(ctx, "POST", "/auth/forgot-password", nil,
		map[string]string{"email": email}, nil)
}

// ResetPassword sets a new password using the token from the reset email.
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	return s.http.requestJSON(ctx, "POST", "/auth/reset-password", nil,
		map[string]string{"token": token, "new_password": newPassword}, nil)
}

// Logout invalidates the current session on the server.
func (s *AuthService) Logout(ctx context.Context) error {
	return s.http.requestJSON(ctx, "POST", "/auth/logout", nil, nil, nil)
}
