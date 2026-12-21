package vocea

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDiscoveryAccessors(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	doc, err := c.Discovery(bg())
	mustNoErr(t, err)
	if doc.Version != 1 || doc.Account.APIBaseURL != f.Server.URL+accountBase || len(doc.Products) != 2 || len(doc.Raw) == 0 {
		t.Fatalf("documento = %+v", doc)
	}
	ps, err := c.Products(bg())
	mustNoErr(t, err)
	if len(ps) != 2 || ps[0].Code != "speech" || ps[1].Code != "calls" || ps[1].AppURL != "https://calls.test" {
		t.Fatalf("productos = %+v", ps)
	}
	// Lo devuelto es una copia: tocarlo no daña la caché.
	ps[0].Code = "roto"
	again, _ := c.Products(bg())
	if again[0].Code != "speech" {
		t.Fatal("Products devolvió la caché sin copiar")
	}
	mustNoErr(t, c.RefreshDiscovery(bg()))
	if f.hits() != 2 {
		t.Fatalf("RefreshDiscovery debía saltarse la caché: %d peticiones", f.hits())
	}
}

func TestDiscoveryRequestHasNoAuthorization(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	_, err := c.Discovery(bg())
	mustNoErr(t, err)
	f.mu.Lock()
	defer f.mu.Unlock()
	r := f.reqs[0]
	if r.Path != discoveryPath || r.Method != "GET" {
		t.Fatalf("petición = %+v", r)
	}
	if r.Header.Get("Authorization") != "" {
		t.Fatal("el descubrimiento es público: no debe llevar la clave")
	}
	if r.Header.Get("Accept") != "application/json" || !strings.HasPrefix(r.Header.Get("User-Agent"), "vocea-sdk-go/") {
		t.Fatalf("cabeceras = %v", r.Header)
	}
}

func TestDiscoverySingleFlight(t *testing.T) {
	f := newFake(t)
	f.discDelay = 80 * time.Millisecond
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	c := newTestClient(t, f)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Account.Me(bg()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if f.hits() != 1 {
		t.Fatalf("el descubrimiento se pidió %d veces; esperaba 1", f.hits())
	}
	if len(f.requests()) != 50 {
		t.Fatalf("peticiones = %d", len(f.requests()))
	}
}

func TestDiscoveryLeaderCancelDoesNotFailOthers(t *testing.T) {
	f := newFake(t)
	f.discDelay = 150 * time.Millisecond
	c := newTestClient(t, f)
	cctx, cancel := contextWithCancel()
	errs := make(chan error, 2)
	go func() { _, err := c.Discovery(cctx); errs <- err }()
	time.Sleep(30 * time.Millisecond)
	go func() { _, err := c.Discovery(bg()); errs <- err }()
	time.Sleep(30 * time.Millisecond)
	cancel()
	var failed, ok int
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			failed++
		} else {
			ok++
		}
	}
	if failed != 1 || ok != 1 {
		t.Fatalf("falló %d y funcionó %d; solo la cancelada debía fallar", failed, ok)
	}
}

func TestDiscoveryRevalidatesWithETag(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	c := newTestClient(t, f)
	_, err := c.Account.Me(bg())
	mustNoErr(t, err)
	c.clock.Advance(30 * time.Second)
	_, err = c.Account.Me(bg())
	mustNoErr(t, err)
	if f.hits() != 1 {
		t.Fatalf("dentro de max-age no se debía pedir otra vez: %d", f.hits())
	}
	c.clock.Advance(31 * time.Second) // 61 s > max-age=60
	_, err = c.Account.Me(bg())
	mustNoErr(t, err)
	if f.hits() != 2 {
		t.Fatalf("pasado max-age se debía revalidar: %d", f.hits())
	}
	f.mu.Lock()
	second := f.reqs[len(f.reqs)-2]
	f.mu.Unlock()
	_ = second
	var inm string
	f.mu.Lock()
	for _, r := range f.reqs {
		if r.Path == discoveryPath {
			inm = r.Header.Get("If-None-Match")
		}
	}
	f.mu.Unlock()
	if !strings.HasPrefix(inm, `"`) || len(inm) != 18 {
		t.Fatalf("If-None-Match = %q", inm)
	}
	// El 304 renovó la vida: otros 59 s sin pedir.
	c.clock.Advance(59 * time.Second)
	_, _ = c.Account.Me(bg())
	if f.hits() != 2 {
		t.Fatalf("el 304 debía renovar la vida: %d", f.hits())
	}
}

