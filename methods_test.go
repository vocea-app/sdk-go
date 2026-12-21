package vocea

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// methodCase describe un método: lo que debe enviar y la respuesta del servidor.
type methodCase struct {
	name   string
	do     func(c *Client) error
	method string
	path   string
	query  string // "" = sin query
	body   string // "" = sin cuerpo; si no, JSON equivalente
	status int    // 0 = 200
	resp   string
}

func runMethodCases(t *testing.T, cases []methodCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t)
			status := tc.status
			if status == 0 {
				status = 200
			}
			f.reply(tc.method+" "+tc.path, status, tc.resp)
			c := newTestClient(t, f)
			if err := tc.do(c.Client); err != nil {
				t.Fatalf("error: %v", err)
			}
			rs := f.requests()
			if len(rs) != 1 {
				t.Fatalf("peticiones = %d", len(rs))
			}
			r := rs[0]
			if r.Method != tc.method || r.Path != tc.path {
				t.Fatalf("envió %s %s; esperaba %s %s", r.Method, r.Path, tc.method, tc.path)
			}
			wantQ, _ := url.ParseQuery(tc.query)
			if tc.query == "" && r.RawQuery != "" {
				t.Fatalf("query inesperada %q", r.RawQuery)
			}
			if !reflect.DeepEqual(r.query(), wantQ) && !(len(r.query()) == 0 && len(wantQ) == 0) {
				t.Fatalf("query = %v; esperaba %v", r.query(), wantQ)
			}
			if tc.body == "" {
				if len(r.Body) != 0 {
					t.Fatalf("cuerpo inesperado %q", r.Body)
				}
				return
			}
			var got, want any
			if err := json.Unmarshal(r.Body, &got); err != nil {
				t.Fatalf("cuerpo no JSON %q", r.Body)
			}
			_ = json.Unmarshal([]byte(tc.body), &want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("cuerpo = %s; esperaba %s", r.Body, tc.body)
			}
			if r.Header.Get("Content-Type") != "application/json" {
				t.Fatalf("Content-Type = %q", r.Header.Get("Content-Type"))
			}
		})
	}
}

func ign[T any](v T, err error) error { return err }

func TestAccountMethods(t *testing.T) {
	w := accountBase + "/organizations/org1/wallet"
	runMethodCases(t, []methodCase{
		{name: "me", do: func(c *Client) error { return ign(c.Account.Me(bg())) }, method: "GET", path: accountBase + "/me", resp: `{"id":"u1"}`},
		{name: "wallet.get", do: func(c *Client) error {
			return ign(c.Account.Wallet.Get(bg(), AccountWalletGetParams{OrganizationID: "org1"}))
		}, method: "GET", path: w, resp: `{"organization_id":"org1"}`},
		{name: "wallet.listTransactions", do: func(c *Client) error {
			return ign(c.Account.Wallet.ListTransactions(bg(), AccountWalletListTransactionsParams{OrganizationID: "org1", Page: 2, PageSize: 5, Type: "consumption", Product: "speech", WorkspaceID: "ws1"}))
		}, method: "GET", path: w + "/transactions", query: "page=2&page_size=5&type=consumption&product=speech&workspace_id=ws1", resp: `{"items":[]}`},
		{name: "wallet.listTransactions sin filtros", do: func(c *Client) error {
			return ign(c.Account.Wallet.ListTransactions(bg(), AccountWalletListTransactionsParams{OrganizationID: "org1"}))
		}, method: "GET", path: w + "/transactions", resp: `{"items":[]}`},
		{name: "wallet.listHolds", do: func(c *Client) error {
			return ign(c.Account.Wallet.ListHolds(bg(), AccountWalletListHoldsParams{OrganizationID: "org1", Status: "settled"}))
		}, method: "GET", path: w + "/holds", query: "status=settled", resp: `{"items":[]}`},
		{name: "wallet.listWorkspaces", do: func(c *Client) error {
			return ign(c.Account.Wallet.ListWorkspaces(bg(), AccountWalletListWorkspacesParams{OrganizationID: "org1"}))
		}, method: "GET", path: w + "/workspaces", resp: `{"items":[]}`},
		{name: "billing.listPackages", do: func(c *Client) error { return ign(c.Account.Billing.ListPackages(bg())) },
			method: "GET", path: accountBase + "/billing/packages", resp: `{"items":[]}`},
		{name: "billing.createCheckout", do: func(c *Client) error {
			return ign(c.Account.Billing.CreateCheckout(bg(), AccountBillingCreateCheckoutParams{OrganizationID: "org1", PackageID: "pk1", SuccessURL: "https://a.vocea.app/ok"}))
		}, method: "POST", path: accountBase + "/organizations/org1/billing/checkout", body: `{"package_id":"pk1","success_url":"https://a.vocea.app/ok"}`, status: 201, resp: `{"checkout_id":"c","checkout_url":"https://pay"}`},
		{name: "billing.createCheckout sin success_url", do: func(c *Client) error {
			return ign(c.Account.Billing.CreateCheckout(bg(), AccountBillingCreateCheckoutParams{OrganizationID: "org1", PackageID: "pk1"}))
		}, method: "POST", path: accountBase + "/organizations/org1/billing/checkout", body: `{"package_id":"pk1"}`, status: 201, resp: `{}`},
	})
}

