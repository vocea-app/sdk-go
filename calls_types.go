package vocea

import "encoding/json"

// Los modelos de Calls siguen el cable (snake_case). Una clave recibe solo los
// campos de la lista blanca de su ámbito: lo que el modelo declara y no llegó
// queda en su valor cero. Lo anidado que el SDK no tipa va como mapa libre y
// está entero en Raw.

// CallsDataDeclaration es la declaración de datos vigente: su versión es la que
// exige Orders.Create y Imports.Create. El SDK nunca la acepta por la persona.
type CallsDataDeclaration struct {
	Version string          `json:"version"`
	Text    string          `json:"text"`
	Raw     json.RawMessage `json:"-"`
}

// CallsDataDeclarationAcceptance es la confirmación de que la persona aceptó la
// declaración de datos (D9): Accepted true y la Version vigente.
type CallsDataDeclarationAcceptance struct {
	Accepted bool   `json:"accepted"`
	Version  string `json:"version"`
}

// CallsTemplate es una plantilla de agente.
type CallsTemplate struct {
	ID    string          `json:"id"`
	Title string          `json:"title"`
	Raw   json.RawMessage `json:"-"`
}

// CallsCountry es un país donde se puede llamar. PricePerMinUSD es una cadena
// decimal.
type CallsCountry struct {
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	DialPrefix     string          `json:"dial_prefix"`
	PricePerMinUSD string          `json:"price_per_min_usd"`
	Raw            json.RawMessage `json:"-"`
}

// CallsCountryRef es el país de un espacio de trabajo.
type CallsCountryRef struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	DialPrefix string `json:"dial_prefix"`
}

// CallsWorkspace es un espacio de trabajo.
type CallsWorkspace struct {
	ID                     string          `json:"id"`
	Name                   string          `json:"name"`
	Status                 string          `json:"status"`
	Active                 bool            `json:"active"`
	CallerID               *string         `json:"caller_id"`
	CreatedAt              string          `json:"created_at"`
	Country                CallsCountryRef `json:"country"`
	RecordingEnabled       bool            `json:"recording_enabled"`
	RecordingRetentionDays int             `json:"recording_retention_days"`
	HumanCallMaxMinutes    int             `json:"human_call_max_minutes"`
	Raw                    json.RawMessage `json:"-"`
}

// CallsWorkspaceSummary es un espacio de la lista: el mismo más sus cuentas.
type CallsWorkspaceSummary struct {
	CallsWorkspace
	AgentCount int `json:"agent_count"`
	CallCount  int `json:"call_count"`
}

// CallsCaptureField es un dato que el agente captura durante la llamada.
type CallsCaptureField struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// CallsAnalysisField es un valor que el análisis posterior rellena en cada
// llamada. Type es text, bool o enum.
type CallsAnalysisField struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Options     []string `json:"options"`
}

// CallsAgent es un agente. Prompt y SampleVariables solo vienen al escribir
// (Create y Replace).
type CallsAgent struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	VoiceID         string               `json:"voice_id"`
	BackupVoiceID   *string              `json:"backup_voice_id"`
	Tools           []string             `json:"tools"`
	MaxDurationS    int                  `json:"max_duration_s"`
	SpeakingRate    float64              `json:"speaking_rate"`
	CaptureFields   []CallsCaptureField  `json:"capture_fields"`
	AnalysisFields  []CallsAnalysisField `json:"analysis_fields"`
	TemplateID      *string              `json:"template_id"`
	Purpose         string               `json:"purpose"`
	CreatedAt       string               `json:"created_at"`
	UpdatedAt       string               `json:"updated_at"`
	Prompt          string               `json:"prompt,omitempty"`
	SampleVariables map[string]string    `json:"sample_variables,omitempty"`
	Raw             json.RawMessage      `json:"-"`
}