func TestParseMaxAge(t *testing.T) {
	cases := map[string]time.Duration{
		"public, max-age=60":          60 * time.Second,
		"max-age=5":                   30 * time.Second,
		"max-age=0":                   30 * time.Second,
		"max-age=99999":               time.Hour,
		"public":                      300 * time.Second,
		"":                            300 * time.Second,
		"max-age=abc":                 300 * time.Second,
		`public, max-age="120"`:       120 * time.Second,
		"MAX-AGE=90, must-revalidate": 90 * time.Second,
	}
	for in, want := range cases {
		if got := parseMaxAge(in); got != want {
			t.Errorf("parseMaxAge(%q) = %v, esperaba %v", in, got, want)
		}
	}
}

func TestDiscoveryTTLFollowsCacheControl(t *testing.T) {
	f := newFake(t)
	f.discCache = "max-age=5" // se sube a 30 s
	c := newTestClient(t, f)
	_, _ = c.Discovery(bg())
	c.clock.Advance(29 * time.Second)
	_, _ = c.Discovery(bg())
	if f.hits() != 1 {
		t.Fatalf("hits = %d", f.hits())
	}
	c.clock.Advance(2 * time.Second)
	_, _ = c.Discovery(bg())
	if f.hits() != 2 {
		t.Fatalf("hits = %d", f.hits())
	}
}

func TestDiscoveryStaleCopyUsedWhenRevalidationFails(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	c := newTestClient(t, f)
	_, err := c.Account.Me(bg())
	mustNoErr(t, err)

	// De ahora en adelante la cuenta falla.
	f.discHandler = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }
	c.clock.Advance(2 * time.Minute)
	_, err = c.Account.Me(bg())
	mustNoErr(t, err) // sigue con la copia caducada
	if f.hits() != 2 {
		t.Fatalf("hits = %d", f.hits())
	}
	// No vuelve a intentarlo antes de 30 s.
	c.clock.Advance(20 * time.Second)
	_, err = c.Account.Me(bg())
	mustNoErr(t, err)
	if f.hits() != 2 {
		t.Fatalf("reintentó antes de 30 s: %d", f.hits())
	}
	c.clock.Advance(11 * time.Second)
	_, err = c.Account.Me(bg())
	mustNoErr(t, err)
	if f.hits() != 3 {
		t.Fatalf("debía reintentar pasados 30 s: %d", f.hits())
	}
	// Pasadas 24 h desde que caducó: error.
	c.clock.Advance(25 * time.Hour)
	_, err = c.Account.Me(bg())
	var de *DiscoveryError
	if !errors.As(err, &de) || !errors.Is(err, ErrDiscovery) {
		t.Fatalf("esperaba DiscoveryError, obtuve %v", err)
	}
	if !strings.Contains(err.Error(), "no se pudo leer el descubrimiento de "+f.Server.URL) {
		t.Fatalf("mensaje = %q", err.Error())
	}
	if de.Unwrap() == nil {
		t.Fatal("falta la causa encadenada")
	}
}

