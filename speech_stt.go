package vocea

import (
	"context"
	"net/http"
	"net/url"
)

// SpeechSttService es la transcripción de audio (speech:transcribe).
type SpeechSttService struct{ c *Client }

// SpeechSttTranscribeParams: Language es BCP-47; vacío no se envía y el
// servidor usa es-ES.
type SpeechSttTranscribeParams struct {
	Language string
}

// Transcribe transcribe un audio de hasta 10 MB (POST /stt/transcribe, parte
// "audio"). Sin nombre de archivo se envía como "audio". Speech detecta el
// formato por los bytes. Como no admite Idempotency-Key, no se repite tras
// enviarse.
func (s *SpeechSttService) Transcribe(ctx context.Context, audio File, p SpeechSttTranscribeParams, opts ...RequestOption) (*SpeechTranscribeResult, error) {
	q := url.Values{}
	setStr(q, "language", p.Language)
	form := &formSpec{files: []FormFile{{Field: "audio", File: audio.withDefaultName("audio")}}}
	var out SpeechTranscribeResult
	if err := s.c.callForm(ctx, speechProduct, http.MethodPost, "/stt/transcribe", q, form, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// SpeechSttListTranscriptionsParams: Page desde 1, Limit de 1 a 100 (20).
type SpeechSttListTranscriptionsParams struct {
	Page  int
	Limit int
}

func (p SpeechSttListTranscriptionsParams) query() url.Values {
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "limit", p.Limit)
	return q
}

// ListTranscriptions es una página de transcripciones.
func (s *SpeechSttService) ListTranscriptions(ctx context.Context, p SpeechSttListTranscriptionsParams, opts ...RequestOption) (*SpeechTranscriptionPage, error) {
	var out SpeechTranscriptionPage
	if err := s.c.callJSON(ctx, speechProduct, http.MethodGet, "/stt/transcriptions", p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTranscriptionsAll recorre todas las páginas.
func (s *SpeechSttService) ListTranscriptionsAll(ctx context.Context, p SpeechSttListTranscriptionsParams, opts ...RequestOption) *Iter[SpeechTranscription] {
	return pageIter(ctx, p.Page, p.Limit, func(ctx context.Context, page, limit int) ([]SpeechTranscription, int, int, error) {
		pg, err := s.ListTranscriptions(ctx, SpeechSttListTranscriptionsParams{Page: page, Limit: limit}, opts...)
		if err != nil {
			return nil, 0, 0, err
		}
		return pg.Items, pg.Total, pg.Limit, nil
	})
}

// DeleteTranscription borra una transcripción.
func (s *SpeechSttService) DeleteTranscription(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.callJSON(ctx, speechProduct, http.MethodDelete, pathf("/stt/transcriptions/%s", id), nil, nil, nil, opts)
}
