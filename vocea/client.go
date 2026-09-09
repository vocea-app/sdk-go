// Package vocea provides an API client for the Vocea TTS/STT platform.
package vocea

const defaultBaseURL = "https://vocea.app/api/v1"

// Client is the entry point for the Vocea SDK.
type Client struct {
	Auth    *AuthService
	Voices  *VoicesService
	Audios  *AudiosService
	Stt     *SttService
	Models  *ModelsService
	Users   *UsersService
	Balance *BalanceService
}

// New creates a new Vocea API client authenticated with the given API key.
func New(apiKey string, opts ...Option) *Client {
	cfg := config{baseURL: defaultBaseURL}
	for _, o := range opts {
		o(&cfg)
	}
	h := newHTTPClient(apiKey, cfg.baseURL)
	return &Client{
		Auth:    &AuthService{http: h},
		Voices:  &VoicesService{http: h},
		Audios:  &AudiosService{http: h},
		Stt:     &SttService{http: h},
		Models:  &ModelsService{http: h},
		Users:   &UsersService{http: h},
		Balance: &BalanceService{http: h},
	}
}

type config struct {
	baseURL string
}

// Option configures the client.
type Option func(*config)

// WithBaseURL overrides the API base URL (useful for self-hosted instances).
func WithBaseURL(u string) Option {
	return func(c *config) { c.baseURL = u }
}
