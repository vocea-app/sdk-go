package vocea

import (
	"context"
	"net/http"
	"net/url"
)

// SpeechVoicesService son las voces: propias, públicas y del catálogo de
// proveedores.
type SpeechVoicesService struct{ c *Client }

// SpeechVoicesListParams: Page desde 1, Limit de 1 a 100 (20).
type SpeechVoicesListParams struct {
	Page  int
	Limit int
}

func (p SpeechVoicesListParams) query() url.Values {
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "limit", p.Limit)
	return q
}

// List son las voces de la organización (las favoritas primero).
func (s *SpeechVoicesService) List(ctx context.Context, p SpeechVoicesListParams, opts ...RequestOption) (*SpeechVoicePage, error) {
	var out SpeechVoicePage
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/voices", p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas de List.
func (s *SpeechVoicesService) ListAll(ctx context.Context, p SpeechVoicesListParams, opts ...RequestOption) *Iter[SpeechVoice] {
	return pageIter(ctx, p.Page, p.Limit, func(ctx context.Context, page, limit int) ([]SpeechVoice, int, int, error) {
		pg, err := s.List(ctx, SpeechVoicesListParams{Page: page, Limit: limit}, opts...)
		if err != nil {
			return nil, 0, 0, err
		}
		return pg.Items, pg.Total, pg.Limit, nil
	})
}

// SpeechVoicesListPublicParams: AgeRange es young, adult o senior.
type SpeechVoicesListPublicParams struct {
	Page      int
	Limit     int
	CountryID string
	RegionID  string
	AgeRange  string
}

func (p SpeechVoicesListPublicParams) query() url.Values {
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "limit", p.Limit)
	setStr(q, "countryId", p.CountryID)
	setStr(q, "regionId", p.RegionID)
	setStr(q, "ageRange", p.AgeRange)
	return q
}

