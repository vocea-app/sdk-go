package vocea

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestCallsMethods(t *testing.T) {
	w := callsBase + "/workspaces/ws1"
	runMethodCases(t, []methodCase{
		{name: "dataDeclaration", do: func(c *Client) error { return ign(c.Calls.DataDeclaration(bg())) }, method: "GET", path: callsBase + "/data-declaration", resp: `{"version":"v1","text":"t"}`},
		{name: "templates.list", do: func(c *Client) error { return ign(c.Calls.Templates.List(bg())) }, method: "GET", path: callsBase + "/templates", resp: `{"templates":[]}`},
		{name: "countries.list", do: func(c *Client) error { return ign(c.Calls.Countries.List(bg())) }, method: "GET", path: callsBase + "/countries", resp: `{"countries":[]}`},
		{name: "workspaces.list", do: func(c *Client) error { return ign(c.Calls.Workspaces.List(bg())) }, method: "GET", path: callsBase + "/workspaces", resp: `{"workspaces":[]}`},
		{name: "workspaces.get", do: func(c *Client) error { return ign(c.Calls.Workspaces.Get(bg(), "ws1")) }, method: "GET", path: w, resp: `{}`},
		{name: "agents.list", do: func(c *Client) error { return ign(c.Calls.Agents.List(bg(), "ws1")) }, method: "GET", path: w + "/agents", resp: `{"agents":[]}`},
		{name: "agents.get", do: func(c *Client) error { return ign(c.Calls.Agents.Get(bg(), "ws1", "a1")) }, method: "GET", path: w + "/agents/a1", resp: `{}`},
		{name: "agents.create", do: func(c *Client) error {
			return ign(c.Calls.Agents.Create(bg(), "ws1", CallsAgentInput{Name: "Ana", Prompt: "Hola", VoiceID: "v1", Tools: []string{"colgar"}, MaxDurationS: 60,
				CaptureFields: []CallsCaptureField{{Key: "k", Label: "L", Description: "d", Required: true}}}))
		}, method: "POST", path: w + "/agents", status: 201,
			body: `{"name":"Ana","prompt":"Hola","voice_id":"v1","tools":["colgar"],"max_duration_s":60,"capture_fields":[{"key":"k","label":"L","description":"d","required":true}]}`, resp: `{}`},
		{name: "agents.replace", do: func(c *Client) error {
			return ign(c.Calls.Agents.Replace(bg(), "ws1", "a1", CallsAgentInput{Name: "Ana", VoiceID: "v1"}))
		}, method: "PUT", path: w + "/agents/a1", body: `{"name":"Ana","voice_id":"v1"}`, resp: `{}`},
		{name: "agents.delete", do: func(c *Client) error { return c.Calls.Agents.Delete(bg(), "ws1", "a1") }, method: "DELETE", path: w + "/agents/a1", status: 204},
		{name: "voices.list", do: func(c *Client) error { return ign(c.Calls.Voices.List(bg(), "ws1")) }, method: "GET", path: w + "/voices", resp: `{"voices":[]}`},
		{name: "metrics.get", do: func(c *Client) error {
			return ign(c.Calls.Metrics.Get(bg(), "ws1", CallsMetricsGetParams{From: "2026-12-01", To: "2026-12-20", TZ: "America/Bogota"}))
		}, method: "GET", path: w + "/metrics", query: "from=2026-12-01&to=2026-12-20&tz=America%2FBogota", resp: `{}`},
		{name: "metrics.get sin params", do: func(c *Client) error { return ign(c.Calls.Metrics.Get(bg(), "ws1", CallsMetricsGetParams{})) }, method: "GET", path: w + "/metrics", resp: `{}`},
		{name: "callerIds.get", do: func(c *Client) error { return ign(c.Calls.CallerIDs.Get(bg(), "ws1")) }, method: "GET", path: w + "/caller-ids", resp: `{}`},
		{name: "schedule.get", do: func(c *Client) error { return ign(c.Calls.Schedule.Get(bg(), "ws1")) }, method: "GET", path: w + "/call-schedule", resp: `{}`},
		{name: "calls.list", do: func(c *Client) error {
			return ign(c.Calls.Calls.List(bg(), "ws1", CallsCallsListParams{Limit: 5, Offset: 10}))
		}, method: "GET", path: w + "/calls", query: "limit=5&offset=10", resp: `{"calls":[]}`},
		{name: "calls.get", do: func(c *Client) error { return ign(c.Calls.Calls.Get(bg(), "ws1", "c1")) }, method: "GET", path: w + "/calls/c1", resp: `{}`},
		{name: "calls.create", do: func(c *Client) error {
			return ign(c.Calls.Calls.Create(bg(), "ws1", CallsCreateCallRequest{AgentID: "a1", To: "+573001112233", Authorized: true,
				Variables: map[string]string{"nombre": "Ana"}, Schedule: &CallsCreateCallSchedule{LocalDate: "2026-12-22", LocalTime: "10:30"}}))
		}, method: "POST", path: w + "/calls", status: 201,
			body: `{"agent_id":"a1","to":"+573001112233","authorized":true,"variables":{"nombre":"Ana"},"schedule":{"local_date":"2026-12-22","local_time":"10:30"}}`, resp: `{"id":"c1"}`},
		{name: "calls.cancel", do: func(c *Client) error { return ign(c.Calls.Calls.Cancel(bg(), "ws1", "c1")) }, method: "POST", path: w + "/calls/c1/cancel", resp: `{"id":"c1"}`},
		{name: "calls.getRecording", do: func(c *Client) error {
			return ign(c.Calls.Calls.GetRecording(bg(), "ws1", "c1", CallsCallsGetRecordingParams{Download: true}))
		}, method: "GET", path: w + "/calls/c1/recording", query: "download=1", resp: `{"url":"https://r","expires_at":"x"}`},
		{name: "calls.getRecording sin download", do: func(c *Client) error {
			return ign(c.Calls.Calls.GetRecording(bg(), "ws1", "c1", CallsCallsGetRecordingParams{}))
		}, method: "GET", path: w + "/calls/c1/recording", resp: `{"url":"https://r","expires_at":"x"}`},
		{name: "campaigns.list", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.List(bg(), "ws1", CallsCampaignsListParams{Status: "running", Cursor: "cur", Limit: 10}))
		}, method: "GET", path: w + "/campaigns", query: "status=running&cursor=cur&limit=10", resp: `{"campaigns":[]}`},
		{name: "campaigns.get", do: func(c *Client) error { return ign(c.Calls.Campaigns.Get(bg(), "ws1", "k1")) }, method: "GET", path: w + "/campaigns/k1", resp: `{}`},
		{name: "campaigns.create", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Create(bg(), "ws1", CallsCampaignInput{Name: "Camp", AgentID: "a1", WindowDays: []int{1, 2, 3}, WindowStart: "09:00", MaxConcurrency: 3}))
		}, method: "POST", path: w + "/campaigns", status: 201, body: `{"name":"Camp","agent_id":"a1","window_days":[1,2,3],"window_start":"09:00","max_concurrency":3}`, resp: `{}`},
		{name: "campaigns.update", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Update(bg(), "ws1", "k1", CallsCampaignInput{CallsPerMinute: 20}))
		}, method: "PATCH", path: w + "/campaigns/k1", body: `{"calls_per_minute":20}`, resp: `{}`},
		{name: "campaigns.update heredar horario", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Update(bg(), "ws1", "k1", CallsCampaignInput{Schedule: ScheduleInherit}))
		}, method: "PATCH", path: w + "/campaigns/k1", body: `{"schedule":null}`, resp: `{}`},
		{name: "campaigns.update reemplazar horario", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Update(bg(), "ws1", "k1", CallsCampaignInput{Schedule: json.RawMessage(`{"slots":[{"days":["mon"],"from":"09:00","to":"12:00"}]}`)}))
		}, method: "PATCH", path: w + "/campaigns/k1", body: `{"schedule":{"slots":[{"days":["mon"],"from":"09:00","to":"12:00"}]}}`, resp: `{}`},
		{name: "campaigns.delete", do: func(c *Client) error { return c.Calls.Campaigns.Delete(bg(), "ws1", "k1") }, method: "DELETE", path: w + "/campaigns/k1", status: 204},
		{name: "campaigns.start ya", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Start(bg(), "ws1", "k1", CallsCampaignsStartParams{}))
		}, method: "POST", path: w + "/campaigns/k1/start", resp: `{}`},
		{name: "campaigns.start programado", do: func(c *Client) error {
			return ign(c.Calls.Campaigns.Start(bg(), "ws1", "k1", CallsCampaignsStartParams{StartAt: "2026-12-22T15:00:00Z"}))
		}, method: "POST", path: w + "/campaigns/k1/start", body: `{"start_at":"2026-12-22T15:00:00Z"}`, resp: `{}`},
		{name: "campaigns.pause", do: func(c *Client) error { return ign(c.Calls.Campaigns.Pause(bg(), "ws1", "k1")) }, method: "POST", path: w + "/campaigns/k1/pause", resp: `{}`},
		{name: "campaigns.resume", do: func(c *Client) error { return ign(c.Calls.Campaigns.Resume(bg(), "ws1", "k1")) }, method: "POST", path: w + "/campaigns/k1/resume", resp: `{}`},
		{name: "campaigns.cancel", do: func(c *Client) error { return ign(c.Calls.Campaigns.Cancel(bg(), "ws1", "k1")) }, method: "POST", path: w + "/campaigns/k1/cancel", resp: `{}`},
		{name: "campaigns.progress", do: func(c *Client) error { return ign(c.Calls.Campaigns.Progress(bg(), "ws1", "k1")) }, method: "GET", path: w + "/campaigns/k1/progress", resp: `{}`},
		{name: "orders.create", do: func(c *Client) error {
			return ign(c.Calls.Orders.Create(bg(), "ws1", "k1", CallsCreateOrdersRequest{
				Orders:          []CallsOrderInput{{ExternalID: "e1", Phone: "+573001112233", Variables: map[string]string{"n": "Ana"}}, {ExternalID: "e2", Phone: "+573001112244"}},
				DataDeclaration: CallsDataDeclarationAcceptance{Accepted: true, Version: "2026-10"}}))
		}, method: "POST", path: w + "/campaigns/k1/orders",
			body: `{"orders":[{"external_id":"e1","phone":"+573001112233","variables":{"n":"Ana"}},{"external_id":"e2","phone":"+573001112244"}],"data_declaration":{"accepted":true,"version":"2026-10"}}`, resp: `{}`},
		{name: "orders.list", do: func(c *Client) error {
			return ign(c.Calls.Orders.List(bg(), "ws1", "k1", CallsOrdersListParams{Status: "pending", Outcome: "fulfilled", Q: "e1", Cursor: "c", Limit: 7}))
		}, method: "GET", path: w + "/campaigns/k1/orders", query: "status=pending&outcome=fulfilled&q=e1&cursor=c&limit=7", resp: `{"orders":[]}`},
		{name: "orders.get", do: func(c *Client) error { return ign(c.Calls.Orders.Get(bg(), "ws1", "k1", "o1")) }, method: "GET", path: w + "/campaigns/k1/orders/o1", resp: `{}`},
		{name: "imports.list", do: func(c *Client) error {
			return ign(c.Calls.Imports.List(bg(), "ws1", "k1", CallsImportsListParams{Limit: 3}))
		}, method: "GET", path: w + "/campaigns/k1/import", query: "limit=3", resp: `{"imports":[]}`},
		{name: "imports.get", do: func(c *Client) error { return ign(c.Calls.Imports.Get(bg(), "ws1", "k1", "b1")) }, method: "GET", path: w + "/campaigns/k1/import/b1", resp: `{}`},
		{name: "callbacks.list", do: func(c *Client) error {
			return ign(c.Calls.Callbacks.List(bg(), "ws1", CallsCallbacksListParams{From: "2026-12-01", To: "2026-12-31", Status: []string{"scheduled", "dialing"},
				Purpose: "callback", CampaignID: "k1", CreatedBy: "agent", Cursor: "c", Limit: 9}))
		}, method: "GET", path: w + "/callbacks", query: "from=2026-12-01&to=2026-12-31&status=scheduled%2Cdialing&purpose=callback&campaign_id=k1&created_by=agent&cursor=c&limit=9", resp: `{"items":[]}`},
		{name: "callbacks.get", do: func(c *Client) error { return ign(c.Calls.Callbacks.Get(bg(), "ws1", "b1")) }, method: "GET", path: w + "/callbacks/b1", resp: `{}`},
		{name: "callbacks.create", do: func(c *Client) error {
			return ign(c.Calls.Callbacks.Create(bg(), "ws1", CallsCallbacksCreateParams{OriginCallID: "c1", LocalDate: "2026-12-22", LocalTime: "16:00", Note: "Llamar por la tarde"}))
		}, method: "POST", path: w + "/callbacks", status: 201, body: `{"origin_call_id":"c1","local_date":"2026-12-22","local_time":"16:00","note":"Llamar por la tarde"}`, resp: `{}`},
		{name: "callbacks.reschedule", do: func(c *Client) error {
			return ign(c.Calls.Callbacks.Reschedule(bg(), "ws1", "b1", CallsCallbacksRescheduleParams{LocalDate: "2026-12-23", LocalTime: "09:00"}))
		}, method: "PATCH", path: w + "/callbacks/b1", body: `{"local_date":"2026-12-23","local_time":"09:00"}`, resp: `{}`},
		{name: "callbacks.cancel", do: func(c *Client) error {
			return ign(c.Calls.Callbacks.Cancel(bg(), "ws1", "b1", CallsCallbacksCancelParams{Reason: "wrong_number"}))
		}, method: "POST", path: w + "/callbacks/b1/cancel", body: `{"reason":"wrong_number"}`, resp: `{}`},
		{name: "callbacks.cancel sin motivo", do: func(c *Client) error {
			return ign(c.Calls.Callbacks.Cancel(bg(), "ws1", "b1", CallsCallbacksCancelParams{}))
		}, method: "POST", path: w + "/callbacks/b1/cancel", resp: `{}`},
		{name: "callbacks.pendingBySchedule", do: func(c *Client) error { return ign(c.Calls.Callbacks.PendingBySchedule(bg(), "ws1")) }, method: "GET", path: w + "/pending-by-schedule", resp: `{}`},
		{name: "notes.list", do: func(c *Client) error {
			return ign(c.Calls.Notes.List(bg(), "ws1", CallsNotesListParams{Status: "pending", Reason: "r", CampaignID: "k1", Cursor: "c", Limit: 4}))
		}, method: "GET", path: w + "/notes", query: "status=pending&reason=r&campaign_id=k1&cursor=c&limit=4", resp: `{"items":[]}`},
		{name: "notes.get", do: func(c *Client) error { return ign(c.Calls.Notes.Get(bg(), "ws1", "n1")) }, method: "GET", path: w + "/notes/n1", resp: `{}`},
	})
}

