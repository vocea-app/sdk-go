package vocea

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"
)

const (
	// DefaultAccountURL es el único host escrito en el SDK. Las bases de la
	// cuenta y de cada producto salen del descubrimiento que publica.
	DefaultAccountURL = "https://account.vocea.app"

	defaultTimeout    = 120 * time.Second
	defaultMaxRetries = 2
)

// secret oculta la clave en cualquier impresión (%v, %+v, %#v, %s).
type secret string

func (s secret) redacted() string {
	k := string(s)
	if len(k) >= 12 {
		return k[:12] + "…"
	}
	return "vca_…"
}

func (s secret) String() string   { return s.redacted() }
func (s secret) GoString() string { return s.redacted() }
func (s secret) Format(f fmt.State, _ rune) {
	_, _ = f.Write([]byte(s.redacted()))
}

// Client es el cliente de Vocea: una clave de API de organización y tres
// espacios de nombres (Account, Speech, Calls) más la puerta genérica Do.
// Es seguro para uso concurrente. Construirlo no hace red: el descubrimiento se
// pide en la primera llamada a un producto.
type Client struct {
	Account *AccountService
	Speech  *SpeechService
	Calls   *CallsService

	apiKey         secret
	accountURL     string
	allowLocalHTTP bool
	timeout        time.Duration
	maxRetries     int
	userAgent      string
	hc             *http.Client
	disc           *discoveryCache

	// Relojes y azar inyectables, para las pruebas.
	now    func() time.Time
	sleep  func(ctx context.Context, d time.Duration) error
	jitter func() float64
}

// New construye el cliente. La clave sale de WithAPIKey o de VOCEA_API_KEY y
// tiene que empezar por vca_; el host de la cuenta, de WithAccountURL,
// VOCEA_ACCOUNT_URL o DefaultAccountURL. Un error de configuración responde a
// errors.Is(err, ErrConfig).
func New(opts ...Option) (*Client, error) {
	var cfg config
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}

	key := cfg.apiKey
	if key == "" {
		key = os.Getenv("VOCEA_API_KEY")
	}
	if key == "" {
		return nil, configErr("falta la clave de API: pásela con WithAPIKey o en VOCEA_API_KEY")
	}
	if !strings.HasPrefix(key, "vca_") {
		return nil, configErr("la credencial no es una clave de API de Vocea (debe empezar por vca_)")
	}

	acc := cfg.accountURL
	if acc == "" {
		acc = os.Getenv("VOCEA_ACCOUNT_URL")
	}
	if acc == "" {
		acc = DefaultAccountURL
	}
	acc = strings.TrimRight(strings.TrimSpace(acc), "/")
	u, err := url.Parse(acc)
	if err != nil || u.Host == "" {
		return nil, configErr("la URL de la cuenta no es válida: %q", acc)
	}
	allowLocal := false
	switch {
	case u.Scheme == "https":
	case u.Scheme == "http" && isLocalHost(u.Hostname()):
		allowLocal = true
	default:
		return nil, configErr("la URL de la cuenta debe ser https:// (http:// solo para localhost): %q", acc)
	}

	timeout := defaultTimeout
	if cfg.timeoutSet {
		if cfg.timeout <= 0 {
			return nil, configErr("el timeout debe ser positivo")
		}
		timeout = cfg.timeout
	}
	retries := defaultMaxRetries
	if cfg.retriesSet {
		if cfg.maxRetries < 0 {
			return nil, configErr("los reintentos no pueden ser negativos")
		}
		retries = cfg.maxRetries
	}
	hc := cfg.httpClient
	if hc == nil {
		hc = &http.Client{}
	}

	ua := fmt.Sprintf("vocea-sdk-go/%s go/%s", Version, runtime.Version())
	if s := strings.TrimSpace(cfg.appInfo); s != "" {
		ua += " " + s
	}

	c := &Client{
		apiKey:         secret(key),
		accountURL:     acc,
		allowLocalHTTP: allowLocal,
		timeout:        timeout,
		maxRetries:     retries,
		userAgent:      ua,
		hc:             hc,
		now:            time.Now,
		sleep:          sleepCtx,
		jitter:         defaultJitter,
	}
	c.disc = &discoveryCache{c: c}
	c.Account = newAccountService(c)
	c.Speech = newSpeechService(c)
	c.Calls = newCallsService(c)
	return c, nil
}

// String no muestra la clave completa: solo vca_ y los 8 primeros hex. Tiene
// receptor por valor para que también oculte la clave al imprimir un Client
// (no un puntero): fmt no llama a los métodos de los campos no exportados.
func (c Client) String() string {
	return fmt.Sprintf("vocea.Client{apiKey: %s, accountURL: %s}", c.apiKey, c.accountURL)
}

// GoString evita que %#v vuelque la configuración.
func (c Client) GoString() string { return c.String() }

// Do es la puerta genérica: llama a cualquier ruta de cualquier producto que
// publique el descubrimiento ("account" incluido), con la misma tubería que
// los métodos tipados (autenticación, reintentos, errores). path es relativo a
// la base del producto y empieza por "/". body, si no es nil, se envía como
// JSON; out, si no es nil, recibe el JSON de la respuesta (un 204 no lo toca).
// Use WithQuery, WithHeader y WithForm para el resto.
func (c *Client) Do(ctx context.Context, product, method, path string, body any, out any, opts ...RequestOption) error {
	ro := collectOptions(opts)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	query := url.Values{}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		if q, err := url.ParseQuery(path[i+1:]); err == nil {
			query = q
		}
		path = path[:i]
	}
	for k, vs := range ro.query {
		for _, v := range vs {
			query.Add(k, v)
		}
	}
	r := &request{
		product:        product,
		method:         strings.ToUpper(method),
		path:           path,
		query:          query,
		header:         ro.header,
		idempotencyKey: ro.idempotencyKey,
		opts:           ro,
	}
	if ro.form != nil {
		data, ct, err := ro.form.encode()
		if err != nil {
			return err
		}
		r.body, r.contentType = data, ct
	} else if body != nil {
		if err := r.setJSON(body); err != nil {
			return err
		}
	}
	resp, err := c.exec(ctx, r)
	if err != nil {
		return err
	}
	return decodeModel(resp.Body, out)
}