// CallsAgentInput es el cuerpo de Agents.Create y Agents.Replace (en Replace va
// completo: reemplaza). Lo vacío no se envía: Calls rechaza campos desconocidos
// y el SDK no manda nada que usted no puso.
//
// El tipo no tiene variable_settings a propósito: una clave que lo manda recibe
// 403 owner_only.
type CallsAgentInput struct {
	// Name va de 1 a 120 caracteres.
	Name string `json:"name"`
	// Prompt hasta 20 000 caracteres.
	Prompt  string `json:"prompt,omitempty"`
	VoiceID string `json:"voice_id"`
	// BackupVoiceID: vacío = sin respaldo.
	BackupVoiceID *string `json:"backup_voice_id,omitempty"`
	// Tools: confirmar_pedido, modificar_dato, cancelar_pedido, colgar,
	// transferir_a_asesor.
	Tools []string `json:"tools,omitempty"`
	// SampleVariables: hasta 50; clave ^[a-z_][a-z0-9_]{0,63}$; valor hasta
	// 2000 caracteres.
	SampleVariables map[string]string `json:"sample_variables,omitempty"`
	// MaxDurationS: 0 = 300; de 10 a 3600.
	MaxDurationS int `json:"max_duration_s,omitempty"`
	// SpeakingRate: 0 = 1,0; de 0,5 a 1,5.
	SpeakingRate float64 `json:"speaking_rate,omitempty"`
	// CaptureFields hasta 20; AnalysisFields hasta 10.
	CaptureFields  []CallsCaptureField  `json:"capture_fields,omitempty"`
	AnalysisFields []CallsAnalysisField `json:"analysis_fields,omitempty"`
	TemplateID     *string              `json:"template_id,omitempty"`
}

// CallsVoice es una voz disponible para los agentes. Kind es own, catalog o
// public.
type CallsVoice struct {
	ID          string          `json:"id"`
	Kind        string          `json:"kind"`
	Name        string          `json:"name"`
	Language    string          `json:"language,omitempty"`
	Gender      string          `json:"gender,omitempty"`
	Description string          `json:"description,omitempty"`
	LegacyID    string          `json:"legacy_id,omitempty"`
	Raw         json.RawMessage `json:"-"`
}

// CallsMetrics es el informe del espacio de trabajo (conteos, promedios y
// motivos neutros; nada del texto de ninguna llamada).
type CallsMetrics struct {
	From             string          `json:"from"`
	To               string          `json:"to"`
	TZ               string          `json:"tz"`
	Totals           map[string]any  `json:"totals"`
	ByPurpose        []any           `json:"by_purpose"`
	ByDay            []any           `json:"by_day"`
	ShortfallReasons []any           `json:"shortfall_reasons"`
	ChangedData      []any           `json:"changed_data"`
	Captures         []any           `json:"captures"`
	Transfers        map[string]any  `json:"transfers"`
	Raw              json.RawMessage `json:"-"`
}

// CallsCallerIDNumber es un número de la plataforma que una llamada puede
// presentar.
type CallsCallerIDNumber struct {
	ID   string `json:"id"`
	E164 string `json:"e164"`
}

// CallsCallerIDs son los números que una llamada puede presentar.
type CallsCallerIDs struct {
	Numbers           []CallsCallerIDNumber `json:"numbers"`
	WorkspaceCallerID *string               `json:"workspace_caller_id"`
	Scheduling        map[string]any        `json:"scheduling"`
	Raw               json.RawMessage       `json:"-"`
}

// CallsScheduleSlot es una franja de días y horas.
type CallsScheduleSlot struct {
	Days []string `json:"days"`
	From string   `json:"from"`
	To   string   `json:"to"`
}

// CallsScheduleWindow es el horario propio del espacio de trabajo.
type CallsScheduleWindow struct {
	Slots []CallsScheduleSlot `json:"slots"`
}

// CallsCallSchedule es el horario de llamadas automáticas del espacio.
type CallsCallSchedule struct {
	Schedule          *CallsScheduleWindow `json:"schedule"`
	EffectiveSchedule map[string]any       `json:"effective_schedule"`
	Source            string               `json:"source"`
	CountryCode       string               `json:"country_code"`
	CountryName       string               `json:"country_name"`
	Timezone          string               `json:"timezone"`
	Now               string               `json:"now"`
	ScheduleOpenNow   bool                 `json:"schedule_open_now"`
	NextOpenAt        *string              `json:"next_open_at"`
	NextOpenSpoken    *string              `json:"next_open_spoken"`
	NextOpenings      []any                `json:"next_openings"`
	UpcomingHolidays  []any                `json:"upcoming_holidays"`
	CountrySchedule   map[string]any       `json:"country_schedule"`
	Raw               json.RawMessage      `json:"-"`
}

