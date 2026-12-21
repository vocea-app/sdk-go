package vocea

import (
	"context"
	"net/http"
	"net/url"
)

// SpeechService agrupa Speech (voz: audio, transcripción, voces).
type SpeechService struct {
	Audios    *SpeechAudiosService
	Stt       *SpeechSttService
	Voices    *SpeechVoicesService
	Models    *SpeechModelsService
	Providers *SpeechProvidersService
	Countries *SpeechCountriesService
}

func newSpeechService(c *Client) *SpeechService {
	return &SpeechService{
		Audios:    &SpeechAudiosService{c: c},
		Stt:       &SpeechSttService{c: c},
		Voices:    &SpeechVoicesService{c: c},
		Models:    &SpeechModelsService{c: c},
		Providers: &SpeechProvidersService{c: c},
		Countries: &SpeechCountriesService{c: c},
	}
}

const speechProduct = "speech"

// SpeechAudiosService son los audios generados (speech:read, speech:generate).
type SpeechAudiosService struct{ c *Client }

// pageIter recorre un listado page + limit (Speech, cuenta): para cuando la
// página viene vacía o page × limit >= total.
func pageIter[T any](ctx context.Context, page, limit int, fetch func(ctx context.Context, page, limit int) (items []T, total, gotLimit int, err error)) *Iter[T] {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 100
	}
	return newIter(ctx, func(ctx context.Context) ([]T, bool, error) {
		items, total, gotLimit, err := fetch(ctx, page, limit)
		if err != nil {
			return nil, false, err
		}
		l := gotLimit
		if l <= 0 {
			l = limit
		}
		more := len(items) > 0 && page*l < total
		page++
		return items, more, nil
	})
}

// SpeechAudiosListParams: Page desde 1 (1), Limit de 1 a 100 (20); cero = no se
// envía.
type SpeechAudiosListParams struct {
	Page  int
	Limit int
}

func (p SpeechAudiosListParams) query() url.Values {
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "limit", p.Limit)
	return q
}

// Generate genera un audio (POST /audios/generate) y lo cobra en la billetera
// de la organización. El SDK comprueba antes, sin red, que se dé exactamente
// uno de VoiceID y ProviderVoiceID, que Speed esté entre 0,5 y 1,5 y los
// parámetros de calidad (errores que responden a ErrInvalidArgument).
//
// Speech no admite Idempotency-Key: tras un timeout con la petición ya enviada
// el SDK no repite, porque podría cobrar dos veces.
func (s *SpeechAudiosService) Generate(ctx context.Context, req SpeechGenerateAudioRequest, opts ...RequestOption) (*SpeechAudio, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var out SpeechAudio
	if err := s.c.callJSON(ctx, speechProduct, http.MethodPost, "/audios/generate", nil, req, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// List es una página de audios de la organización.
func (s *SpeechAudiosService) List(ctx context.Context, p SpeechAudiosListParams, opts ...RequestOption) (*SpeechAudioPage, error) {
	var out SpeechAudioPage
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/audios", p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas (Limit 100 si no se da).
func (s *SpeechAudiosService) ListAll(ctx context.Context, p SpeechAudiosListParams, opts ...RequestOption) *Iter[SpeechAudio] {
	return pageIter(ctx, p.Page, p.Limit, func(ctx context.Context, page, limit int) ([]SpeechAudio, int, int, error) {
		pg, err := s.List(ctx, SpeechAudiosListParams{Page: page, Limit: limit}, opts...)
		if err != nil {
			return nil, 0, 0, err
		}
		return pg.Items, pg.Total, pg.Limit, nil
	})
}

// Get es un audio.
func (s *SpeechAudiosService) Get(ctx context.Context, id string, opts ...RequestOption) (*SpeechAudio, error) {
	var out SpeechAudio
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, pathf("/audios/%s", id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Download descarga el audio (audio/mpeg). El llamador cierra Body. El timeout
// cubre solo hasta las cabeceras.
func (s *SpeechAudiosService) Download(ctx context.Context, id string, opts ...RequestOption) (*Download, error) {
	return s.c.callDownload(ctx, speechProduct, pathf("/audios/%s/download", id), nil, opts)
}

// Delete borra un audio (speech:generate).
func (s *SpeechAudiosService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.callJSON(ctx, speechProduct, http.MethodDelete, pathf("/audios/%s", id), nil, nil, nil, opts)
}
