package vocea

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// testKey es una clave con el formato real: vca_ + 64 hex en minúsculas.
const testKey = "vca_0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

const (
	accountBase = "/account/api/v1"
	speechBase  = "/speech/api/v1"
	callsBase   = "/calls/api/v1"
)

type recorded struct {
	Method   string
	Path     string
	RawPath  string
	RawQuery string
	Header   http.Header
	Body     []byte
}

func (r recorded) query() url.Values {
	q, _ := url.ParseQuery(r.RawQuery)
	return q
}

func (r recorded) jsonBody(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		t.Fatalf("el cuerpo no es un objeto JSON (%q): %v", r.Body, err)
	}
	return m
}

// fake es un servidor que sirve a la vez el descubrimiento y las tres APIs.
type fake struct {
	t      *testing.T
	Server *httptest.Server

	mu       sync.Mutex
	routes   map[string]http.HandlerFunc
	reqs     []recorded
	discHits int

	// discDoc devuelve el documento de descubrimiento; por omisión, uno con las
	// tres APIs en este mismo servidor.
	discDoc func(hit int) string
	// discHandler, si existe, atiende el descubrimiento en vez del documento.
	discHandler http.HandlerFunc
	discCache   string
	discDelay   time.Duration
}

func newFake(t *testing.T) *fake {
	t.Helper()
	f := &fake{t: t, routes: map[string]http.HandlerFunc{}, discCache: "public, max-age=60"}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Server.Close)
	f.discDoc = func(int) string { return f.docWith(f.Server.URL+speechBase, f.Server.URL+callsBase) }
	return f
}

func (f *fake) docWith(speech, calls string) string {
	u := f.Server.URL
	var products []string
	if speech != "" {
		products = append(products, fmt.Sprintf(`{"code":"speech","name":"Speech","api_base_url":%q,"app_url":"https://speech.test"}`, speech))
	}
	if calls != "" {
		products = append(products, fmt.Sprintf(`{"code":"calls","name":"Calls","api_base_url":%q,"app_url":"https://calls.test"}`, calls))
	}
	return fmt.Sprintf(`{"version":1,"account":{"api_base_url":%q,"app_url":"https://account.test"},"products":[%s]}`,
		u+accountBase, strings.Join(products, ","))
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if r.URL.Path == discoveryPath {
		f.mu.Lock()
		f.discHits++
		hit := f.discHits
		f.reqs = append(f.reqs, recorded{Method: r.Method, Path: r.URL.Path, RawQuery: r.URL.RawQuery, Header: r.Header.Clone()})
		f.mu.Unlock()
		if f.discDelay > 0 {
			time.Sleep(f.discDelay)
		}
		if f.discHandler != nil {
			f.discHandler(w, r)
			return
		}
		doc := f.discDoc(hit)
		etag := fmt.Sprintf(`"%016x"`, crc64.Checksum([]byte(doc), crc64.MakeTable(crc64.ISO)))
		w.Header().Set("ETag", etag)
		if f.discCache != "" {
			w.Header().Set("Cache-Control", f.discCache)
		}
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, doc)
		return
	}
	f.mu.Lock()
	f.reqs = append(f.reqs, recorded{Method: r.Method, Path: r.URL.Path, RawPath: r.URL.EscapedPath(), RawQuery: r.URL.RawQuery, Header: r.Header.Clone(), Body: body})
	h := f.routes[r.Method+" "+r.URL.Path]
	f.mu.Unlock()
	if h == nil {
		http.Error(w, "ruta sin definir en la prueba: "+r.Method+" "+r.URL.Path, http.StatusTeapot)
		return
	}
	r.Body = io.NopCloser(strings.NewReader(string(body)))
	h(w, r)
}

// on registra la respuesta de una ruta ("GET /speech/api/v1/audios").
func (f *fake) on(route string, h http.HandlerFunc) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes[route] = h
}

// reply responde siempre con un estado y un cuerpo JSON.
func (f *fake) reply(route string, status int, body string) {
	f.on(route, func(w http.ResponseWriter, r *http.Request) {
		if body != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
}

// sequence responde con una lista de respuestas, una por petición; la última se
// repite.
type reply struct {
	status int
	body   string
	header map[string]string
}

func (f *fake) sequence(route string, rs ...reply) {
	var mu sync.Mutex
	i := 0
	f.on(route, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		rp := rs[min(i, len(rs)-1)]
		i++
		mu.Unlock()
		for k, v := range rp.header {
			w.Header().Set(k, v)
		}
		if rp.body != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(rp.status)
		_, _ = io.WriteString(w, rp.body)
	})
}

// requests son las peticiones recibidas, sin las del descubrimiento.
func (f *fake) requests() []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []recorded
	for _, r := range f.reqs {
		if r.Path != discoveryPath {
			out = append(out, r)
		}
	}
	return out
}

func (f *fake) last() recorded {
	f.t.Helper()
	rs := f.requests()
	if len(rs) == 0 {
		f.t.Fatal("el servidor no recibió ninguna petición")
	}
	return rs[len(rs)-1]
}

func (f *fake) hits() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.discHits
}

// clock es un reloj que avanza a mano.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// testClient es el cliente de una prueba, con reloj, sueño y azar controlados.
type testClient struct {
	*Client
	clock  *clock
	mu     sync.Mutex
	sleeps []time.Duration
}

func newTestClient(t *testing.T, f *fake, opts ...Option) *testClient {
	t.Helper()
	t.Setenv("VOCEA_API_KEY", "")
	t.Setenv("VOCEA_ACCOUNT_URL", "")
	all := append([]Option{WithAPIKey(testKey), WithAccountURL(f.Server.URL)}, opts...)
	c, err := New(all...)
	if err != nil {
		t.Fatal(err)
	}
	tc := &testClient{Client: c, clock: newClock()}
	c.now = tc.clock.Now
	c.jitter = func() float64 { return 1 }
	c.sleep = func(ctx context.Context, d time.Duration) error {
		tc.mu.Lock()
		tc.sleeps = append(tc.sleeps, d)
		tc.mu.Unlock()
		return ctx.Err()
	}
	return tc
}

func (tc *testClient) slept() []time.Duration {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return append([]time.Duration(nil), tc.sleeps...)
}

func bg() context.Context { return context.Background() }

func mustNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
}

func contextWithCancel() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func errorsIs(err, target error) bool { return errors.Is(err, target) }

func signForTest(secret, ts, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + body))
	return hex.EncodeToString(mac.Sum(nil))
}
