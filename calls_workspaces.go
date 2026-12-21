package vocea

import (
	"context"
	"net/http"
	"net/url"
)

const callsProduct = "calls"

// CallsService agrupa Calls (llamadas telefónicas con agentes de voz). Casi todo
// cuelga de un espacio de trabajo: el primer argumento de esos métodos es su ID.
// Un ID de otra organización, inexistente o mal formado da el mismo 404
// workspace_not_found.
type CallsService struct {
	Templates  *CallsTemplatesService
	Countries  *CallsCountriesService
	Workspaces *CallsWorkspacesService
	Agents     *CallsAgentsService
	Voices     *CallsVoicesService
	Metrics    *CallsMetricsService
	CallerIDs  *CallsCallerIDsService
	Schedule   *CallsScheduleService
	Calls      *CallsCallsService
	Campaigns  *CallsCampaignsService
	Orders     *CallsOrdersService
	Imports    *CallsImportsService
	Callbacks  *CallsCallbacksService
	Notes      *CallsNotesService

	c *Client
}

func newCallsService(c *Client) *CallsService {
	return &CallsService{
		c:          c,
		Templates:  &CallsTemplatesService{c: c},
		Countries:  &CallsCountriesService{c: c},
		Workspaces: &CallsWorkspacesService{c: c},
		Agents:     &CallsAgentsService{c: c},
		Voices:     &CallsVoicesService{c: c},
		Metrics:    &CallsMetricsService{c: c},
		CallerIDs:  &CallsCallerIDsService{c: c},
		Schedule:   &CallsScheduleService{c: c},
		Calls:      &CallsCallsService{c: c},
		Campaigns:  &CallsCampaignsService{c: c},
		Orders:     &CallsOrdersService{c: c},
		Imports:    &CallsImportsService{c: c},
		Callbacks:  &CallsCallbacksService{c: c},
		Notes:      &CallsNotesService{c: c},
	}
}

// DataDeclaration es la declaración de datos vigente (GET /data-declaration);
// sirve cualquier ámbito calls:*. Su Version es la que exigen Orders.Create e
// Imports.Create.
func (s *CallsService) DataDeclaration(ctx context.Context, opts ...RequestOption) (*CallsDataDeclaration, error) {
	var out CallsDataDeclaration
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, "/data-declaration", nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsTemplatesService son las plantillas de agente (calls:read).
type CallsTemplatesService struct{ c *Client }

// List son las plantillas (de "templates").
func (s *CallsTemplatesService) List(ctx context.Context, opts ...RequestOption) ([]CallsTemplate, error) {
	return callList[CallsTemplate](ctx, s.c, callsProduct, "/templates", nil, "templates", opts)
}

// CallsCountriesService son los países con su precio por minuto (calls:read).
type CallsCountriesService struct{ c *Client }

// List son los países (de "countries").
func (s *CallsCountriesService) List(ctx context.Context, opts ...RequestOption) ([]CallsCountry, error) {
	return callList[CallsCountry](ctx, s.c, callsProduct, "/countries", nil, "countries", opts)
}

// CallsWorkspacesService son los espacios de trabajo de la organización de la
// clave (calls:read). Crearlos y configurarlos se hace en la web.
type CallsWorkspacesService struct{ c *Client }

// List son los espacios de trabajo (de "workspaces").
func (s *CallsWorkspacesService) List(ctx context.Context, opts ...RequestOption) ([]CallsWorkspaceSummary, error) {
	return callList[CallsWorkspaceSummary](ctx, s.c, callsProduct, "/workspaces", nil, "workspaces", opts)
}

// Get es un espacio de trabajo.
func (s *CallsWorkspacesService) Get(ctx context.Context, ws string, opts ...RequestOption) (*CallsWorkspace, error) {
	var out CallsWorkspace
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s", ws), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsAgentsService son los agentes de un espacio (calls:read para leer,
// calls:write para escribir).
type CallsAgentsService struct{ c *Client }

// List son los agentes del espacio (de "agents"; sin prompt).
func (s *CallsAgentsService) List(ctx context.Context, ws string, opts ...RequestOption) ([]CallsAgent, error) {
	return callList[CallsAgent](ctx, s.c, callsProduct, pathf("/workspaces/%s/agents", ws), nil, "agents", opts)
}

// Get es un agente (sin prompt).
func (s *CallsAgentsService) Get(ctx context.Context, ws, id string, opts ...RequestOption) (*CallsAgent, error) {
	var out CallsAgent
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/agents/%s", ws, id), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create crea un agente. La respuesta trae Prompt y SampleVariables.
func (s *CallsAgentsService) Create(ctx context.Context, ws string, body CallsAgentInput, opts ...RequestOption) (*CallsAgent, error) {
	var out CallsAgent
	if err := s.c.callJSON(ctx, callsProduct, http.MethodPost, pathf("/workspaces/%s/agents", ws), nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Replace reemplaza un agente: body va completo (PUT). La respuesta trae Prompt y
// SampleVariables.
func (s *CallsAgentsService) Replace(ctx context.Context, ws, id string, body CallsAgentInput, opts ...RequestOption) (*CallsAgent, error) {
	var out CallsAgent
	if err := s.c.callJSON(ctx, callsProduct, http.MethodPut, pathf("/workspaces/%s/agents/%s", ws, id), nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete borra un agente (409 agent_in_use si lo usa una campaña).
func (s *CallsAgentsService) Delete(ctx context.Context, ws, id string, opts ...RequestOption) error {
	return s.c.callJSON(ctx, callsProduct, http.MethodDelete, pathf("/workspaces/%s/agents/%s", ws, id), nil, nil, nil, opts)
}

// CallsVoicesService son las voces que un agente puede usar (calls:read).
type CallsVoicesService struct{ c *Client }

// List son las voces (de "voices").
func (s *CallsVoicesService) List(ctx context.Context, ws string, opts ...RequestOption) ([]CallsVoice, error) {
	return callList[CallsVoice](ctx, s.c, callsProduct, pathf("/workspaces/%s/voices", ws), nil, "voices", opts)
}

// CallsMetricsService es el informe del espacio (calls:read).
type CallsMetricsService struct{ c *Client }

// CallsMetricsGetParams: From y To son YYYY-MM-DD y TZ una zona IANA; por
// omisión los últimos 30 días en UTC (máximo 366 días).
type CallsMetricsGetParams struct {
	From string
	To   string
	TZ   string
}

// Get es el informe del periodo.
func (s *CallsMetricsService) Get(ctx context.Context, ws string, p CallsMetricsGetParams, opts ...RequestOption) (*CallsMetrics, error) {
	q := url.Values{}
	setStr(q, "from", p.From)
	setStr(q, "to", p.To)
	setStr(q, "tz", p.TZ)
	var out CallsMetrics
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/metrics", ws), q, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsCallerIDsService son los números que una llamada puede presentar
// (calls:read).
type CallsCallerIDsService struct{ c *Client }

// Get son los números y los márgenes de agenda.
func (s *CallsCallerIDsService) Get(ctx context.Context, ws string, opts ...RequestOption) (*CallsCallerIDs, error) {
	var out CallsCallerIDs
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/caller-ids", ws), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallsScheduleService es el horario de llamadas automáticas (calls:read).
type CallsScheduleService struct{ c *Client }

// Get es el horario del espacio y lo que significa ahora.
func (s *CallsScheduleService) Get(ctx context.Context, ws string, opts ...RequestOption) (*CallsCallSchedule, error) {
	var out CallsCallSchedule
	if err := s.c.callJSON(ctx, callsProduct, http.MethodGet, pathf("/workspaces/%s/call-schedule", ws), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