func TestAccountOrganizationIDIsCachedForever(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1","active_organization_id":"org-9"}`)
	f.reply("GET "+accountBase+"/organizations/org-9/wallet", 200, `{"organization_id":"org-9","available_usd":"-0.50000000","held_usd":"0","currency":"USD","status":"empty","active_holds":0,"next_poll_at":null}`)
	f.reply("GET "+accountBase+"/organizations/org-9/wallet/holds", 200, `{"items":[{"id":"h1","product":"calls","amount_usd":"1.00","status":"active","reference_type":null,"expires_at":"x","created_at":"y"}]}`)
	c := newTestClient(t, f)
	id, err := c.Account.OrganizationID(bg())
	mustNoErr(t, err)
	if id != "org-9" {
		t.Fatalf("id = %q", id)
	}
	w, err := c.Account.Wallet.Get(bg(), AccountWalletGetParams{})
	mustNoErr(t, err)
	holds, err := c.Account.Wallet.ListHolds(bg(), AccountWalletListHoldsParams{})
	mustNoErr(t, err)
	if w.AvailableUSD != "-0.50000000" || w.Status != "empty" || len(holds) != 1 || holds[0].AmountUSD != "1.00" || holds[0].ReferenceType != nil {
		t.Fatalf("wallet=%+v holds=%+v", w, holds)
	}
	n := 0
	for _, r := range f.requests() {
		if strings.HasSuffix(r.Path, "/me") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("GET /me %d veces; la organización se guarda tras la primera lectura", n)
	}
}

func TestAccountOrganizationIDErrors(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1","active_organization_id":null}`)
	c := newTestClient(t, f)
	if _, err := c.Account.OrganizationID(bg()); err == nil {
		t.Fatal("sin active_organization_id debía fallar")
	}
	f.reply("GET "+accountBase+"/me", 401, `{"error":{"code":"unauthenticated","message":"x"}}`)
	if _, err := c.Account.Wallet.Get(bg(), AccountWalletGetParams{}); err == nil {
		t.Fatal("el error de /me debía propagarse")
	}
}