// CallsCreatedBy es quién creó una llamada.
type CallsCreatedBy struct {
	UserID string  `json:"user_id"`
	Name   *string `json:"name,omitempty"`
	Email  string  `json:"email"`
}

// CallsCall es una llamada de la lista. Charge es una cadena decimal (null
// hasta que cierra); ToMasked solo viene en llamadas individuales.
type CallsCall struct {
	ID                 string          `json:"id"`
	AgentID            *string         `json:"agent_id"`
	AgentName          *string         `json:"agent_name"`
	Purpose            string          `json:"purpose"`
	Status             string          `json:"status"`
	Kind               string          `json:"kind"`
	Channel            string          `json:"channel"`
	EndReason          *string         `json:"end_reason"`
	Reason             *string         `json:"reason,omitempty"`
	Origin             *string         `json:"origin,omitempty"`
	OriginTechnical    bool            `json:"origin_technical,omitempty"`
	Cancellable        bool            `json:"cancellable"`
	ToMasked           *string         `json:"to_masked,omitempty"`
	Charge             *string         `json:"charge"`
	Contacted          *bool           `json:"contacted"`
	Outcome            *string         `json:"outcome"`
	OutcomePct         *int            `json:"outcome_pct"`
	FalseInterruptions int             `json:"false_interruptions"`
	TurnCount          int             `json:"turn_count"`
	CaptureCount       int             `json:"capture_count"`
	CaptureFilled      int             `json:"capture_filled"`
	RequiredMissing    int             `json:"required_missing"`
	DataChanged        int             `json:"data_changed"`
	Transferred        bool            `json:"transferred"`
	HandoffSeconds     int             `json:"handoff_seconds"`
	RetryNo            *int            `json:"retry_no,omitempty"`
	NextRetryAt        *string         `json:"next_retry_at,omitempty"`
	DialRound          *int            `json:"dial_round,omitempty"`
	DurationS          *float64        `json:"duration_s"`
	StartedAt          *string         `json:"started_at"`
	EndedAt            *string         `json:"ended_at"`
	CreatedAt          string          `json:"created_at"`
	HasRecording       bool            `json:"has_recording"`
	HasTranscript      bool            `json:"has_transcript"`
	NextCallback       map[string]any  `json:"next_callback,omitempty"`
	CreatedBy          *CallsCreatedBy `json:"created_by"`
	Raw                json.RawMessage `json:"-"`
}

