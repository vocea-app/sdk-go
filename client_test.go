package vocea

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewConfigErrors(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		opts []Option
	}{
		{"sin clave", nil, nil},
		{"clave vacía", nil, []Option{WithAPIKey("")}},
		{"clave sin vca_", nil, []Option{WithAPIKey("sk-123")}},
		{"clave sin vca_ en el entorno", map[string]string{"VOCEA_API_KEY": "token"}, nil},
		{"http no local", nil, []Option{WithAPIKey(testKey), WithAccountURL("http://account.vocea.app")}},
		{"http con host que empieza como local", nil, []Option{WithAPIKey(testKey), WithAccountURL("http://localhost.evil.com")}},
		{"esquema raro", nil, []Option{WithAPIKey(testKey), WithAccountURL("ftp://localhost")}},
		{"url sin host", nil, []Option{WithAPIKey(testKey), WithAccountURL("https://")}},
		{"timeout cero", nil, []Option{WithAPIKey(testKey), WithTimeout(0)}},
		{"reintentos negativos", nil, []Option{WithAPIKey(testKey), WithMaxRetries(-1)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("VOCEA_API_KEY", "")
			t.Setenv("VOCEA_ACCOUNT_URL", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			c, err := New(tc.opts...)
			if err == nil || c != nil {
				t.Fatalf("esperaba un error de configuración, obtuve %v", err)
			}
			if !errors.Is(err, ErrConfig) {
				t.Fatalf("el error no responde a ErrConfig: %v", err)
			}
		})
	}
}

func TestNewReadsEnvironment(t *testing.T) {
	t.Setenv("VOCEA_API_KEY", testKey)
	t.Setenv("VOCEA_ACCOUNT_URL", "http://127.0.0.1:9999/")
	c, err := New()
	mustNoErr(t, err)
	if string(c.apiKey) != testKey {
		t.Fatal("no leyó VOCEA_API_KEY")
	}
	if c.accountURL != "http://127.0.0.1:9999" {
		t.Fatalf("accountURL = %q: no leyó VOCEA_ACCOUNT_URL o no quitó la barra", c.accountURL)
	}
	if !c.allowLocalHTTP {
		t.Fatal("http a 127.0.0.1 debería permitirse")
	}
}

func TestNewExplicitBeatsEnvironment(t *testing.T) {
	t.Setenv("VOCEA_API_KEY", "vca_deentorno")
	t.Setenv("VOCEA_ACCOUNT_URL", "https://otra.example")
	c, err := New(WithAPIKey(testKey), WithAccountURL("https://qa-account.vocea.app/"))
	mustNoErr(t, err)
	if string(c.apiKey) != testKey || c.accountURL != "https://qa-account.vocea.app" {
		t.Fatalf("la opción explícita no ganó: %v %v", c.apiKey, c.accountURL)
	}
}

func TestNewDefaults(t *testing.T) {
	t.Setenv("VOCEA_ACCOUNT_URL", "")
	c, err := New(WithAPIKey(testKey))
	mustNoErr(t, err)
	if c.accountURL != "https://account.vocea.app" {
		t.Fatalf("host por omisión = %q", c.accountURL)
	}
	if c.timeout != 120*time.Second || c.maxRetries != 2 {
		t.Fatalf("timeout %v, reintentos %d", c.timeout, c.maxRetries)
	}
	if c.allowLocalHTTP {
		t.Fatal("https no es modo local")
	}
	for _, p := range []string{"localhost", "127.0.0.1", "[::1]"} {
		if _, err := New(WithAPIKey(testKey), WithAccountURL("http://"+p+":8080")); err != nil {
			t.Errorf("http://%s debería admitirse: %v", p, err)
		}
	}
}

func TestNewMakesNoNetworkRequests(t *testing.T) {
	f := newFake(t)
	_ = newTestClient(t, f)
	if f.hits() != 0 || len(f.requests()) != 0 {
		t.Fatal("construir el cliente hizo peticiones")
	}
}

func TestKeyNeverPrinted(t *testing.T) {
	f := newFake(t)
	c := newTestClient(t, f)
	secretHex := testKey[4:]
	for _, s := range []string{
		fmt.Sprintf("%v", c.Client), fmt.Sprintf("%+v", c.Client), fmt.Sprintf("%#v", c.Client), fmt.Sprintf("[%s]", c.Client),
		fmt.Sprintf("%v", *c.Client), fmt.Sprintf("%+v", c.Client.apiKey), fmt.Sprintf("%#v", c.Client.apiKey),
	} {
		if strings.Contains(s, secretHex) {
			t.Fatalf("la clave aparece en %q", s)
		}
	}
	if got := c.Client.String(); !strings.Contains(got, "vca_01234567…") {
		t.Fatalf("String() = %q; esperaba vca_ y 8 hex", got)
	}
	// Un error de red o de la API tampoco la lleva.
	f.reply("GET "+accountBase+"/me", 401, `{"error":{"code":"unauthenticated","message":"mala"}}`)
	_, err := c.Account.Me(bg())
	if err == nil || strings.Contains(err.Error(), secretHex) {
		t.Fatalf("error con la clave o sin error: %v", err)
	}
}

func TestRequestHeaders(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	f.reply("POST "+accountBase+"/organizations/o1/billing/checkout", 201, `{"checkout_id":"c","checkout_url":"https://pay"}`)
	c := newTestClient(t, f, WithAppInfo("mi-app/1.2.3"))

	_, err := c.Account.Me(bg())
	mustNoErr(t, err)
	_, err = c.Account.Billing.CreateCheckout(bg(), AccountBillingCreateCheckoutParams{PackageID: "p", OrganizationID: "o1"})
	mustNoErr(t, err)

	rs := f.requests()
	if len(rs) != 2 {
		t.Fatalf("peticiones = %d", len(rs))
	}
	ua := regexp.MustCompile(`^vocea-sdk-go/1\.0\.0 go/go[0-9.]+ mi-app/1\.2\.3$`)
	for _, r := range rs {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testKey {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); !ua.MatchString(got) {
			t.Errorf("User-Agent = %q", got)
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		for k := range r.Header {
			if strings.HasPrefix(strings.ToLower(k), "x-") {
				t.Errorf("cabecera propia %q", k)
			}
		}
	}
	if rs[0].Header.Get("Content-Type") != "" || rs[0].Header.Get("Idempotency-Key") != "" {
		t.Errorf("GET con Content-Type o Idempotency-Key: %v", rs[0].Header)
	}
	if rs[1].Header.Get("Content-Type") != "application/json" {
		t.Errorf("POST Content-Type = %q", rs[1].Header.Get("Content-Type"))
	}
	if rs[1].Header.Get("Idempotency-Key") != "" {
		t.Error("el pago no admite Idempotency-Key")
	}
}

func TestCustomHTTPClientIsUsed(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"id":"u1"}`)
	var n atomic.Int32
	hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		n.Add(1)
		return http.DefaultTransport.RoundTrip(r)
	})}
	c := newTestClient(t, f, WithHTTPClient(hc))
	_, err := c.Account.Me(bg())
	mustNoErr(t, err)
	if n.Load() != 2 { // descubrimiento + petición
		t.Fatalf("el transporte propio vio %d peticiones, esperaba 2", n.Load())
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVersionConstant(t *testing.T) {
	if Version != "1.0.0" {
		t.Fatalf("Version = %q", Version)
	}
}
