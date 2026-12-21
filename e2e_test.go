//go:build e2e

package vocea_test

// Suite contra QA: solo a demanda, nunca en CI, y jamás contra producción.
//
//	go test -tags e2e ./...
//
// Variables (las claves viven en un .env local ignorado por git; sin
// VOCEA_API_KEY la suite entera se salta):
//
//	VOCEA_API_KEY            clave de QA con los 10 ámbitos, creada por un owner
//	VOCEA_ACCOUNT_URL        https://qa-account.vocea.app
//	VOCEA_E2E_LIMITED_KEY    opcional: clave solo con speech:read
//	VOCEA_E2E_WORKSPACE_ID   opcional: espacio de trabajo de Calls de esa organización
//	VOCEA_E2E_SPEND          opcional: habilita lo que gasta saldo (mínimo)
//	VOCEA_E2E_CALL_TO        opcional y aparte: una llamada real a ESE número
//	VOCEA_E2E_CHECKOUT       opcional: crea un pago de prueba (clave de un owner)

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	vocea "github.com/vocea-app/sdk-go"
)

func e2eClient(t *testing.T) *vocea.Client {
	t.Helper()
	if os.Getenv("VOCEA_API_KEY") == "" {
		t.Skip("sin VOCEA_API_KEY: la suite e2e se salta")
	}
	c, err := vocea.New(vocea.WithAppInfo("sdk-go-e2e"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func e2eCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	t.Cleanup(cancel)
	return ctx
}

func check(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: %v", what, err)
	}
}

// ---- A. sin gastar

func TestE2EDiscovery(t *testing.T) {
	c := e2eClient(t)
	ctx := e2eCtx(t)
	ps, err := c.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, p := range ps {
		found[p.Code] = p.APIBaseURL
	}
	for _, code := range []string{"speech", "calls"} {
		base, ok := found[code]
		if !ok {
			t.Errorf("el descubrimiento no trae %q", code)
			continue
		}
		if !strings.HasPrefix(base, "https://qa-") || !strings.HasSuffix(base, "/api/v1") {
			t.Errorf("%s: base inesperada %q (esta suite es para QA)", code, base)
		}
	}
}

func TestE2EAccount(t *testing.T) {
	c := e2eClient(t)
	ctx := e2eCtx(t)

	me, err := c.Account.Me(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if me.NeedsOrganization || len(me.Organizations) != 1 {
		t.Errorf("con clave debía haber una sola organización: %+v", me.Organizations)
	}
	org, err := c.Account.OrganizationID(ctx)
	check(t, "OrganizationID", err)
	if org == "" {
		t.Error("OrganizationID vacío")
	}
	w, err := c.Account.Wallet.Get(ctx, vocea.AccountWalletGetParams{})
	check(t, "Wallet.Get", err)
	if w != nil && w.Currency != "USD" {
		t.Errorf("moneda = %q", w.Currency)
	}
	_, err = c.Account.Wallet.ListTransactions(ctx, vocea.AccountWalletListTransactionsParams{PageSize: 5})
	check(t, "ListTransactions", err)
	_, err = c.Account.Wallet.ListHolds(ctx, vocea.AccountWalletListHoldsParams{})
	check(t, "ListHolds", err)
	_, err = c.Account.Wallet.ListWorkspaces(ctx, vocea.AccountWalletListWorkspacesParams{})
	check(t, "ListWorkspaces", err)
	pk, err := c.Account.Billing.ListPackages(ctx)
	check(t, "ListPackages", err)
	if len(pk) == 0 {
		t.Error("ListPackages vacío")
	}
}

func TestE2ESpeechReadOnly(t *testing.T) {
	c := e2eClient(t)
	ctx := e2eCtx(t)

	ms, err := c.Speech.Models.List(ctx)
	check(t, "Models.List", err)
	if len(ms) > 0 {
		_, err = c.Speech.Models.Get(ctx, ms[0].ID)
		check(t, "Models.Get", err)
	}
	_, err = c.Speech.Models.Languages(ctx)
	check(t, "Languages", err)
	_, err = c.Speech.Models.LiteLanguages(ctx)
	check(t, "LiteLanguages", err)
	_, err = c.Speech.Models.Config(ctx)
	check(t, "Config", err)
	_, err = c.Speech.Providers.List(ctx)
	check(t, "Providers.List", err)
	cs, err := c.Speech.Countries.List(ctx)
	check(t, "Countries.List", err)
	if len(cs) > 0 {
		_, err = c.Speech.Countries.Regions(ctx, cs[0].ID)
		check(t, "Countries.Regions", err)
	}
	_, err = c.Speech.Voices.List(ctx, vocea.SpeechVoicesListParams{Limit: 5})
	check(t, "Voices.List", err)
	_, err = c.Speech.Voices.ListPublic(ctx, vocea.SpeechVoicesListPublicParams{Limit: 5})
	check(t, "Voices.ListPublic", err)
	_, err = c.Speech.Voices.Explore(ctx, vocea.SpeechVoicesExploreParams{Limit: 5})
	check(t, "Voices.Explore", err)
	_, err = c.Speech.Audios.List(ctx, vocea.SpeechAudiosListParams{Limit: 5})
	check(t, "Audios.List", err)
	_, err = c.Speech.Stt.ListTranscriptions(ctx, vocea.SpeechSttListTranscriptionsParams{Limit: 5})
	check(t, "Stt.ListTranscriptions", err)
}

func TestE2ECallsReadOnly(t *testing.T) {
	c := e2eClient(t)
	ctx := e2eCtx(t)

	d, err := c.Calls.DataDeclaration(ctx)
	check(t, "DataDeclaration", err)
	if d != nil && d.Version == "" {
		t.Error("DataDeclaration sin versión")
	}
	_, err = c.Calls.Templates.List(ctx)
	check(t, "Templates.List", err)
	_, err = c.Calls.Countries.List(ctx)
	check(t, "Countries.List", err)
	_, err = c.Calls.Workspaces.List(ctx)
	check(t, "Workspaces.List", err)

	ws := os.Getenv("VOCEA_E2E_WORKSPACE_ID")
	if ws == "" {
		t.Log("sin VOCEA_E2E_WORKSPACE_ID: se salta lo que cuelga de un espacio de trabajo")
		return
	}
	_, err = c.Calls.Workspaces.Get(ctx, ws)
	check(t, "Workspaces.Get", err)
	_, err = c.Calls.Agents.List(ctx, ws)
	check(t, "Agents.List", err)
	_, err = c.Calls.Voices.List(ctx, ws)
	check(t, "Voices.List", err)
	_, err = c.Calls.Metrics.Get(ctx, ws, vocea.CallsMetricsGetParams{})
	check(t, "Metrics.Get", err)
	_, err = c.Calls.CallerIDs.Get(ctx, ws)
	check(t, "CallerIDs.Get", err)
	_, err = c.Calls.Schedule.Get(ctx, ws)
	check(t, "Schedule.Get", err)
	pg, err := c.Calls.Calls.List(ctx, ws, vocea.CallsCallsListParams{Limit: 5})
	check(t, "Calls.List", err)
	if pg != nil && len(pg.Calls) > 0 {
		_, err = c.Calls.Calls.Get(ctx, ws, pg.Calls[0].ID)
		check(t, "Calls.Get", err)
	}
	_, err = c.Calls.Campaigns.List(ctx, ws, vocea.CallsCampaignsListParams{})
	check(t, "Campaigns.List", err)
	_, err = c.Calls.Callbacks.List(ctx, ws, vocea.CallsCallbacksListParams{})
	check(t, "Callbacks.List", err)
	_, err = c.Calls.Callbacks.PendingBySchedule(ctx, ws)
	check(t, "Callbacks.PendingBySchedule", err)
	_, err = c.Calls.Notes.List(ctx, ws, vocea.CallsNotesListParams{})
	check(t, "Notes.List", err)
}

func TestE2ERealErrors(t *testing.T) {
	c := e2eClient(t)
	ctx := e2eCtx(t)

	// Clave inventada: una sola petición, para no gastar el cupo de fallos por IP.
	bad, err := vocea.New(vocea.WithAPIKey("vca_"+strings.Repeat("0", 64)), vocea.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.Account.Me(ctx); !errors.Is(err, vocea.ErrUnauthenticated) {
		t.Errorf("clave inventada: %v", err)
	}

	if lim := os.Getenv("VOCEA_E2E_LIMITED_KEY"); lim != "" {
		lc, err := vocea.New(vocea.WithAPIKey(lim))
		if err != nil {
			t.Fatal(err)
		}
		_, err = lc.Speech.Audios.Generate(ctx, vocea.SpeechGenerateAudioRequest{Text: "Hola.", LanguageCode: "es-ES", ProviderVoiceID: "x"})
		var ae *vocea.APIError
		if !errors.As(err, &ae) || !errors.Is(err, vocea.ErrInsufficientScope) || ae.RequiredScope() != vocea.ScopeSpeechGenerate {
			t.Errorf("generate con clave limitada: %v", err)
		}
		_, err = lc.Account.Wallet.Get(ctx, vocea.AccountWalletGetParams{})
		if !errors.As(err, &ae) || !errors.Is(err, vocea.ErrInsufficientScope) || ae.RequiredScope() != vocea.ScopeAccountWalletRead {
			t.Errorf("wallet con clave limitada: %v", err)
		}
	} else {
		t.Log("sin VOCEA_E2E_LIMITED_KEY: se salta la comprobación de ámbitos")
	}

	_, err = c.Speech.Audios.Get(ctx, "00000000-0000-4000-8000-000000000000")
	if !errors.Is(err, vocea.ErrNotFound) {
		t.Errorf("audio inexistente: %v", err)
	}
	err = c.Do(ctx, "nope", "GET", "/x", nil, nil)
	if !errors.Is(err, vocea.ErrProductUnavailable) {
		t.Errorf("producto inexistente: %v", err)
	}
}

// ---- B. gastando lo mínimo (VOCEA_E2E_SPEND=1)

func requireSpend(t *testing.T) {
	t.Helper()
	if os.Getenv("VOCEA_E2E_SPEND") != "1" {
		t.Skip("sin VOCEA_E2E_SPEND=1")
	}
}

func TestE2ESpeechGenerateAndTranscribe(t *testing.T) {
	c := e2eClient(t)
	requireSpend(t)
	ctx := e2eCtx(t)
	started := time.Now().Add(-time.Minute)

	// Una voz de la calidad standard (Inworld) del catálogo.
	var voiceID string
	it := c.Speech.Voices.ExploreAll(ctx, vocea.SpeechVoicesExploreParams{})
	for it.Next() {
		v := it.Current()
		if v.Source == "provider" && v.ProviderName != nil && *v.ProviderName == "inworld" {
			voiceID = v.ID
			break
		}
	}
	if err := it.Err(); err != nil {
		t.Fatal(err)
	}
	if voiceID == "" {
		t.Fatal("no hay una voz de Inworld en el catálogo")
	}

	a, err := c.Speech.Audios.Generate(ctx, vocea.SpeechGenerateAudioRequest{Text: "Hola.", LanguageCode: "es-ES", ProviderVoiceID: voiceID})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Speech.Audios.Delete(context.Background(), a.ID) })
	if a.BalanceConsumed == nil || *a.BalanceConsumed <= 0 {
		t.Errorf("balanceConsumed = %v", a.BalanceConsumed)
	}
	if _, err := c.Speech.Audios.Get(ctx, a.ID); err != nil {
		t.Errorf("Get: %v", err)
	}
	dl, err := c.Speech.Audios.Download(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(dl.Body)
	dl.Body.Close()
	if err != nil || len(data) == 0 || !strings.HasPrefix(dl.ContentType, "audio/mpeg") {
		t.Fatalf("descarga: %d bytes, %q, %v", len(data), dl.ContentType, err)
	}

	res, err := c.Speech.Stt.Transcribe(ctx, vocea.File{Name: "hola.mp3", Reader: strings.NewReader(string(data)), ContentType: "audio/mpeg"},
		vocea.SpeechSttTranscribeParams{Language: "es-ES"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("transcripción: %q", res.Transcript)
	tr, err := c.Speech.Stt.ListTranscriptions(ctx, vocea.SpeechSttListTranscriptionsParams{Limit: 5})
	if err == nil && len(tr.Items) > 0 {
		check(t, "DeleteTranscription", c.Speech.Stt.DeleteTranscription(ctx, tr.Items[0].ID))
	}

	// El consumo aparece en la billetera.
	txs, err := c.Account.Wallet.ListTransactions(ctx, vocea.AccountWalletListTransactionsParams{Product: "speech", Type: "consumption", PageSize: 5})
	if err != nil {
		t.Fatal(err)
	}
	fresh := false
	for _, x := range txs.Items {
		if ts, err := time.Parse(time.RFC3339, x.CreatedAt); err == nil && ts.After(started) {
			fresh = true
		}
	}
	if !fresh {
		t.Error("no hay un apunte de consumo posterior al inicio de la prueba")
	}
}

func TestE2ECallsAgentCampaignOrders(t *testing.T) {
	c := e2eClient(t)
	requireSpend(t)
	ws := os.Getenv("VOCEA_E2E_WORKSPACE_ID")
	if ws == "" {
		t.Skip("sin VOCEA_E2E_WORKSPACE_ID")
	}
	ctx := e2eCtx(t)

	voices, err := c.Calls.Voices.List(ctx, ws)
	if err != nil || len(voices) == 0 {
		t.Fatalf("voces: %v (%d)", err, len(voices))
	}
	decl, err := c.Calls.DataDeclaration(ctx)
	if err != nil {
		t.Fatal(err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	in := vocea.CallsAgentInput{Name: "sdk-go-e2e-" + suffix, Prompt: "Eres un agente de prueba.", VoiceID: voices[0].ID, MaxDurationS: 60}
	agent, err := c.Calls.Agents.Create(ctx, ws, in)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Calls.Agents.Delete(context.Background(), ws, agent.ID) })
	if _, err := c.Calls.Agents.Get(ctx, ws, agent.ID); err != nil {
		t.Errorf("Agents.Get: %v", err)
	}
	in.Prompt = "Eres un agente de prueba, versión 2."
	if _, err := c.Calls.Agents.Replace(ctx, ws, agent.ID, in); err != nil {
		t.Errorf("Agents.Replace: %v", err)
	}

	camp, err := c.Calls.Campaigns.Create(ctx, ws, vocea.CallsCampaignInput{Name: "sdk-go-e2e-" + suffix, AgentID: agent.ID})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Calls.Campaigns.Delete(context.Background(), ws, camp.ID) })
	if camp.Status != "draft" {
		t.Errorf("la campaña debía nacer en draft: %q", camp.Status)
	}

	req := vocea.CallsCreateOrdersRequest{
		Orders:          []vocea.CallsOrderInput{{ExternalID: "e2e-" + suffix, Phone: "+573001112233"}},
		DataDeclaration: vocea.CallsDataDeclarationAcceptance{Accepted: true, Version: decl.Version},
	}
	first, err := c.Calls.Orders.Create(ctx, ws, camp.ID, req)
	var ae *vocea.APIError
	if errors.As(err, &ae) && strings.HasPrefix(ae.Code, "workspace_responsibility_") {
		t.Logf("la organización no aceptó la responsabilidad del espacio de trabajo (%s): lo arregla el dueño en la web", ae.Code)
	} else if err != nil {
		t.Errorf("Orders.Create: %v", err)
	} else {
		again, err := c.Calls.Orders.Create(ctx, ws, camp.ID, req, vocea.WithIdempotencyKey(first.IdempotencyKey))
		if err != nil || !again.Replayed {
			t.Errorf("repetir con la misma clave debía dar replayed: %+v %v", again, err)
		}
		if _, err := c.Calls.Orders.List(ctx, ws, camp.ID, vocea.CallsOrdersListParams{}); err != nil {
			t.Errorf("Orders.List: %v", err)
		}
	}
	// Nunca en e2e: Campaigns.Start/Resume, Calls.Create, Imports.Create,
	// Voices.Clone, Billing.CreateCheckout, salvo los casos opcionales de abajo.
}

// ---- C. opcionales y explícitos

func TestE2ECallToOwnNumber(t *testing.T) {
	c := e2eClient(t)
	to := os.Getenv("VOCEA_E2E_CALL_TO")
	ws := os.Getenv("VOCEA_E2E_WORKSPACE_ID")
	if os.Getenv("VOCEA_E2E_SPEND") != "1" || to == "" || ws == "" {
		t.Skip("requiere VOCEA_E2E_SPEND=1, VOCEA_E2E_CALL_TO y VOCEA_E2E_WORKSPACE_ID")
	}
	ctx := e2eCtx(t)
	agents, err := c.Calls.Agents.List(ctx, ws)
	if err != nil || len(agents) == 0 {
		t.Fatalf("agentes: %v (%d)", err, len(agents))
	}
	req := vocea.CallsCreateCallRequest{AgentID: agents[0].ID, To: to, Authorized: true}
	key := "sdk-go-e2e-" + fmt.Sprint(time.Now().UnixNano())
	first, err := c.Calls.Calls.Create(ctx, ws, req, vocea.WithIdempotencyKey(key))
	if err != nil {
		t.Fatal(err)
	}
	again, err := c.Calls.Calls.Create(ctx, ws, req, vocea.WithIdempotencyKey(key))
	if err != nil || !again.Replayed || again.ID != first.ID {
		t.Errorf("repetir debía dar replayed y el mismo id: %+v %v", again, err)
	}
	if _, err := c.Calls.Calls.Get(ctx, ws, first.ID); err != nil {
		t.Errorf("Calls.Get: %v", err)
	}
}

func TestE2ECheckout(t *testing.T) {
	c := e2eClient(t)
	if os.Getenv("VOCEA_E2E_CHECKOUT") != "1" {
		t.Skip("sin VOCEA_E2E_CHECKOUT=1")
	}
	ctx := e2eCtx(t)
	pk, err := c.Account.Billing.ListPackages(ctx)
	if err != nil || len(pk) == 0 {
		t.Fatalf("paquetes: %v", err)
	}
	co, err := c.Account.Billing.CreateCheckout(ctx, vocea.AccountBillingCreateCheckoutParams{PackageID: pk[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(co.CheckoutURL, "https://") {
		t.Errorf("checkout_url = %q", co.CheckoutURL)
	}
}

func TestE2ERecordingLink(t *testing.T) {
	c := e2eClient(t)
	ws := os.Getenv("VOCEA_E2E_WORKSPACE_ID")
	if ws == "" {
		t.Skip("sin VOCEA_E2E_WORKSPACE_ID")
	}
	ctx := e2eCtx(t)
	pg, err := c.Calls.Calls.List(ctx, ws, vocea.CallsCallsListParams{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range pg.Calls {
		if !call.HasRecording {
			continue
		}
		link, err := c.Calls.Calls.GetRecording(ctx, ws, call.ID, vocea.CallsCallsGetRecordingParams{})
		switch {
		case err == nil:
			if link.URL == "" || link.ExpiresAt == "" {
				t.Errorf("enlace incompleto: %+v", link)
			}
		case errors.Is(err, vocea.ErrPermissionDenied):
			t.Logf("hoy se espera 403 forbidden (pendiente en Calls): %v", err)
		default:
			t.Errorf("GetRecording: %v", err)
		}
		return
	}
	t.Log("ninguna llamada con grabación")
}