// CallsCallPage es una página de llamadas (limit + offset).
type CallsCallPage struct {
	Calls  []CallsCall     `json:"calls"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
	Raw    json.RawMessage `json:"-"`
}

// CallsRecordingState es el estado de la grabación de una llamada (none,
// processing, ready o deleted).
type CallsRecordingState struct {
	Status     string   `json:"status"`
	DurationMs *float64 `json:"duration_ms"`
}

// CallsCallDetail es una llamada con todo lo que su clave puede ver. Los campos
// marcados "con transcripts" solo llegan con calls:transcripts.read.
type CallsCallDetail struct {
	ID                 string              `json:"id"`
	WorkspaceID        string              `json:"workspace_id"`
	CountryCode        string              `json:"country_code"`
	Channel            string              `json:"channel"`
	AgentID            *string             `json:"agent_id"`
	AgentName          *string             `json:"agent_name"`
	Status             string              `json:"status"`
	Kind               string              `json:"kind"`
	Charge             *string             `json:"charge"`
	ToMasked           *string             `json:"to_masked"`
	Cancellable        bool                `json:"cancellable"`
	TemplateID         *string             `json:"template_id"`
	Purpose            string              `json:"purpose"`
	Contacted          *bool               `json:"contacted"`
	Outcome            *string             `json:"outcome"`
	OutcomePct         *int                `json:"outcome_pct"`
	EndReason          *string             `json:"end_reason"`
	FalseInterruptions int                 `json:"false_interruptions"`
	StartedAt          *string             `json:"started_at"`
	EndedAt            *string             `json:"ended_at"`
	CreatedAt          string              `json:"created_at"`
	Transferred        bool                `json:"transferred"`
	HandoffSeconds     int                 `json:"handoff_seconds"`
	RetryNo            *int                `json:"retry_no"`
	NextRetryAt        *string             `json:"next_retry_at"`
	DialRound          *int                `json:"dial_round"`
	VoicePreparing     bool                `json:"voice_preparing"`
	HasRecording       bool                `json:"has_recording"`
	HasTranscript      bool                `json:"has_transcript"`
	Recording          CallsRecordingState `json:"recording"`
	CreatedBy          *CallsCreatedBy     `json:"created_by"`
	Captures           []any               `json:"captures"`
	Data               []any               `json:"data"`
	Analysis           map[string]any      `json:"analysis"`
	Quality            map[string]any      `json:"quality"`
	DoNotCall          map[string]any      `json:"do_not_call"`
	Human              map[string]any      `json:"human"`
	Callback           map[string]any      `json:"callback"`
	Individual         map[string]any      `json:"individual"`

	// Con transcripts:
	Variables  map[string]any `json:"variables,omitempty"`
	Options    any            `json:"options,omitempty"`
	Turns      []any          `json:"turns,omitempty"`
	Situations any            `json:"situations,omitempty"`
	Transfers  any            `json:"transfers,omitempty"`
	Notes      any            `json:"notes,omitempty"`

	Raw json.RawMessage `json:"-"`
}

// CallsCreateCallSchedule agenda una llamada para una fecha y hora locales de
// la persona a la que se llama.
type CallsCreateCallSchedule struct {
	LocalDate string `json:"local_date"` // YYYY-MM-DD
	LocalTime string `json:"local_time"` // HH:MM
}

// CallsCreateCallRequest es el cuerpo de Calls.Create. Llama a una persona de
// verdad y gasta saldo.
type CallsCreateCallRequest struct {
	AgentID string `json:"agent_id"`
	// To es el número, interpretado con el plan del país del espacio.
	To string `json:"to"`
	// Authorized es la confirmación de que la persona autorizó la llamada. El SDK
	// no la pone por usted (D9): tiene que ser true o la API la rechaza.
	Authorized bool `json:"authorized"`
	// FromNumberID es uno de CallerIDs.Numbers; vacío = automático.
	FromNumberID *string           `json:"from_number_id,omitempty"`
	Variables    map[string]string `json:"variables,omitempty"`
	// Schedule agenda la llamada; con él la respuesta lleva Scheduled true.
	Schedule *CallsCreateCallSchedule `json:"schedule,omitempty"`
}

// CallsCallCreated es lo que contestan Calls.Create y Calls.Cancel.
// IdempotencyKey y Replayed los pone el SDK (Create); en Cancel quedan vacíos.
type CallsCallCreated struct {
	ID             string          `json:"id"`
	Kind           string          `json:"kind"`
	Status         string          `json:"status"`
	Channel        string          `json:"channel"`
	AgentName      *string         `json:"agent_name"`
	ToMasked       *string         `json:"to_masked"`
	EndReason      *string         `json:"end_reason"`
	Cancellable    bool            `json:"cancellable"`
	CreatedAt      string          `json:"created_at"`
	RetryNo        *int            `json:"retry_no"`
	NextRetryAt    *string         `json:"next_retry_at"`
	DialRound      *int            `json:"dial_round"`
	VoicePreparing bool            `json:"voice_preparing"`
	Scheduled      bool            `json:"scheduled,omitempty"`
	Callback       map[string]any  `json:"callback,omitempty"`
	Raw            json.RawMessage `json:"-"`

	// IdempotencyKey es la clave que se envió (la dada o la generada) y Replayed
	// dice si la respuesta es una repetición de una llamada anterior con esa
	// clave (cabecera Idempotency-Replayed).
	IdempotencyKey string `json:"-"`
	Replayed       bool   `json:"-"`
}

// CallsRecordingLink es el enlace firmado a la grabación (10 minutos por
// omisión). No es el audio y el SDK no lo guarda.
type CallsRecordingLink struct {
	URL       string          `json:"url"`
	ExpiresAt string          `json:"expires_at"`
	Raw       json.RawMessage `json:"-"`
}

// CallsCampaign es una campaña. Los días de la ventana son 0 a 6 con 0 =
// domingo. Progress y el estado del horario solo vienen en Get.
type CallsCampaign struct {
	ID             string          `json:"id"`
	AgentID        string          `json:"agent_id"`
	Name           string          `json:"name"`
	Status         string          `json:"status"`
	WindowTZ       string          `json:"window_tz"`
	WindowDays     []int           `json:"window_days"`
	WindowStart    string          `json:"window_start"`
	WindowEnd      string          `json:"window_end"`
	MaxConcurrency int             `json:"max_concurrency"`
	CallsPerMinute int             `json:"calls_per_minute"`
	RetryDelaysS   []int           `json:"retry_delays_s"`
	ColumnMap      map[string]any  `json:"column_map"`
	Source         string          `json:"source"`
	PausedReason   *string         `json:"paused_reason"`
	ScheduledFor   *string         `json:"scheduled_for"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
	StartedAt      *string         `json:"started_at"`
	FinishedAt     *string         `json:"finished_at"`
	Schedule       map[string]any  `json:"schedule"`
	Progress       map[string]any  `json:"progress,omitempty"`
	Raw            json.RawMessage `json:"-"`
}

