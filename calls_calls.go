package vocea

import (
	"context"
	"net/http"
	"net/url"
)

// CallsCallsService son las llamadas de un espacio.
type CallsCallsService struct{ c *Client }

// CallsCallsListParams: Limit de 1 a 100 (25), Offset desde 0. La lista no
// admite filtros.
type CallsCallsListParams struct {
	Limit  int
	Offset int
}

func (p CallsCallsListParams) query() url.Values {
	q := url.Values{}
	setInt(q, "limit", p.Limit)
	setInt(q, "offset", p.Offset)
	return q
}

// List es una página del historial de llamadas (calls:read).
func (s *CallsCallsService) List(ctx context.Context, ws string, p CallsCallsListParams, opts ...RequestOption) (*CallsCallPage, error) {
	var out CallsCallPage
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/calls", ws), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll recorre el historial entero (Limit 100 si no se da).
func (s *CallsCallsService) ListAll(ctx context.Context, ws string, p CallsCallsListParams, opts ...RequestOption) *Iter[CallsCall] {
	limit, offset := p.Limit, p.Offset
	if limit <= 0 {
		limit = 100
	}
	return newIter(ctx, func(ctx context.Context) ([]CallsCall, bool, error) {
		pg, err := s.List(ctx, ws, CallsCallsListParams{Limit: limit, Offset: offset}, opts...)
		if err != nil {
			return nil, false, err
		}
		offset += limit
		more := len(pg.Calls) > 0 && pg.Offset+len(pg.Calls) < pg.Total
		return pg.Calls, more, nil
	})
}

// Get es una llamada. Con calls:read trae cómo fue; el texto de la conversación
// y los datos del comprador exigen además calls:transcripts.read.
func (s *CallsCallsService) Get(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCallDetail, error) {
	var out CallsCallDetail
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/calls/%s", ws, id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create lanza una llamada individual (calls:write). LLAMA A UNA PERSONA DE
// VERDAD y gasta saldo (retiene la duración máxima del agente). Authorized
// tiene que ser true y lo pone usted: es la confirmación de que la persona
// autorizó la llamada. Límite de 5 por minuto por persona que creó la clave.
//
// Lleva una Idempotency-Key: la que se dé con WithIdempotencyKey o una UUID v4
// generada, igual en todos los reintentos, y se devuelve en
// CallsCallCreated.IdempotencyKey. Replayed dice si la respuesta repite una
// llamada anterior con esa clave.
func (s *CallsCallsService) Create(ctx context.Context, ws string, body CallsCreateCallRequest, opts ...RequestOption) (*CallsCallCreated, error) {
	var out CallsCallCreated
	key, replayed, err := s.c.callIdempotent(ctx, callsProduct, pathf("/workspaces/%s/calls", ws), body, &out, opts)
	if err != nil {
		return nil, err
	}
	out.IdempotencyKey, out.Replayed = key, replayed
	return &out, nil
}

// Cancel cancela una llamada que todavía se puede cancelar (calls:write).
func (s *CallsCallsService) Cancel(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsCallCreated, error) {
	var out CallsCallCreated
	if err := s.c.callJSON(ctx, callsProduct, http.MethodPost, pathf("/workspaces/%s/calls/%s/cancel", ws, id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsCallsGetRecordingParams: Download pide el enlace de descarga
// (?download=1).
type CallsCallsGetRecordingParams struct {
	Download bool
}

// GetRecording devuelve un enlace firmado a la grabación (calls:recordings.read;
// 10 minutos por omisión), no el audio. El SDK no lo guarda.
//
// Pendiente en la API: hoy una clave recibe 403 forbidden en esta ruta aunque
// tenga el ámbito, porque entra al espacio como operador y el servicio de
// grabaciones solo acepta al dueño. El método queda listo para cuando se
// arregle del lado del servidor.
func (s *CallsCallsService) GetRecording(ctx context.Context, ws, id string, p CallsCallsGetRecordingParams, opts ...RequestOption) (*CallsRecordingLink, error) {
	q := url.Values{}
	if p.Download {
		q.Set("download", "1")
	}
	var out CallsRecordingLink
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/calls/%s/recording", ws, id), q, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