func TestCallsAuthorizedIsNeverSetBySDK(t *testing.T) {
	f := newFake(t)
	f.reply(createCall, 201, `{"id":"c1"}`)
	c := newTestClient(t, f)
	_, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a", To: "+57"})
	mustNoErr(t, err)
	if got := f.last().jsonBody(t)["authorized"]; got != false {
		t.Fatalf("authorized = %v; el SDK no lo pone por el llamador", got)
	}
}

func TestCallsAgentInputHasNoVariableSettings(t *testing.T) {
	typ := reflect.TypeOf(CallsAgentInput{})
	for i := 0; i < typ.NumField(); i++ {
		if strings.Contains(typ.Field(i).Tag.Get("json"), "variable_settings") {
			t.Fatal("CallsAgentInput no debe tener variable_settings: una clave que lo manda recibe 403 owner_only")
		}
	}
}

func TestCallsRequestsOmitUnsetFields(t *testing.T) {
	// Calls rechaza campos desconocidos: no se envía null por omisión.
	for name, v := range map[string]any{
		"agente":   CallsAgentInput{Name: "n", VoiceID: "v"},
		"campaña":  CallsCampaignInput{Name: "n", AgentID: "a"},
		"llamada":  CallsCreateCallRequest{AgentID: "a", To: "t", Authorized: true},
		"pedido":   CallsOrderInput{ExternalID: "e", Phone: "p"},
		"callback": CallsCallbacksCreateParams{OriginCallID: "c", LocalDate: "d", LocalTime: "t"},
	} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "null") {
			t.Errorf("%s: %s lleva null", name, b)
		}
	}
}