// CallsCampaignPage es una página de campañas (cursor).
type CallsCampaignPage struct {
	Campaigns  []CallsCampaign `json:"campaigns"`
	NextCursor *string         `json:"next_cursor"`
	Raw        json.RawMessage `json:"-"`
}

// CallsCampaignInput es el cuerpo de Campaigns.Create y Campaigns.Update (en
// Update, parcial: vacío da 422 empty_patch). Lo vacío no se envía.
type CallsCampaignInput struct {
	// Name hasta 120 caracteres; Name y AgentID son obligatorios al crear.
	Name    string `json:"name,omitempty"`
	AgentID string `json:"agent_id,omitempty"`
	// WindowTZ es una zona IANA.
	WindowTZ string `json:"window_tz,omitempty"`
	// WindowDays son de 1 a 6 días (0 = domingo, que no se admite).
	WindowDays []int `json:"window_days,omitempty"`
	// WindowStart y WindowEnd son "HH:MM" (09:00 y 20:00 por omisión).
	WindowStart string `json:"window_start,omitempty"`
	WindowEnd   string `json:"window_end,omitempty"`
	// MaxConcurrency de 1 a 50 (3); CallsPerMinute de 1 a 300 (10).
	MaxConcurrency int `json:"max_concurrency,omitempty"`
	CallsPerMinute int `json:"calls_per_minute,omitempty"`
	// RetryDelaysS hasta 2 valores.
	RetryDelaysS []int `json:"retry_delays_s,omitempty"`
	// Source es csv, api, sheet o connector.
	Source string `json:"source,omitempty"`
	// Schedule distingue tres casos: vacío (nil) = conservar; ScheduleInherit
	// (el JSON null) = heredar el del espacio; un objeto JSON = reemplazar.
	Schedule json.RawMessage `json:"schedule,omitempty"`
}

// ScheduleInherit es el valor de CallsCampaignInput.Schedule que hace heredar el
// horario del espacio de trabajo.
var ScheduleInherit = json.RawMessage("null")

// CallsCampaignProgress es el avance de una campaña.
type CallsCampaignProgress struct {
	Orders   map[string]any  `json:"orders"`
	Outcomes map[string]any  `json:"outcomes"`
	Calls    map[string]any  `json:"calls"`
	Raw      json.RawMessage `json:"-"`
}

// CallsOrderInput es un pedido de Orders.Create.
type CallsOrderInput struct {
	// ExternalID es su identificador del pedido (hasta 128 caracteres).
	ExternalID string            `json:"external_id"`
	Phone      string            `json:"phone"`
	Variables  map[string]string `json:"variables,omitempty"`
}

// CallsCreateOrdersRequest es el cuerpo de Orders.Create: de 1 a 500 pedidos y
// la declaración de datos que aceptó la persona (con la versión vigente de
// DataDeclaration). El SDK no la rellena.
type CallsCreateOrdersRequest struct {
	Orders          []CallsOrderInput              `json:"orders"`
	DataDeclaration CallsDataDeclarationAcceptance `json:"data_declaration"`
}

