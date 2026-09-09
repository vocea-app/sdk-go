package vocea

import (
	"context"
)

// ModelsService handles TTS model and language operations.
type ModelsService struct {
	http *httpClient
}

// List returns all active TTS models.
//
// The returned items carry ProviderID, which the detail endpoint does not
// send and which VoicesService.Clone requires: this listing is where those ids
// come from.
func (s *ModelsService) List(ctx context.Context) ([]TtsModelListItem, error) {
	var out []TtsModelListItem
	return out, s.http.requestJSON(ctx, "GET", "/tts-models", nil, nil, &out)
}

// Get returns a TTS model by ID.
func (s *ModelsService) Get(ctx context.Context, id string) (*TtsModel, error) {
	var out TtsModel
	return &out, s.http.requestJSON(ctx, "GET", pathf("/tts-models/%s", id), nil, nil, &out)
}

// Languages returns all languages in the full set (Minimax + ElevenLabs).
func (s *ModelsService) Languages(ctx context.Context) ([]TtsLanguage, error) {
	var out []TtsLanguage
	return out, s.http.requestJSON(ctx, "GET", "/tts-models/languages", nil, nil, &out)
}

// LiteLanguages returns languages in the reduced set (Inworld / standard tier).
func (s *ModelsService) LiteLanguages(ctx context.Context) ([]TtsLanguage, error) {
	var out []TtsLanguage
	return out, s.http.requestJSON(ctx, "GET", "/tts-models/languages/lite", nil, nil, &out)
}

// Config reports which language sets are enabled on this instance.
func (s *ModelsService) Config(ctx context.Context) (*TtsConfig, error) {
	var out TtsConfig
	return &out, s.http.requestJSON(ctx, "GET", "/tts-models/config", nil, nil, &out)
}