// ListPublic son las voces públicas.
func (s *SpeechVoicesService) ListPublic(ctx context.Context, p SpeechVoicesListPublicParams, opts ...RequestOption) (*SpeechVoicePage, error) {
	var out SpeechVoicePage
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/voices/public", p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPublicAll recorre todas las páginas de ListPublic.
func (s *SpeechVoicesService) ListPublicAll(ctx context.Context, p SpeechVoicesListPublicParams, opts ...RequestOption) *Iter[SpeechVoice] {
	return pageIter(ctx, p.Page, p.Limit, func(ctx context.Context, page, limit int) ([]SpeechVoice, int, int, error) {
		q := p
		q.Page, q.Limit = page, limit
		pg, err := s.ListPublic(ctx, q, opts...)
		if err != nil {
			return nil, 0, 0, err
		}
		return pg.Items, pg.Total, pg.Limit, nil
	})
}

// SpeechVoicesExploreParams: Gender es male, female o neutral; Limit de 1 a 100
// (50).
type SpeechVoicesExploreParams struct {
	LanguageCode string
	Gender       string
	ProviderID   string
	Page         int
	Limit        int
}

func (p SpeechVoicesExploreParams) query() url.Values {
	q := url.Values{}
	setStr(q, "languageCode", p.LanguageCode)
	setStr(q, "gender", p.Gender)
	setStr(q, "providerId", p.ProviderID)
	setInt(q, "page", p.Page)
	setInt(q, "limit", p.Limit)
	return q
}

// Explore recorre el catálogo de voces de los proveedores. El ID de los
// elementos con Source "provider" es el ProviderVoiceID de Audios.Generate.
func (s *SpeechVoicesService) Explore(ctx context.Context, p SpeechVoicesExploreParams, opts ...RequestOption) (*SpeechExplorePage, error) {
	var out SpeechExplorePage
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/voices/explore", p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ExploreAll recorre todas las páginas de Explore.
func (s *SpeechVoicesService) ExploreAll(ctx context.Context, p SpeechVoicesExploreParams, opts ...RequestOption) *Iter[SpeechExploreVoice] {
	return pageIter(ctx, p.Page, p.Limit, func(ctx context.Context, page, limit int) ([]SpeechExploreVoice, int, int, error) {
		q := p
		q.Page, q.Limit = page, limit
		pg, err := s.Explore(ctx, q, opts...)
		if err != nil {
			return nil, 0, 0, err
		}
		return pg.Items, pg.Total, pg.Limit, nil
	})
}

// Get es una voz.
func (s *SpeechVoicesService) Get(ctx context.Context, id string, opts ...RequestOption) (*SpeechVoice, error) {
	var out SpeechVoice
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, pathf("/voices/%s", id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// SpeechVoicesSampleParams: ProviderID elige el proveedor de la muestra.
type SpeechVoicesSampleParams struct {
	ProviderID string
}

// Sample descarga la muestra de una voz. El llamador cierra Body.
func (s *SpeechVoicesService) Sample(ctx context.Context, id string, p SpeechVoicesSampleParams, opts ...RequestOption) (*Download, error) {
	q := url.Values{}
	setStr(q, "providerId", p.ProviderID)
	return s.c.callDownload(ctx, speechProduct, pathf("/voices/%s/sample", id), q, opts)
}

// SpeechCloneVoiceRequest es la petición de clonado (multipart). Clonar es
// gratis. Una organización en prueba (que nunca recargó) recibe 402
// TRIAL_VOICE_LIMIT_REACHED al pasar del cupo y clona solo en el primer
// proveedor.
type SpeechCloneVoiceRequest struct {
	Name string
	// AudioSample son de 1 a 20 archivos (audio o vídeo; duración total de 10 s
	// a 5 min).
	AudioSample []File
	// ProviderIDs son los proveedores donde clonar (Providers.List); al menos
	// uno. Viajan como partes repetidas providerIds.
	ProviderIDs  []string
	SampleText   string
	LanguageCode string
}

// Clone clona una voz (POST /voices/clone). La respuesta trae Warnings. Sin
// Idempotency-Key: no se repite tras enviarse.
func (s *SpeechVoicesService) Clone(ctx context.Context, req SpeechCloneVoiceRequest, opts ...RequestOption) (*SpeechVoice, error) {
	if req.Name == "" {
		return nil, argErr("Name es obligatorio")
	}
	if len(req.AudioSample) == 0 {
		return nil, argErr("AudioSample necesita al menos un archivo")
	}
	if len(req.ProviderIDs) == 0 {
		return nil, argErr("ProviderIDs necesita al menos un proveedor")
	}
	fields := map[string][]string{"name": {req.Name}, "providerIds": req.ProviderIDs}
	if req.SampleText != "" {
		fields["sample_text"] = []string{req.SampleText}
	}
	if req.LanguageCode != "" {
		fields["language_code"] = []string{req.LanguageCode}
	}
	form := &formSpec{fields: fields}
	for _, f := range req.AudioSample {
		form.files = append(form.files, FormFile{Field: "audio_sample", File: f.withDefaultName("audio_sample")})
	}
	var out SpeechVoice
	if err := s.c.callForm(ctx, speechProduct, http.MethodPost, "/voices/clone", nil, form, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// SpeechVoicesUpdateParams renombra la voz.
type SpeechVoicesUpdateParams struct {
	Name string `json:"name"`
}

// Update renombra una voz (PATCH /voices/{id}). Con clave, solo las voces que
// creó quien creó la clave; otra da 403 FORBIDDEN.
func (s *SpeechVoicesService) Update(ctx context.Context, id string, p SpeechVoicesUpdateParams, opts ...RequestOption) (*SpeechVoice, error) {
	var out SpeechVoice
	if err := s.c.callJSON(ctx, speechProduct, http.MethodPatch, pathf("/voices/%s", id), nil, p, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// SpeechVoicesUpdateMetadataParams es el cuerpo de UpdateMetadata (camelCase en
// el cable). Lo vacío no se envía. AgeRange es young, adult o senior.
type SpeechVoicesUpdateMetadataParams struct {
	CountryID      string `json:"countryId,omitempty"`
	RegionID       string `json:"regionId,omitempty"`
	AgeRange       string `json:"ageRange,omitempty"`
	NewCountryName string `json:"newCountryName,omitempty"`
	NewRegionName  string `json:"newRegionName,omitempty"`
}

// UpdateMetadata cambia país, región y rango de edad de una voz.
func (s *SpeechVoicesService) UpdateMetadata(ctx context.Context, id string, p SpeechVoicesUpdateMetadataParams, opts ...RequestOption) (*SpeechVoice, error) {
	var out SpeechVoice
	if err := s.c.callJSON(ctx, speechProduct, http.MethodPatch, pathf("/voices/%s/metadata", id), nil, p, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateProviders activa o desactiva la voz por proveedor: mapa del id del
// proveedor a activo.
func (s *SpeechVoicesService) UpdateProviders(ctx context.Context, id string, providers map[string]bool, opts ...RequestOption) (*SpeechVoice, error) {
	body := struct {
		Providers map[string]bool `json:"providers"`
	}{providers}
	var out SpeechVoice
	if err := s.c.callJSON(ctx, speechProduct, http.MethodPatch, pathf("/voices/%s/providers", id), nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToggleFavorite alterna el favorito de la voz.
func (s *SpeechVoicesService) ToggleFavorite(ctx context.Context, id string, opts ...RequestOption) (*SpeechFavoriteResult, error) {
	var out SpeechFavoriteResult
	if err := s.c.callJSON(ctx, speechProduct, http.MethodPost, pathf("/voices/%s/favorite", id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete borra una voz.
func (s *SpeechVoicesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.callJSON(ctx, speechProduct, http.MethodDelete, pathf("/voices/%s", id), nil, nil, nil, opts)
}
