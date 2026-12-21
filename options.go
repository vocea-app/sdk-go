package vocea

import (
	"net/http"
	"time"
)

// Option configura el cliente en New.
type Option func(*config)

type config struct {
	apiKey     string
	accountURL string
	timeout    time.Duration
	timeoutSet bool
	maxRetries int
	retriesSet bool
	appInfo    string
	httpClient *http.Client
}

// WithAPIKey fija la clave de API de organización (vca_...). Si no se pasa, o
// se pasa vacía, se lee VOCEA_API_KEY.
func WithAPIKey(key string) Option { return func(c *config) { c.apiKey = key } }

// WithAccountURL fija el host de la cuenta, de donde sale el descubrimiento.
// Si no se pasa se lee VOCEA_ACCOUNT_URL y, en su defecto,
// https://account.vocea.app. Solo se admite http:// para localhost,
// 127.0.0.1 y [::1] (pruebas).
func WithAccountURL(u string) Option { return func(c *config) { c.accountURL = u } }

// WithTimeout fija el tiempo máximo por petición, de extremo a extremo (por
// omisión 120 s). Se puede cambiar en una llamada con WithRequestTimeout.
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout, c.timeoutSet = d, true }
}

// WithMaxRetries fija los reintentos por petición (por omisión 2, o sea hasta
// 3 intentos). 0 los desactiva.
func WithMaxRetries(n int) Option {
	return func(c *config) { c.maxRetries, c.retriesSet = n, true }
}

// WithAppInfo añade un texto libre ("mi-app/1.2.3") al User-Agent.
func WithAppInfo(s string) Option { return func(c *config) { c.appInfo = s } }

// WithHTTPClient usa un *http.Client propio (pruebas, proxies, transporte con
// trazas). No se modifica.
func WithHTTPClient(h *http.Client) Option { return func(c *config) { c.httpClient = h } }

// RequestOption cambia una sola llamada.
type RequestOption func(*requestOptions)

type requestOptions struct {
	timeout        time.Duration
	maxRetries     int
	maxRetriesSet  bool
	idempotencyKey string
	query          map[string][]string
	header         http.Header
	form           *formSpec
}

// WithRequestTimeout cambia el tiempo máximo de esta llamada.
func WithRequestTimeout(d time.Duration) RequestOption {
	return func(o *requestOptions) { o.timeout = d }
}

// WithRequestMaxRetries cambia los reintentos de esta llamada (0 = ninguno).
func WithRequestMaxRetries(n int) RequestOption {
	return func(o *requestOptions) { o.maxRetries, o.maxRetriesSet = n, true }
}

// WithIdempotencyKey fija la clave de idempotencia. Solo la usan los métodos
// que la admiten (Calls.Calls.Create y Calls.Orders.Create, que generan una si
// no se da) y Do; en los demás se ignora.
func WithIdempotencyKey(k string) RequestOption {
	return func(o *requestOptions) { o.idempotencyKey = k }
}

// WithQuery añade parámetros de query a una llamada hecha con Do.
func WithQuery(q map[string][]string) RequestOption {
	return func(o *requestOptions) { o.query = q }
}

// WithHeader añade una cabecera a una llamada hecha con Do. No puede pisar
// Authorization.
func WithHeader(key, value string) RequestOption {
	return func(o *requestOptions) {
		if o.header == nil {
			o.header = http.Header{}
		}
		o.header.Add(key, value)
	}
}

// WithForm envía el cuerpo de una llamada hecha con Do como multipart (el
// argumento body de Do se ignora). fields se repite tantas veces como valores.
func WithForm(fields map[string][]string, files ...FormFile) RequestOption {
	return func(o *requestOptions) { o.form = &formSpec{fields: fields, files: files} }
}

func collectOptions(opts []RequestOption) *requestOptions {
	ro := &requestOptions{}
	for _, o := range opts {
		if o != nil {
			o(ro)
		}
	}
	return ro
}