func TestDiscoveryInvalidDocumentWithStaleCopy(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	_, err := c.Discovery(bg())
	mustNoErr(t, err)
	f.discHandler = func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"version":2}`)) }
	c.clock.Advance(2 * time.Minute)
	doc, err := c.Discovery(bg())
	mustNoErr(t, err)
	if doc.Version != 1 {
		t.Fatal("debía seguir con la copia buena")
	}
}

func TestDiscoveryNoCopyIsAnError(t *testing.T) {
	f := newFake(t)
	f.discHandler = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }
	c := newTestClient(t, f)
	_, err := c.Discovery(bg())
	if !errors.Is(err, ErrDiscovery) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "estado HTTP 503") {
		t.Fatalf("la causa no está en el mensaje: %v", err)
	}
}

func TestDiscoveryInvalidDocuments(t *testing.T) {
	good := `"account":{"api_base_url":"https://a.example/api/v1","app_url":"x"},"products":[]`
	cases := map[string]struct {
		body string
		want string
	}{
		"versión 2":            {`{"version":2,` + good + `}`, "versión del descubrimiento no soportada: 2; actualiza el SDK"},
		"sin versión":          {`{` + good + `}`, "version"},
		"no es un objeto":      {`[1,2]`, "objeto"},
		"no es JSON":           {`<html>`, "objeto"},
		"base relativa":        {`{"version":1,"account":{"api_base_url":"/api/v1"},"products":[]}`, "absoluta"},
		"sin cuenta":           {`{"version":1,"products":[]}`, "absoluta"},
		"products no es lista": {`{"version":1,"account":{"api_base_url":"https://a.example/x"},"products":{}}`, "lista"},
		"sin products":         {`{"version":1,"account":{"api_base_url":"https://a.example/x"}}`, "lista"},
		"products null":        {`{"version":1,"account":{"api_base_url":"https://a.example/x"},"products":null}`, "lista"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t)
			f.discDoc = func(int) string { return tc.body }
			c := newTestClient(t, f)
			_, err := c.Discovery(bg())
			if !errors.Is(err, ErrDiscovery) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v; esperaba DiscoveryError con %q", err, tc.want)
			}
		})
	}
}

func TestDiscoveryIgnoresMalformedProducts(t *testing.T) {
	f := newFake(t)
	f.discDoc = func(int) string {
		return fmt.Sprintf(`{"version":1,"extra":"nuevo","account":{"api_base_url":%q,"app_url":"x","nuevo":1},"products":[
			{"code":"speech","name":"Speech","api_base_url":%q,"app_url":"x","campo_nuevo":true},
			{"name":"sin code","api_base_url":"https://x.example/api"},
			{"code":"sin_base"},
			{"code":7,"api_base_url":"https://x.example/api"},
			"cadena suelta",
			{"code":"relativo","api_base_url":"/api/v1"},
			{"code":"calls","name":"Calls","api_base_url":%q}]}`,
			f.Server.URL+accountBase+"/", f.Server.URL+speechBase+"/", f.Server.URL+callsBase)
	}
	f.reply("GET "+speechBase+"/providers", 200, `[]`)
	f.reply("GET "+callsBase+"/templates", 200, `{"templates":[]}`)
	c := newTestClient(t, f)
	ps, err := c.Products(bg())
	mustNoErr(t, err)
	if len(ps) != 2 || ps[0].Code != "speech" || ps[1].Code != "calls" {
		t.Fatalf("productos = %+v", ps)
	}
	if ps[0].APIBaseURL != f.Server.URL+speechBase {
		t.Fatalf("no quitó la barra final: %q", ps[0].APIBaseURL)
	}
	// El resto funciona aunque haya elementos rotos.
	_, err = c.Speech.Providers.List(bg())
	mustNoErr(t, err)
	_, err = c.Calls.Templates.List(bg())
	mustNoErr(t, err)
	if last := f.last(); last.Path != callsBase+"/templates" {
		t.Fatalf("última ruta %q", last.Path)
	}
}

func TestProductUnavailable(t *testing.T) {
	f := newFake(t)
	f.discDoc = func(int) string { return f.docWith(f.Server.URL+speechBase, "") }
	c := newTestClient(t, f)
	_, err := c.Calls.Workspaces.List(bg())
	var pe *ProductUnavailableError
	if !errors.As(err, &pe) || pe.Product != "calls" || !errors.Is(err, ErrProductUnavailable) {
		t.Fatalf("err = %#v", err)
	}
	want := "el producto «calls» no está publicado en el descubrimiento de " + f.Server.URL
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("mensaje = %q", err.Error())
	}
	var ae *APIError
	if errors.As(err, &ae) {
		t.Fatal("no es un error HTTP")
	}
	if n := len(f.requests()); n != 0 {
		t.Fatalf("se hicieron %d peticiones a las APIs: no debe intentarse ningún host", n)
	}
	// Un producto que reaparece funciona sin reiniciar.
	f.discDoc = func(int) string { return f.docWith(f.Server.URL+speechBase, f.Server.URL+callsBase) }
	f.reply("GET "+callsBase+"/workspaces", 200, `{"workspaces":[]}`)
	c.clock.Advance(2 * time.Minute)
	_, err = c.Calls.Workspaces.List(bg())
	mustNoErr(t, err)
}

func TestUnknownProductThroughDo(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	err := c.Do(bg(), "nope", "GET", "/x", nil, nil)
	var pe *ProductUnavailableError
	if !errors.As(err, &pe) || pe.Product != "nope" {
		t.Fatalf("err = %v", err)
	}
}

func TestRemoteHTTPBaseIsIgnored(t *testing.T) {
	f := newFake(t)
	f.discDoc = func(int) string {
		return f.docWith("http://speech.example.com/api/v1", "https://calls.example.com/api/v1")
	}
	c := newTestClient(t, f)
	ps, err := c.Products(bg())
	mustNoErr(t, err)
	if len(ps) != 1 || ps[0].Code != "calls" {
		t.Fatalf("productos = %+v; la base http:// remota debía ignorarse", ps)
	}
	_, err = c.Speech.Providers.List(bg())
	if !errors.Is(err, ErrProductUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if len(f.requests()) != 0 {
		t.Fatal("no debía enviarse la clave a una base http:// remota")
	}
}

func TestParseDiscoverySchemes(t *testing.T) {
	doc := func(base string) []byte {
		return []byte(fmt.Sprintf(`{"version":1,"account":{"api_base_url":"https://a.example/v1"},"products":[{"code":"x","api_base_url":%q}]}`, base))
	}
	cases := []struct {
		base      string
		allowHTTP bool
		kept      bool
	}{
		{"https://x.example/v1", false, true},
		{"http://x.example/v1", false, false},
		{"http://x.example/v1", true, false},
		{"http://127.0.0.1:8080/v1", false, false},
		{"http://127.0.0.1:8080/v1", true, true},
		{"http://localhost:8080/v1", true, true},
		{"http://[::1]:8080/v1", true, true},
		{"ftp://localhost/v1", true, false},
	}
	for _, tc := range cases {
		d, err := parseDiscovery(doc(tc.base), tc.allowHTTP)
		mustNoErr(t, err)
		if (len(d.Products) == 1) != tc.kept {
			t.Errorf("%s (allowHTTP=%v): conservado=%v, esperaba %v", tc.base, tc.allowHTTP, len(d.Products) == 1, tc.kept)
		}
	}
}

func TestHostMovedRefreshesDiscovery(t *testing.T) {
	// Un servidor que existió y ya no: conexión rechazada.
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close()

	f := newFake(t)
	f.discDoc = func(hit int) string {
		if hit == 1 {
			return f.docWith(deadURL+speechBase, f.Server.URL+callsBase)
		}
		return f.docWith(f.Server.URL+speechBase, f.Server.URL+callsBase)
	}
	f.reply("GET "+speechBase+"/providers", 200, `[{"id":"p1","name":"inworld","label":"Standard","description":"d"}]`)
	c := newTestClient(t, f)
	ps, err := c.Speech.Providers.List(bg())
	mustNoErr(t, err)
	if len(ps) != 1 || ps[0].ID != "p1" {
		t.Fatalf("providers = %+v", ps)
	}
	if f.hits() != 2 {
		t.Fatalf("descubrimiento pedido %d veces; esperaba 2 (inicial + refresco forzado)", f.hits())
	}
	if s := c.slept(); len(s) != 1 || s[0] != 500*time.Millisecond {
		t.Fatalf("esperas = %v", s)
	}
}

func TestConnectionRefusedPostIsRetriedWithOneRefresh(t *testing.T) {
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close()
	f := newFake(t)
	f.discDoc = func(int) string { return f.docWith(deadURL+speechBase, f.Server.URL+callsBase) }
	c := newTestClient(t, f)
	_, err := c.Speech.Audios.Generate(bg(), SpeechGenerateAudioRequest{Text: "hola", LanguageCode: "es", VoiceID: "v1"})
	var ce *ConnectionError
	if !errors.As(err, &ce) || !errors.Is(err, ErrConnection) || errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v", err)
	}
	if got := len(c.slept()); got != 2 {
		t.Fatalf("esperas = %d; un POST rechazado antes de enviarse se reintenta (2 reintentos)", got)
	}
	if f.hits() != 2 {
		t.Fatalf("el refresco forzado es uno solo por llamada: %d peticiones de descubrimiento", f.hits())
	}
}
