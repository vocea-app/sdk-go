package vocea

import (
	"context"
	"net/http"
)

// SpeechModelsService son los modelos de voz y sus idiomas.
type SpeechModelsService struct{ c *Client }

// List son los modelos activos; con clave, el precio es el de la organización.
func (s *SpeechModelsService) List(ctx context.Context, opts ...RequestOption) ([]SpeechTTSModelListItem, error) {
	return callList[SpeechTTSModelListItem](ctx, s.c, speechProduct, "/tts-models", nil, "", opts)
}

// Get es el detalle de un modelo (ruta pública).
func (s *SpeechModelsService) Get(ctx context.Context, id string, opts ...RequestOption) (*SpeechTTSModel, error) {
	var out SpeechTTSModel
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, pathf("/tts-models/%s", id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Languages son los idiomas del modo completo (ruta pública).
func (s *SpeechModelsService) Languages(ctx context.Context, opts ...RequestOption) ([]SpeechLanguage, error) {
	return callList[SpeechLanguage](ctx, s.c, speechProduct, "/tts-models/languages", nil, "", opts)
}

// LiteLanguages son los idiomas del modo lite (ruta pública).
func (s *SpeechModelsService) LiteLanguages(ctx context.Context, opts ...RequestOption) ([]SpeechLanguage, error) {
	return callList[SpeechLanguage](ctx, s.c, speechProduct, "/tts-models/languages/lite", nil, "", opts)
}

// Config dice qué modos hay activos (ruta pública).
func (s *SpeechModelsService) Config(ctx context.Context, opts ...RequestOption) (*SpeechTTSConfig, error) {
	var out SpeechTTSConfig
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/tts-models/config", nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
