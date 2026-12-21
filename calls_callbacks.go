package vocea

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

func jsonString(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CallsCallbacksService son las rellamadas y llamadas agendadas.
type CallsCallbacksService struct{ c *Client }

// CallsCallbacksListParams: From y To son fechas locales YYYY-MM-DD; Status es
// una lista (se envía separada por comas); Limit hasta 200.
type CallsCallbacksListParams struct {
	From       string
	To         string
	Status     []string
	Purpose    string
	CampaignID string
	CreatedBy  string
	Cursor     string
	Limit      int
}

func (p CallsCallbacksListParams) query() url.Values {
	q := url.Values{}
	setStr(q, "from", p.From)
	setStr(q, "to", p.To)
	if len(p.Status) > 0 {
		q.Set("status", strings.Join(p.Status, ","))
	}
	setStr(q, "purpose", p.Purpose)
	setStr(q, "campaign_id", p.CampaignID)
	setStr(q, "created_by", p.CreatedBy)
	setStr(q, "cursor", p.Cursor)
	setInt(q, "limit", p.Limit)
	return q
}

// List es una página de rellamadas (calls:read; con calls:transcripts.read trae
// también Note).
func (s *CallsCallbacksService) List(ctx context.Context, ws string, p CallsCallbacksListParams, opts ...RequestOption) (*CallsCallbackPage, error) {
	var out CallsCallbackPage
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/callbacks", ws), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas (Limit 200 si no se da).
func (s *CallsCallbacksService) ListAll(ctx context.Context, ws string, p CallsCallbacksListParams, opts ...RequestOption) *Iter[CallsCallback] {
	if p.Limit <= 0 {
		p.Limit = 200
	}
	return cursorIter(ctx, p.Cursor, func(ctx context.Context, cursor string) ([]CallsCallback, *string, error) {
		q := p
		q.Cursor = cursor
		pg, err := s.List(ctx, ws, q, opts...)
		if err != nil {
			return nil, nil, err
		}
		return pg.Items, pg.NextCursor, nil
	})
}

func (s *CallsCallbacksService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*CallsCallback, error) {
	var out CallsCallback
	if err := s.c.callJSON(ctx, callsProduct, method, path, nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get es una rellamada.
func (s *CallsCallbacksService) Get(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCallback, error) {
	return s.one(ctx, http.MethodGet, pathf("/workspaces/%s/callbacks/%s", ws, id), nil, opts)
}

// CallsCallbacksCreateParams agenda una rellamada a partir de una llamada.
// LocalDate es YYYY-MM-DD y LocalTime HH:MM, en el reloj de la persona; Note se
// corta a 200 caracteres.
type CallsCallbacksCreateParams struct {
	OriginCallID string `json:"origin_call_id"`
	LocalDate    string `json:"local_date"`
	LocalTime    string `json:"local_time"`
	Note         string `json:"note,omitempty"`
}

// Create agenda una rellamada (calls:write).
func (s *CallsCallbacksService) Create(ctx context.Context, ws string, p CallsCallbacksCreateParams, opts ...RequestOption) (*CallsCallback, error) {
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/callbacks", ws), p, opts)
}

// CallsCallbacksRescheduleParams es la nueva fecha y hora locales.
type CallsCallbacksRescheduleParams struct {
	LocalDate string `json:"local_date"`
	LocalTime string `json:"local_time"`
}

// Reschedule mueve una rellamada (calls:write).
func (s *CallsCallbacksService) Reschedule(ctx context.Context, ws, id string, p CallsCallbacksRescheduleParams, opts ...RequestOption) (*CallsCallback, error) {
	return s.one(ctx, http.MethodPatch, pathf("/workspaces/%s/callbacks/%s", ws, id), p, opts)
}

// CallsCallbacksCancelParams: Reason es handled, person_declined, wrong_number
// u other.
type CallsCallbacksCancelParams struct {
	Reason string `json:"reason,omitempty"`
}

// Cancel quita una rellamada (calls:write).
func (s *CallsCallbacksService) Cancel(ctx context.Context, ws, id string, p CallsCallbacksCancelParams, opts ...RequestOption) (*CallsCallback, error) {
	var body any
	if p.Reason != "" {
		body = p
	}
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/callbacks/%s/cancel", ws, id), body, opts)
}

// PendingBySchedule es lo que espera al horario, por motivo neutro (calls:read).
func (s *CallsCallbacksService) PendingBySchedule(ctx context.Context, ws string, opts ...RequestOption) (*CallsPendingBySchedule, error) {
	var out CallsPendingBySchedule
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/pending-by-schedule", ws), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsNotesService son las gestiones que dejan las llamadas. Es texto de la
// conversación: todas las rutas exigen calls:transcripts.read.
type CallsNotesService struct{ c *Client }

// CallsNotesListParams: Status es pending, resolved o dismissed; Limit hasta
// 200 (50).
type CallsNotesListParams struct {
	Status     string
	Reason     string
	CampaignID string
	Cursor     string
	Limit      int
}

func (p CallsNotesListParams) query() url.Values {
	q := url.Values{}
	setStr(q, "status", p.Status)
	setStr(q, "reason", p.Reason)
	setStr(q, "campaign_id", p.CampaignID)
	setStr(q, "cursor", p.Cursor)
	setInt(q, "limit", p.Limit)
	return q
}

// List es una página de gestiones.
func (s *CallsNotesService) List(ctx context.Context, ws string, p CallsNotesListParams, opts ...RequestOption) (*CallsNotePage, error) {
	var out CallsNotePage
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/notes", ws), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas (Limit 200 si no se da).
func (s *CallsNotesService) ListAll(ctx context.Context, ws string, p CallsNotesListParams, opts ...RequestOption) *Iter[CallsNote] {
	if p.Limit <= 0 {
		p.Limit = 200
	}
	return cursorIter(ctx, p.Cursor, func(ctx context.Context, cursor string) ([]CallsNote, *string, error) {
		q := p
		q.Cursor = cursor
		pg, err := s.List(ctx, ws, q, opts...)
		if err != nil {
			return nil, nil, err
		}
		return pg.Items, pg.NextCursor, nil
	})
}

// Get es una gestión.
func (s *CallsNotesService) Get(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsNote, error) {
	var out CallsNote
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/notes/%s", ws, id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