// CallsOrderResult es lo que pasó con un pedido del lote. Result es created,
// duplicate, corrected, invalid_phone o suppressed.
type CallsOrderResult struct {
	ExternalID string `json:"external_id"`
	OrderID    string `json:"order_id,omitempty"`
	Result     string `json:"result"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
}

// CallsOrdersSummary cuenta los resultados del lote.
type CallsOrdersSummary struct {
	Created      int `json:"created"`
	Duplicate    int `json:"duplicate"`
	Corrected    int `json:"corrected"`
	InvalidPhone int `json:"invalid_phone"`
	Suppressed   int `json:"suppressed"`
}

// CallsCreateOrdersResult es la respuesta de Orders.Create. Replayed viene de la
// API (y de la cabecera Idempotency-Replayed); IdempotencyKey la pone el SDK.
type CallsCreateOrdersResult struct {
	Results        []CallsOrderResult `json:"results"`
	Summary        CallsOrdersSummary `json:"summary"`
	Replayed       bool               `json:"replayed"`
	Raw            json.RawMessage    `json:"-"`
	IdempotencyKey string             `json:"-"`
}

// CallsOrder es un pedido de una campaña.
type CallsOrder struct {
	ID            string          `json:"id"`
	ExternalID    string          `json:"external_id"`
	PhoneMasked   string          `json:"phone_masked"`
	Status        string          `json:"status"`
	StatusReason  *string         `json:"status_reason"`
	AttemptsDone  int             `json:"attempts_done"`
	NextAttemptAt *string         `json:"next_attempt_at"`
	ResultOutcome *string         `json:"result_outcome"`
	LastCallID    *string         `json:"last_call_id"`
	CreatedAt     string          `json:"created_at"`
	UpdatedAt     string          `json:"updated_at"`
	Raw           json.RawMessage `json:"-"`
}

// CallsOrderPage es una página de pedidos (cursor).
type CallsOrderPage struct {
	Orders     []CallsOrder    `json:"orders"`
	NextCursor *string         `json:"next_cursor"`
	Raw        json.RawMessage `json:"-"`
}

// CallsOrderDetail es un pedido con sus intentos. Variables y Notes solo llegan
// con calls:transcripts.read.
type CallsOrderDetail struct {
	CallsOrder
	TechRetries       int            `json:"tech_retries"`
	MaxAttempts       int            `json:"max_attempts"`
	AttemptsMade      int            `json:"attempts_made"`
	AttemptsExhausted bool           `json:"attempts_exhausted"`
	CampaignID        string         `json:"campaign_id"`
	ImportBatchID     *string        `json:"import_batch_id"`
	Attempts          []any          `json:"attempts"`
	Callback          map[string]any `json:"callback"`
	Variables         map[string]any `json:"variables,omitempty"`
	Notes             any            `json:"notes,omitempty"`
}

// CallsImportMapping dice qué cabecera del CSV es cada dato: nombre -> cabecera.
type CallsImportMapping struct {
	Phone      string            `json:"phone"`
	ExternalID string            `json:"external_id,omitempty"`
	Variables  map[string]string `json:"variables,omitempty"`
}

// CallsImport es una importación de CSV a una campaña. Status es queued,
// processing, done o failed.
type CallsImport struct {
	ID                     string          `json:"id"`
	CampaignID             string          `json:"campaign_id"`
	Status                 string          `json:"status"`
	FileName               string          `json:"file_name"`
	SizeBytes              int64           `json:"size_bytes"`
	Mapping                map[string]any  `json:"mapping"`
	TotalRows              int             `json:"total_rows"`
	CreatedRows            int             `json:"created_rows"`
	DuplicateRows          int             `json:"duplicate_rows"`
	InvalidPhoneRows       int             `json:"invalid_phone_rows"`
	SuppressedRows         int             `json:"suppressed_rows"`
	RejectedRows           int             `json:"rejected_rows"`
	Error                  *string         `json:"error"`
	CreatedAt              string          `json:"created_at"`
	StartedAt              *string         `json:"started_at"`
	FinishedAt             *string         `json:"finished_at"`
	DataDeclaredAt         *string         `json:"data_declared_at"`
	DataDeclarationVersion *string         `json:"data_declaration_version"`
	Raw                    json.RawMessage `json:"-"`
}

// CallsCallback es una rellamada o llamada agendada. Note solo llega con
// calls:transcripts.read.
type CallsCallback struct {
	ID              string          `json:"id"`
	PhoneMasked     string          `json:"phone_masked"`
	ScheduledAt     string          `json:"scheduled_at"`
	Local           string          `json:"local"`
	LocalDate       string          `json:"local_date"`
	LocalTime       string          `json:"local_time"`
	Spoken          string          `json:"spoken"`
	Timezone        string          `json:"timezone"`
	TimezoneCertain bool            `json:"timezone_certain"`
	ZoneName        string          `json:"zone_name"`
	Status          string          `json:"status"`
	StatusReason    *string         `json:"status_reason"`
	Seq             int             `json:"seq"`
	CreatedBy       string          `json:"created_by"`
	Purpose         string          `json:"purpose"`
	AttemptsDone    int             `json:"attempts_done"`
	MaxRetries      int             `json:"max_retries"`
	Technical       bool            `json:"technical"`
	AgentName       *string         `json:"agent_name"`
	OriginCallID    *string         `json:"origin_call_id"`
	DialedCallID    *string         `json:"dialed_call_id"`
	CampaignID      *string         `json:"campaign_id"`
	CampaignName    *string         `json:"campaign_name"`
	OrderID         *string         `json:"order_id"`
	OrderRef        *string         `json:"order_ref"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
	CanReschedule   bool            `json:"can_reschedule"`
	CanCancel       bool            `json:"can_cancel"`
	WaitingReason   *string         `json:"waiting_reason"`
	NextOpenAt      *string         `json:"next_open_at"`
	NextOpenSpoken  string          `json:"next_open_spoken,omitempty"`
	Note            string          `json:"note,omitempty"`
	Raw             json.RawMessage `json:"-"`
}