func TestSpeechMethods(t *testing.T) {
	s := speechBase
	runMethodCases(t, []methodCase{
		{name: "audios.generate", do: func(c *Client) error {
			return ign(c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "Hola", LanguageCode: "es-ES", VoiceID: "v1", TTSModelID: "m1", Speed: 1.2, AdvancedParams: StandardParams(70)}))
		}, method: "POST", path: s + "/audios/generate", status: 201,
			body: `{"text":"Hola","language_code":"es-ES","voice_id":"v1","tts_model_id":"m1","speed":1.2,"advanced_params":{"expressiveness":70}}`, resp: `{"id":"a1"}`},
		{name: "audios.generate mínimo con provider_voice_id", do: func(c *Client) error {
			return ign(c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "Hola", LanguageCode: "es", ProviderVoiceID: "pv1"}))
		}, method: "POST", path: s + "/audios/generate", status: 201, body: `{"text":"Hola","language_code":"es","provider_voice_id":"pv1"}`, resp: `{}`},
		{name: "audios.generate premium", do: func(c *Client) error {
			return ign(c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "x", LanguageCode: "es", VoiceID: "v", AdvancedParams: PremiumParams(-3, 80, "happy")}))
		}, method: "POST", path: s + "/audios/generate", status: 201, body: `{"text":"x","language_code":"es","voice_id":"v","advanced_params":{"pitch":-3,"volume":80,"emotion":"happy"}}`, resp: `{}`},
		{name: "audios.generate studio con ceros", do: func(c *Client) error {
			return ign(c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "x", LanguageCode: "es", VoiceID: "v", AdvancedParams: StudioParams(0, 75, 0)}))
		}, method: "POST", path: s + "/audios/generate", status: 201, body: `{"text":"x","language_code":"es","voice_id":"v","advanced_params":{"stability":0,"clarity":75,"style":0}}`, resp: `{}`},
		{name: "audios.list", do: func(c *Client) error {
			return ign(c.Speech.Audios.List(bg(), SpeechAudiosListParams{Page: 2, Limit: 5}))
		}, method: "GET", path: s + "/audios", query: "page=2&limit=5", resp: `{"items":[]}`},
		{name: "audios.list sin params", do: func(c *Client) error {
			return ign(c.Speech.Audios.List(bg(), SpeechAudiosListParams{}))
		}, method: "GET", path: s + "/audios", resp: `{"items":[]}`},
		{name: "audios.get", do: func(c *Client) error { return ign(c.Speech.Audios.Get(bg(), "a1")) }, method: "GET", path: s + "/audios/a1", resp: `{}`},
		{name: "audios.delete", do: func(c *Client) error { return c.Speech.Audios.Delete(bg(), "a1") }, method: "DELETE", path: s + "/audios/a1", status: 204},
		{name: "stt.listTranscriptions", do: func(c *Client) error {
			return ign(c.Speech.Stt.ListTranscriptions(bg(), SpeechSttListTranscriptionsParams{Limit: 5}))
		}, method: "GET", path: s + "/stt/transcriptions", query: "limit=5", resp: `{"items":[]}`},
		{name: "stt.deleteTranscription", do: func(c *Client) error { return c.Speech.Stt.DeleteTranscription(bg(), "t1") }, method: "DELETE", path: s + "/stt/transcriptions/t1", status: 204},
		{name: "voices.list", do: func(c *Client) error {
			return ign(c.Speech.Voices.List(bg(), SpeechVoicesListParams{Limit: 5}))
		}, method: "GET", path: s + "/voices", query: "limit=5", resp: `{"items":[]}`},
		{name: "voices.listPublic", do: func(c *Client) error {
			return ign(c.Speech.Voices.ListPublic(bg(), SpeechVoicesListPublicParams{Page: 1, Limit: 5, CountryID: "c1", RegionID: "r1", AgeRange: "adult"}))
		}, method: "GET", path: s + "/voices/public", query: "page=1&limit=5&countryId=c1&regionId=r1&ageRange=adult", resp: `{"items":[]}`},
		{name: "voices.explore", do: func(c *Client) error {
			return ign(c.Speech.Voices.Explore(bg(), SpeechVoicesExploreParams{LanguageCode: "es", Gender: "female", ProviderID: "p1", Page: 2, Limit: 5}))
		}, method: "GET", path: s + "/voices/explore", query: "languageCode=es&gender=female&providerId=p1&page=2&limit=5", resp: `{"items":[]}`},
		{name: "voices.get", do: func(c *Client) error { return ign(c.Speech.Voices.Get(bg(), "v1")) }, method: "GET", path: s + "/voices/v1", resp: `{}`},
		{name: "voices.update", do: func(c *Client) error {
			return ign(c.Speech.Voices.Update(bg(), "v1", SpeechVoicesUpdateParams{Name: "Nueva"}))
		}, method: "PATCH", path: s + "/voices/v1", body: `{"name":"Nueva"}`, resp: `{}`},
		{name: "voices.updateMetadata", do: func(c *Client) error {
			return ign(c.Speech.Voices.UpdateMetadata(bg(), "v1", SpeechVoicesUpdateMetadataParams{CountryID: "c1", AgeRange: "senior", NewRegionName: "Antioquia"}))
		}, method: "PATCH", path: s + "/voices/v1/metadata", body: `{"countryId":"c1","ageRange":"senior","newRegionName":"Antioquia"}`, resp: `{}`},
		{name: "voices.updateProviders", do: func(c *Client) error {
			return ign(c.Speech.Voices.UpdateProviders(bg(), "v1", map[string]bool{"p1": true, "p2": false}))
		}, method: "PATCH", path: s + "/voices/v1/providers", body: `{"providers":{"p1":true,"p2":false}}`, resp: `{}`},
		{name: "voices.toggleFavorite", do: func(c *Client) error { return ign(c.Speech.Voices.ToggleFavorite(bg(), "v1")) },
			method: "POST", path: s + "/voices/v1/favorite", status: 201, resp: `{"isFavorited":true}`},
		{name: "voices.delete", do: func(c *Client) error { return c.Speech.Voices.Delete(bg(), "v1") }, method: "DELETE", path: s + "/voices/v1", status: 204},
		{name: "models.list", do: func(c *Client) error { return ign(c.Speech.Models.List(bg())) }, method: "GET", path: s + "/tts-models", resp: `[]`},
		{name: "models.get", do: func(c *Client) error { return ign(c.Speech.Models.Get(bg(), "m1")) }, method: "GET", path: s + "/tts-models/m1", resp: `{}`},
		{name: "models.languages", do: func(c *Client) error { return ign(c.Speech.Models.Languages(bg())) }, method: "GET", path: s + "/tts-models/languages", resp: `[]`},
		{name: "models.liteLanguages", do: func(c *Client) error { return ign(c.Speech.Models.LiteLanguages(bg())) }, method: "GET", path: s + "/tts-models/languages/lite", resp: `[]`},
		{name: "models.config", do: func(c *Client) error { return ign(c.Speech.Models.Config(bg())) }, method: "GET", path: s + "/tts-models/config", resp: `{"full":true,"lite":false}`},
		{name: "providers.list", do: func(c *Client) error { return ign(c.Speech.Providers.List(bg())) }, method: "GET", path: s + "/providers", resp: `[]`},
		{name: "countries.list", do: func(c *Client) error { return ign(c.Speech.Countries.List(bg())) }, method: "GET", path: s + "/countries", resp: `[]`},
		{name: "countries.regions", do: func(c *Client) error { return ign(c.Speech.Countries.Regions(bg(), "co")) }, method: "GET", path: s + "/countries/co/regions", resp: `[]`},
	})
}