func TestCallsDecodingCallDetailAndLists(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+callsBase+"/workspaces/ws1/calls", 200, `{"calls":[
	  {"id":"c1","agent_id":"a1","agent_name":"Ana","purpose":"Cobranza","status":"ended","kind":"real","channel":"phone","end_reason":"hangup","cancellable":false,"to_masked":"+57******4567","charge":"0.45000000","contacted":true,"outcome":"fulfilled","outcome_pct":100,"false_interruptions":0,"turn_count":8,"capture_count":2,"capture_filled":2,"required_missing":0,"data_changed":1,"transferred":false,"handoff_seconds":0,"retry_no":0,"next_retry_at":null,"dial_round":1,"duration_s":42,"started_at":"2026-12-21T12:00:00.123456789Z","ended_at":"x","created_at":"y","has_recording":true,"has_transcript":true,"created_by":{"user_id":"u","email":"a@b.c"},"campo_nuevo":1},
	  {"id":"c2","agent_id":null,"agent_name":null,"status":"queued","kind":"human","contacted":null,"outcome":null,"outcome_pct":null,"charge":null,"duration_s":null,"created_by":null}],
	  "total":2,"limit":25,"offset":0}`)
	f.reply("GET "+callsBase+"/workspaces/ws1/calls/c1", 200, `{"id":"c1","workspace_id":"ws1","status":"ended","charge":"0.45","recording":{"status":"ready","duration_ms":41000},"captures":[{"key":"k"}],"analysis":{"status":"done"},"callback":null,"individual":null,"turns":[{"index":0,"user_text":"hola"}],"variables":{"n":"Ana"},"options":{"a":1},"created_by":{"user_id":"u","email":"e"}}`)
	f.reply("GET "+callsBase+"/workspaces/ws1/campaigns/k1", 200, `{"id":"k1","agent_id":"a1","name":"C","status":"draft","window_tz":"America/Bogota","window_days":[1,2,3,4,5,6],"window_start":"09:00","window_end":"20:00","max_concurrency":3,"calls_per_minute":10,"retry_delays_s":[3600,7200],"column_map":{},"source":"api","paused_reason":null,"scheduled_for":null,"created_at":"a","updated_at":"b","started_at":null,"finished_at":null,"schedule":null,"progress":{"orders":{"total":0}},"effective_schedule":{"slots":[]},"schedule_open_now":true,"waiting_by_schedule":0}`)
	f.reply("GET "+callsBase+"/workspaces", 200, `{"workspaces":[{"id":"ws1","name":"Mi espacio","status":"active","active":true,"caller_id":null,"created_at":"x","country":{"code":"CO","name":"Colombia","dial_prefix":"+57"},"recording_enabled":true,"recording_retention_days":3,"human_call_max_minutes":5,"agent_count":2,"call_count":10}]}`)
	f.reply("GET "+callsBase+"/workspaces/ws1/agents", 200, `{"agents":[{"id":"a1","name":"Ana","voice_id":"v","backup_voice_id":"","tools":["colgar"],"max_duration_s":300,"speaking_rate":1,"capture_fields":[{"key":"k","label":"L","description":"d","required":true}],"analysis_fields":[{"key":"s","label":"S","description":"d","type":"enum","options":["a","b"]}],"template_id":null,"purpose":"","created_at":"x","updated_at":"y"}]}`)
	c := newTestClient(t, f)

	pg, err := c.Calls.Calls.List(bg(), "ws1", CallsCallsListParams{})
	mustNoErr(t, err)
	if len(pg.Calls) != 2 || pg.Total != 2 {
		t.Fatalf("%+v", pg)
	}
	c1, c2 := pg.Calls[0], pg.Calls[1]
	if *c1.Charge != "0.45000000" || *c1.Contacted != true || *c1.OutcomePct != 100 || *c1.DurationS != 42 || c1.CreatedBy.Email != "a@b.c" || c1.RetryNo == nil || *c1.RetryNo != 0 || !c1.HasRecording {
		t.Fatalf("%+v", c1)
	}
	if c2.AgentID != nil || c2.Charge != nil || c2.Contacted != nil || c2.CreatedBy != nil || c2.DurationS != nil {
		t.Fatalf("%+v", c2)
	}
	if !strings.Contains(string(c1.Raw), "campo_nuevo") || strings.Contains(string(c1.Raw), `"c2"`) || !strings.Contains(string(pg.Raw), `"total":2`) {
		t.Fatalf("Raw del elemento = %s", c1.Raw)
	}

	d, err := c.Calls.Calls.Get(bg(), "ws1", "c1")
	mustNoErr(t, err)
	if d.Recording.Status != "ready" || *d.Recording.DurationMs != 41000 || len(d.Captures) != 1 || d.Analysis["status"] != "done" || d.Callback != nil || d.Variables["n"] != "Ana" || len(d.Turns) != 1 {
		t.Fatalf("%+v", d)
	}

	camp, err := c.Calls.Campaigns.Get(bg(), "ws1", "k1")
	mustNoErr(t, err)
	if !reflect.DeepEqual(camp.WindowDays, []int{1, 2, 3, 4, 5, 6}) || !reflect.DeepEqual(camp.RetryDelaysS, []int{3600, 7200}) || camp.Progress == nil || camp.ScheduledFor != nil {
		t.Fatalf("%+v", camp)
	}

	wss, err := c.Calls.Workspaces.List(bg())
	mustNoErr(t, err)
	if len(wss) != 1 || wss[0].ID != "ws1" || wss[0].Country.Code != "CO" || wss[0].AgentCount != 2 || wss[0].CallerID != nil || len(wss[0].Raw) == 0 {
		t.Fatalf("%+v", wss)
	}

	ags, err := c.Calls.Agents.List(bg(), "ws1")
	mustNoErr(t, err)
	if len(ags) != 1 || ags[0].Tools[0] != "colgar" || ags[0].AnalysisFields[0].Options[1] != "b" || ags[0].Prompt != "" || ags[0].SampleVariables != nil {
		t.Fatalf("%+v", ags)
	}
}

func TestCallsErrorsAreTyped(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+callsBase+"/workspaces/ws1/calls/c1/recording", 403, `{"error":{"code":"forbidden","message":"forbidden"}}`)
	f.reply("GET "+callsBase+"/workspaces/ws1/notes", 403, `{"error":{"code":"insufficient_scope","message":"falta","details":{"scope":"calls:transcripts.read"}}}`)
	c := newTestClient(t, f)
	_, err := c.Calls.Calls.GetRecording(bg(), "ws1", "c1", CallsCallsGetRecordingParams{})
	if !errors.Is(err, ErrPermissionDenied) || errors.Is(err, ErrInsufficientScope) {
		t.Fatalf("err = %v", err)
	}
	_, err = c.Calls.Notes.List(bg(), "ws1", CallsNotesListParams{})
	var ae *APIError
	if !errors.As(err, &ae) || ae.RequiredScope() != "calls:transcripts.read" || !errors.Is(err, ErrInsufficientScope) {
		t.Fatalf("err = %v", err)
	}
}