// CallsCallbackPage es una página de rellamadas (cursor).
type CallsCallbackPage struct {
	Items         []CallsCallback `json:"items"`
	NextCursor    *string         `json:"next_cursor"`
	TechnicalHold any             `json:"technical_hold"`
	Raw           json.RawMessage `json:"-"`
}

// CallsPendingBySchedule es lo que espera al horario, agrupado por motivo.
type CallsPendingBySchedule struct {
	Now      string          `json:"now"`
	Timezone string          `json:"timezone"`
	Total    int             `json:"total"`
	Groups   []any           `json:"groups"`
	Raw      json.RawMessage `json:"-"`
}

// CallsNote es una gestión que dejó una llamada (lo que la persona dijo y el
// agente no pudo resolver). Solo con calls:transcripts.read.
type CallsNote struct {
	ID                string          `json:"id"`
	CallID            string          `json:"call_id"`
	Reason            string          `json:"reason"`
	StopsRetries      bool            `json:"stops_retries"`
	Note              string          `json:"note"`
	Flagged           bool            `json:"flagged"`
	AltPhone          *string         `json:"alt_phone"`
	PhoneMasked       *string         `json:"phone_masked"`
	Status            string          `json:"status"`
	CreatedBy         string          `json:"created_by"`
	ResolvedAt        *string         `json:"resolved_at"`
	ResolvedByRole    *string         `json:"resolved_by_role"`
	ResolutionComment string          `json:"resolution_comment"`
	AgentName         string          `json:"agent_name"`
	CampaignID        *string         `json:"campaign_id"`
	CampaignName      *string         `json:"campaign_name"`
	OrderID           *string         `json:"order_id"`
	OrderRef          *string         `json:"order_ref"`
	CreatedAt         string          `json:"created_at"`
	UpdatedAt         string          `json:"updated_at"`
	CanClose          bool            `json:"can_close"`
	Informational     bool            `json:"informational"`
	Raw               json.RawMessage `json:"-"`
}

// CallsNotePage es una página de gestiones (cursor).
type CallsNotePage struct {
	Items        []CallsNote     `json:"items"`
	NextCursor   *string         `json:"next_cursor"`
	PendingCount int             `json:"pending_count"`
	Raw          json.RawMessage `json:"-"`
}
