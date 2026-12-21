package vocea

import (
	"context"
	"net/http"
	"net/url"
)

// cursorIter recorre un listado por cursor: sigue mientras la página traiga un
// next_cursor.
func cursorIter[T any](ctx context.Context, cursor string, fetch func(ctx context.Context, cursor string) (items []T, next *string, err error)) *Iter[T] {
	return newIter(ctx, func(ctx context.Context) ([]T, bool, error) {
		items, next, err := fetch(ctx, cursor)
		if err != nil {
			return nil, false, err
		}
		if next == nil || *next == "" {
			return items, false, nil
		}
		cursor = *next
		return items, true, nil
	})
}

// CallsCampaignsService son las campañas de un espacio.
type CallsCampaignsService struct{ c *Client }

// CallsCampaignsListParams: Status es draft, scheduled, running, paused,
// completed o cancelled; Limit hasta 200 (50).
type CallsCampaignsListParams struct {
	Status string
	Cursor string
	Limit  int
}

func (p CallsCampaignsListParams) query() url.Values {
	q := url.Values{}
	setStr(q, "status", p.Status)
	setStr(q, "cursor", p.Cursor)
	setInt(q, "limit", p.Limit)
	return q
}

// List es una página de campañas (calls:read).
func (s *CallsCampaignsService) List(ctx context.Context, ws string, p CallsCampaignsListParams, opts ...RequestOption) (*CallsCampaignPage, error) {
	var out CallsCampaignPage
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/campaigns", ws), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas (Limit 200 si no se da).
func (s *CallsCampaignsService) ListAll(ctx context.Context, ws string, p CallsCampaignsListParams, opts ...RequestOption) *Iter[CallsCampaign] {
	if p.Limit <= 0 {
		p.Limit = 200
	}
	return cursorIter(ctx, p.Cursor, func(ctx context.Context, cursor string) ([]CallsCampaign, *string, error) {
		q := p
		q.Cursor = cursor
		pg, err := s.List(ctx, ws, q, opts...)
		if err != nil {
			return nil, nil, err
		}
		return pg.Campaigns, pg.NextCursor, nil
	})
}

func (s *CallsCampaignsService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*CallsCampaign, error) {
	var out CallsCampaign
	if err := s.c.callJSON(ctx, callsProduct, method, path, nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get es una campaña, con su avance (Progress) y el estado del horario.
func (s *CallsCampaignsService) Get(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodGet, pathf("/workspaces/%s/campaigns/%s", ws, id), nil, opts)
}

// Create crea una campaña en borrador (calls:write). Name y AgentID son
// obligatorios.
func (s *CallsCampaignsService) Create(ctx context.Context, ws string, body CallsCampaignInput, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/campaigns", ws), body, opts)
}

// Update cambia una campaña (PATCH, parcial; calls:write). Un cuerpo vacío da
// 422 empty_patch.
func (s *CallsCampaignsService) Update(ctx context.Context, ws, id string, body CallsCampaignInput, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodPatch, pathf("/workspaces/%s/campaigns/%s", ws, id), body, opts)
}

// Delete borra una campaña (calls:write).
func (s *CallsCampaignsService) Delete(ctx context.Context, ws, id string, opts ...RequestOption) error {
	return s.c.callJSON(ctx, callsProduct, http.MethodDelete, pathf("/workspaces/%s/campaigns/%s", ws, id), nil, nil, nil, opts)
}

// CallsCampaignsStartParams: StartAt (RFC 3339, hasta 30 días) programa el
// arranque; vacío arranca ya.
type CallsCampaignsStartParams struct {
	StartAt string
}

// Start arranca la campaña (calls:write). GASTA SALDO: empieza a llamar.
func (s *CallsCampaignsService) Start(ctx context.Context, ws, id string, p CallsCampaignsStartParams, opts ...RequestOption) (*CallsCampaign, error) {
	var body any
	if p.StartAt != "" {
		body = struct {
			StartAt string `json:"start_at"`
		}{p.StartAt}
	}
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/campaigns/%s/start", ws, id), body, opts)
}

// Pause pausa la campaña (calls:write).
func (s *CallsCampaignsService) Pause(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/campaigns/%s/pause", ws, id), nil, opts)
}

// Resume reanuda la campaña (calls:write). GASTA SALDO.
func (s *CallsCampaignsService) Resume(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/campaigns/%s/resume", ws, id), nil, opts)
}

// Cancel cancela la campaña (calls:write).
func (s *CallsCampaignsService) Cancel(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCampaign, error) {
	return s.one(ctx, http.MethodPost, pathf("/workspaces/%s/campaigns/%s/cancel", ws, id), nil, opts)
}

// Progress es el avance de la campaña (calls:read).
func (s *CallsCampaignsService) Progress(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCampaignProgress, error) {
	var out CallsCampaignProgress
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/campaigns/%s/progress", ws, id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsOrdersService son los pedidos de una campaña.
type CallsOrdersService struct{ c *Client }

// Create añade de 1 a 500 pedidos a una campaña (calls:write; cuerpo hasta 4
// MiB). Exige la declaración de datos con la versión vigente de
// Calls.DataDeclaration: el SDK no la rellena (D9). No llama a nadie mientras la
// campaña no esté en marcha.
//
// Lleva una Idempotency-Key (la dada con WithIdempotencyKey o una UUID v4
// generada, igual en los reintentos), devuelta en IdempotencyKey; Replayed viene
// de la API y de la cabecera Idempotency-Replayed.
func (s *CallsOrdersService) Create(ctx context.Context, ws, campaignID string, body CallsCreateOrdersRequest, opts ...RequestOption) (*CallsCreateOrdersResult, error) {
	var out CallsCreateOrdersResult
	key, replayed, err := s.c.callIdempotent(ctx, callsProduct, pathf("/workspaces/%s/campaigns/%s/orders", ws, campaignID), body, &out, opts)
	if err != nil {
		return nil, err
	}
	out.IdempotencyKey = key
	out.Replayed = out.Replayed || replayed
	return &out, nil
}

// CallsOrdersListParams: Limit hasta 200 (50).
type CallsOrdersListParams struct {
	Status  string
	Outcome string
	Q       string
	Cursor  string
	Limit   int
}

func (p CallsOrdersListParams) query() url.Values {
	q := url.Values{}
	setStr(q, "status", p.Status)
	setStr(q, "outcome", p.Outcome)
	setStr(q, "q", p.Q)
	setStr(q, "cursor", p.Cursor)
	setInt(q, "limit", p.Limit)
	return q
}

// List es una página de pedidos (calls:read).
func (s *CallsOrdersService) List(ctx context.Context, ws, campaignID string, p CallsOrdersListParams, opts ...RequestOption) (*CallsOrderPage, error) {
	var out CallsOrderPage
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/campaigns/%s/orders", ws, campaignID), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre todas las páginas (Limit 200 si no se da).
func (s *CallsOrdersService) ListAll(ctx context.Context, ws, campaignID string, p CallsOrdersListParams, opts ...RequestOption) *Iter[CallsOrder] {
	if p.Limit <= 0 {
		p.Limit = 200
	}
	return cursorIter(ctx, p.Cursor, func(ctx context.Context, cursor string) ([]CallsOrder, *string, error) {
		q := p
		q.Cursor = cursor
		pg, err := s.List(ctx, ws, campaignID, q, opts...)
		if err != nil {
			return nil, nil, err
		}
		return pg.Orders, pg.NextCursor, nil
	})
}

// Get es un pedido con sus intentos (calls:read; con calls:transcripts.read
// trae además Variables y Notes).
func (s *CallsOrdersService) Get(ctx context.Context, ws, campaignID, orderID string, opts ...RequestOption) (*CallsOrderDetail, error) {
	var out CallsOrderDetail
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/campaigns/%s/orders/%s", ws, campaignID, orderID), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsImportsService son las importaciones de CSV a una campaña.
type CallsImportsService struct{ c *Client }

// CallsImportsCreateParams: File es el CSV (hasta 5 MiB y 50 000 filas);
// Mapping dice qué cabecera es cada dato; DataDeclaration es la declaración de
// datos que aceptó la persona (D9: el SDK no la rellena).
type CallsImportsCreateParams struct {
	File            File
	Mapping         *CallsImportMapping
	DataDeclaration CallsDataDeclarationAcceptance
}

// Create sube un CSV a la campaña (calls:write; 202). Sin Idempotency-Key: no se
// repite tras enviarse. Con 3 importaciones pendientes, 429 too_many_imports.
func (s *CallsImportsService) Create(ctx context.Context, ws, campaignID string, p CallsImportsCreateParams, opts ...RequestOption) (*CallsImport, error) {
	if p.File.Reader == nil {
		return nil, argErr("File necesita un Reader")
	}
	decl, err := jsonString(p.DataDeclaration)
	if err != nil {
		return nil, err
	}
	fields := map[string][]string{"data_declaration": {decl}}
	if p.Mapping != nil {
		m, err := jsonString(p.Mapping)
		if err != nil {
			return nil, err
		}
		fields["mapping"] = []string{m}
	}
	form := &formSpec{fields: fields, files: []FormFile{{Field: "file", File: p.File.withDefaultName("import.csv")}}}
	var out CallsImport
	if err := s.c.callForm(ctx, callsProduct, http.MethodPost, pathf("/workspaces/%s/campaigns/%s/import", ws, campaignID), nil, form, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsImportsListParams: Limit hasta 200 (20).
type CallsImportsListParams struct {
	Limit int
}

// List son las importaciones recientes de la campaña (de "imports").
func (s *CallsImportsService) List(ctx context.Context, ws, campaignID string, p CallsImportsListParams, opts ...RequestOption) ([]CallsImport, error) {
	q := url.Values{}
	setInt(q, "limit", p.Limit)
	return callList[CallsImport](ctx, s.c, callsProduct, pathf("/workspaces/%s/campaigns/%s/import", ws, campaignID), q, "imports", opts)
}

// Get es una importación.
func (s *CallsImportsService) Get(ctx context.Context, ws, campaignID, batchID string, opts ...RequestOption) (*CallsImport, error) {
	var out CallsImport
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/campaigns/%s/import/%s", ws, campaignID, batchID), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
