package vocea

import (
	"errors"
	"strings"
	"testing"
)

func TestDoGenericDoor(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+callsBase+"/workspaces/ws1/things", 201, `{"id":"t1","extra":{"a":1}}`)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	f.reply("DELETE "+speechBase+"/things/9", 204, "")
	c := newTestClient(t, f)

	var out struct {
		ID string `json:"id"`
	}
	err := c.Do(bg(), "calls", "post", "/workspaces/ws1/things?a=1", map[string]any{"x": 1}, &out,
		WithQuery(map[string][]string{"b": {"2", "3"}}), WithHeader("X-Trace", "t-1"), WithHeader("Authorization", "Bearer otra"))
	mustNoErr(t, err)
	r := f.last()
	if out.ID != "t1" || r.Method != "POST" || r.Query("a") != "1" || strings.Join(r.query()["b"], ",") != "2,3" ||
		r.Header.Get("X-Trace") != "t-1" || r.jsonBody(t)["x"] != float64(1) {
		t.Fatalf("out=%+v r=%+v", out, r)
	}
	if r.Header.Get("Authorization") != "Bearer "+testKey {
		t.Fatalf("Authorization = %q: la puerta genérica no puede pisar la credencial", r.Header.Get("Authorization"))
	}
	if r.Header.Get("User-Agent") == "" || r.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("cabeceras = %v", r.Header)
	}

	// "account" apunta a la base de la cuenta; la ruta sin "/" inicial se corrige.
	var me map[string]any
	mustNoErr(t, c.Do(bg(), "account", "GET", "me", nil, &me))
	if me["id"] != "u1" || f.last().Path != accountBase+"/me" {
		t.Fatalf("me = %v ruta = %q", me, f.last().Path)
	}

	// 204: no toca out.
	sentinel := map[string]any{"intacto": true}
	mustNoErr(t, c.Do(bg(), "speech", "DELETE", "/things/9", nil, &sentinel))
	if sentinel["intacto"] != true || len(sentinel) != 1 {
		t.Fatalf("out = %v", sentinel)
	}
	// out nil descarta el cuerpo.
	mustNoErr(t, c.Do(bg(), "account", "GET", "/me", nil, nil))
}

func TestDoUsesTheSamePipeline(t *testing.T) {
	f := newFake(t)
	f.sequence("GET "+callsBase+"/x", reply{status: 503, body: `{"error":{"code":"platform_unavailable","message":"x"}}`}, reply{status: 200, body: `{}`})
	f.reply("POST "+callsBase+"/y", 403, `{"error":{"code":"api_key_not_allowed","message":"no"}}`)
	f.sequence("POST "+callsBase+"/z", reply{status: 503, body: `{}`}, reply{status: 200, body: `{}`})
	c := newTestClient(t, f)
	mustNoErr(t, c.Do(bg(), "calls", "GET", "/x", nil, nil))
	if len(f.requests()) != 2 {
		t.Fatal("Do debe reintentar un GET")
	}
	err := c.Do(bg(), "calls", "POST", "/y", nil, nil)
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrAPIKeyNotAllowed) || ae.Product != "calls" {
		t.Fatalf("err = %v", err)
	}
	// POST sin clave de idempotencia: no se repite; con clave, sí y con la misma.
	before := len(f.requests())
	_ = c.Do(bg(), "calls", "POST", "/z", nil, nil)
	if len(f.requests())-before != 1 {
		t.Fatal("POST sin Idempotency-Key no se repite")
	}
	f2 := newFake(t)
	f2.sequence("POST "+callsBase+"/z", reply{status: 503, body: `{}`}, reply{status: 200, body: `{}`})
	c2 := newTestClient(t, f2)
	mustNoErr(t, c2.Do(bg(), "calls", "POST", "/z", nil, nil, WithIdempotencyKey("k-1")))
	rs := f2.requests()
	if len(rs) != 2 || rs[0].Header.Get("Idempotency-Key") != "k-1" || rs[1].Header.Get("Idempotency-Key") != "k-1" {
		t.Fatalf("peticiones = %d", len(rs))
	}
}

func TestDoForm(t *testing.T) {
	f := newFake(t)
	f.reply("POST "+speechBase+"/stt/transcribe", 201, `{"transcript":"x"}`)
	c := newTestClient(t, f)
	var out SpeechTranscribeResult
	err := c.Do(bg(), "speech", "POST", "/stt/transcribe", nil, &out,
		WithForm(map[string][]string{"campo": {"a", "b"}}, FormFile{Field: "audio", File: File{Name: "a.wav", Reader: strings.NewReader("zz")}}))
	mustNoErr(t, err)
	ps := parseMultipart(t, f.last())
	if out.Transcript != "x" || len(values(ps, "campo")) != 2 || values(ps, "audio")[0] != "zz" {
		t.Fatalf("partes = %+v", ps)
	}
}

func TestRawIsFilledAndUnknownFieldsTolerated(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1","email":"a@b.c","organizations":[{"id":"o1","name":"Org","role":"owner","entitlements":["calls"]}],"terms":{"current_version":"v3","acceptance_required":false},"campo_futuro":[1,2,3]}`)
	c := newTestClient(t, f)
	me, err := c.Account.Me(bg())
	mustNoErr(t, err)
	if me.ID != "u1" || me.Organizations[0].Entitlements[0] != "calls" || me.Terms.CurrentVersion != "v3" {
		t.Fatalf("%+v", me)
	}
	if !strings.Contains(string(me.Raw), `"campo_futuro":[1,2,3]`) {
		t.Fatalf("Raw = %s", me.Raw)
	}
	// Do con un modelo del SDK también rellena Raw.
	var again AccountMe
	mustNoErr(t, c.Do(bg(), "account", "GET", "/me", nil, &again))
	if len(again.Raw) == 0 {
		t.Fatal("Do no rellenó Raw")
	}
}

func TestConcurrentUse(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1","active_organization_id":"o1"}`)
	f.reply("GET "+accountBase+"/organizations/o1/wallet", 200, `{"organization_id":"o1","available_usd":"1.00"}`)
	c := newTestClient(t, f)
	done := make(chan error, 40)
	for i := 0; i < 20; i++ {
		go func() { _, err := c.Account.OrganizationID(bg()); done <- err }()
		go func() { _, err := c.Account.Wallet.Get(bg(), AccountWalletGetParams{}); done <- err }()
	}
	for i := 0; i < 40; i++ {
		mustNoErr(t, <-done)
	}
}