func TestSpeechDecoding(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/audios/generate", 201, `{"id":"a1","voiceId":null,"providerVoiceId":"pv1","ttsModelId":"m1","textContent":"Hola","characterCount":4,"languageCode":"es-ES","durationSeconds":1.25,"generationTimeMs":820,"speakingRate":1,"temperature":null,"emotion":null,"audioUrl":"https://s/audios/a1/play.mp3","createdAt":"2026-12-21T12:00:00.000Z","balanceConsumed":0.00012,"balanceAfter":9.5,"campoNuevo":{"x":1}}`)
	f.reply("GET "+speechBase+"/audios/a2", 200, `{"id":"a2","ttsModelId":"m1","audioUrl":"u"}`)
	f.reply("POST "+speechBase+"/stt/transcribe", 201, `{"transcript":"hola","characterCount":4,"balanceConsumed":0.001,"durationMs":null}`)
	f.reply("GET "+speechBase+"/voices/v1", 200, `{"id":"v1","name":"Ana","status":"active","failureReason":null,"cloneAudioDuration":12.5,"languageCode":"es","countryId":"c1","regionId":null,"ageRange":"adult","gender":"female","country":{"id":"c1","name":"Colombia","code":"CO"},"region":null,"isPublicRequest":false,"isPublic":false,"publicRejectReason":null,"timesUsed":3,"balanceEarnedTotal":0.5,"hasSamplePreview":true,"lastUsedAt":null,"createdAt":"a","updatedAt":"b","deletedAt":null,"providers":[{"provider_id":"p1","name":"inworld","is_enabled":true,"is_cloned":true,"last_used_at":null,"has_sample_preview":true}],"isFavorited":true,"favoritesCount":2,"warnings":[{"provider":"minimax","text":"aviso"}]}`)
	f.reply("GET "+speechBase+"/tts-models", 200, `[{"id":"m1","name":"Standard","description":null,"providerId":"p1","maxCharacters":5000,"isActive":true,"sortOrder":1,"createdAt":"x","pricePerMillionUsd":12.5}]`)
	c := newTestClient(t, f)

	a, err := c.Speech.Audios.Generate(bg(), genReq())
	mustNoErr(t, err)
	if a.ID != "a1" || a.VoiceID != nil || a.ProviderVoiceID == nil || *a.ProviderVoiceID != "pv1" || *a.DurationSeconds != 1.25 ||
		a.BalanceConsumed == nil || *a.BalanceConsumed != 0.00012 || *a.BalanceAfter != 9.5 || a.TTSModelID != "m1" || a.Temperature != nil {
		t.Fatalf("%+v", a)
	}
	if !strings.Contains(string(a.Raw), `"campoNuevo":{"x":1}`) {
		t.Fatalf("Raw = %s", a.Raw)
	}
	a2, err := c.Speech.Audios.Get(bg(), "a2")
	mustNoErr(t, err)
	if a2.BalanceConsumed != nil || a2.DurationSeconds != nil {
		t.Fatalf("lo que no llega queda sin valor: %+v", a2)
	}

	tr, err := c.Speech.Stt.Transcribe(bg(), File{Reader: strings.NewReader("x")}, SpeechSttTranscribeParams{})
	mustNoErr(t, err)
	if tr.Transcript != "hola" || tr.BalanceConsumed != 0.001 || tr.DurationMs != nil {
		t.Fatalf("%+v", tr)
	}

	v, err := c.Speech.Voices.Get(bg(), "v1")
	mustNoErr(t, err)
	if v.Status != "active" || v.Country == nil || v.Country.Code != "CO" || v.Region != nil || len(v.Providers) != 1 || v.Providers[0].ProviderID != "p1" ||
		v.IsFavorited == nil || !*v.IsFavorited || len(v.Warnings) != 1 || v.Warnings[0].Provider != "minimax" || *v.CloneAudioDuration != 12.5 || v.BalanceEarnedTotal != 0.5 {
		t.Fatalf("%+v", v)
	}

	ms, err := c.Speech.Models.List(bg())
	mustNoErr(t, err)
	if len(ms) != 1 || ms[0].PricePerMillionUSD != 12.5 || ms[0].ProviderID != "p1" || ms[0].MaxCharacters != 5000 || ms[0].Description != nil || len(ms[0].Raw) == 0 {
		t.Fatalf("%+v", ms)
	}
}

func TestSpeechGenerateValidationHappensBeforeNetwork(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	bad := map[string]SpeechGenerateAudioRequest{
		"ninguna voz":         {Text: "x", LanguageCode: "es"},
		"las dos voces":       {Text: "x", LanguageCode: "es", VoiceID: "a", ProviderVoiceID: "b"},
		"speed bajo":          {Text: "x", LanguageCode: "es", VoiceID: "a", Speed: 0.4},
		"speed alto":          {Text: "x", LanguageCode: "es", VoiceID: "a", Speed: 1.6},
		"expressiveness 101":  {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: StandardParams(101)},
		"pitch 13":            {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: PremiumParams(13, 50, "neutral")},
		"pitch -13":           {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: PremiumParams(-13, 50, "neutral")},
		"emoción rara":        {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: PremiumParams(0, 50, "enfadado")},
		"style -1":            {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: StudioParams(50, 75, -1)},
		"calidades mezcladas": {Text: "x", LanguageCode: "es", VoiceID: "a", AdvancedParams: &SpeechAdvancedParams{Expressiveness: ptr(5), Stability: ptr(5)}},
	}
	for name, req := range bad {
		_, err := c.Speech.Audios.Generate(bg(), req)
		if !isInvalidArg(err) {
			t.Errorf("%s: err = %v; esperaba ErrInvalidArgument", name, err)
		}
	}
	if f.hits() != 0 || len(f.requests()) != 0 {
		t.Fatal("la validación no debe tocar la red")
	}
	// Los extremos válidos pasan.
	f.reply("POST "+speechBase+"/audios/generate", 201, `{}`)
	for _, ap := range []*SpeechAdvancedParams{StandardParams(0), StandardParams(100), PremiumParams(-12, 0, "whisper"), PremiumParams(12, 100, "neutral"), StudioParams(0, 100, 0)} {
		_, err := c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "x", LanguageCode: "es", VoiceID: "a", Speed: 0.5, AdvancedParams: ap})
		mustNoErr(t, err)
	}
	_, err := c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "x", LanguageCode: "es", VoiceID: "a", Speed: 1.5})
	mustNoErr(t, err)
}

func ptr[T any](v T) *T { return &v }

func isInvalidArg(err error) bool {
	return err != nil && strings.Contains(err.Error(), "argumento inválido") && errorsIs(err, ErrInvalidArgument)
}

func TestSpeechCloneValidation(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	one := []File{{Reader: strings.NewReader("a")}}
	for name, req := range map[string]SpeechCloneVoiceRequest{
		"sin nombre":   {AudioSample: one, ProviderIDs: []string{"p"}},
		"sin muestras": {Name: "n", ProviderIDs: []string{"p"}},
		"sin provider": {Name: "n", AudioSample: one},
	} {
		if _, err := c.Speech.Voices.Clone(bg(), req); !isInvalidArg(err) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(f.requests()) != 0 {
		t.Fatal("tocó la red")
	}
}

func TestPathsAreEscaped(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+speechBase+"/audios/a/b?c#d", 200, `{}`)
	c := newTestClient(t, f)
	_, _ = c.Speech.Audios.Get(bg(), "a/b?c#d")
	r := f.last()
	if r.RawPath != speechBase+"/audios/a%2Fb%3Fc%23d" || r.RawQuery != "" {
		t.Fatalf("ruta = %q query = %q: un ID con / ? # no debe cambiar la ruta", r.RawPath, r.RawQuery)
	}
}
