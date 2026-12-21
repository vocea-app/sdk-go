package vocea

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
)

// request es una petición ya armada para la tubería única: todos los métodos
// de Account, Speech y Calls terminan en Client.exec.
type request struct {
	product     string
	method      string
	path        string
	query       url.Values
	body        []byte
	contentType string
	header      http.Header
	// idempotencyKey, si no está vacía, se envía como Idempotency-Key y hace
	// seguro repetir un POST tras enviarlo.
	idempotencyKey string
	// download deja el cuerpo sin leer (response.Stream); el timeout cubre solo
	// hasta las cabeceras.
	download bool
	opts     *requestOptions
}

func (r *request) setJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("vocea: serializar la petición: %w", err)
	}
	r.body, r.contentType = b, "application/json"
	return nil
}

// response es una respuesta 2xx.
type response struct {
	Status int
	Header http.Header
	Body   []byte
	Stream io.ReadCloser
}

// Download es el resultado de una descarga binaria. El llamador cierra Body.
type Download struct {
	Body io.ReadCloser
	// ContentType es el tipo MIME de la respuesta (audio/mpeg...).
	ContentType string
	// ContentLength es el tamaño anunciado, o -1 si no vino.
	ContentLength int64
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()
	return err
}

// exec envía la petición con reintentos (§2.5).
func (c *Client) exec(ctx context.Context, r *request) (*response, error) {
	ro := r.opts
	if ro == nil {
		ro = &requestOptions{}
	}
	maxRetries := c.maxRetries
	if ro.maxRetriesSet {
		maxRetries = max(ro.maxRetries, 0)
	}
	timeout := c.timeout
	if ro.timeout > 0 {
		timeout = ro.timeout
	}
	safe := isSafeMethod(r.method) || r.idempotencyKey != ""
	refreshed := false

	for attempt := 0; ; attempt++ {
		base, err := c.baseFor(ctx, r.product, false)
		if err != nil {
			return nil, err
		}
		resp, err := c.attempt(ctx, base, r, timeout)
		if err == nil {
			return resp, nil
		}

		retry, refresh := false, false
		var wait time.Duration
		var ce *ConnectionError
		var ae *APIError
		switch {
		case errors.As(err, &ce):
			if ctx.Err() == nil {
				if ce.beforeSend {
					retry, refresh = true, true
				} else if safe {
					retry = true
				}
			}
		case errors.As(err, &ae):
			switch {
			case ae.Status == http.StatusTooManyRequests:
				retry = ae.retryAfterSet
			case ae.Status == http.StatusBadGateway || ae.Status == http.StatusServiceUnavailable || ae.Status == http.StatusGatewayTimeout:
				retry = safe && ae.Code != settlementCode
			case ae.Status == http.StatusConflict:
				retry = safe && ae.Code == idemInProgress
			}
			if retry && ae.retryAfterSet {
				if ae.RetryAfter > maxRetryAfter {
					retry = false
				}
				wait = ae.RetryAfter
			}
		}
		if !retry || attempt >= maxRetries {
			return nil, err
		}
		if ae == nil || !ae.retryAfterSet {
			wait = c.backoff(attempt)
		}
		if err := c.sleep(ctx, wait); err != nil {
			return nil, err
		}
		if refresh && !refreshed {
			// Si la base del producto se movió, el reintento va a la nueva.
			// Si el descubrimiento tampoco responde se sigue con la copia.
			refreshed = true
			_, _ = c.disc.get(ctx, true)
		}
	}
}

// attempt hace un intento. Devuelve *APIError si la API respondió no 2xx y
// *ConnectionError si no hubo respuesta.
func (c *Client) attempt(ctx context.Context, base string, r *request, timeout time.Duration) (*response, error) {
	actx, cancel := context.WithCancel(ctx)
	var timedOut atomic.Bool
	timer := time.AfterFunc(timeout, func() {
		timedOut.Store(true)
		cancel()
	})
	finish := func() {
		timer.Stop()
		cancel()
	}

	target := base + r.path
	if len(r.query) > 0 {
		target += "?" + r.query.Encode()
	}
	var body io.Reader
	if r.body != nil {
		body = bytes.NewReader(r.body)
	}
	req, err := http.NewRequestWithContext(actx, r.method, target, body)
	if err != nil {
		finish()
		return nil, fmt.Errorf("vocea: armar la petición: %w", err)
	}
	for k, vs := range r.header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+string(c.apiKey))
	req.Header.Set("User-Agent", c.userAgent)
	if r.download {
		req.Header.Set("Accept", "*/*")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	if r.contentType != "" {
		req.Header.Set("Content-Type", r.contentType)
	}
	if r.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", r.idempotencyKey)
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		finish()
		return nil, c.connError(ctx, r.product, err, timedOut.Load(), timeout)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		resp.Body.Close()
		finish()
		return nil, newAPIError(resp.StatusCode, resp.Header, data, r.product, c.now())
	}

	if r.download {
		// El timeout cubre solo hasta las cabeceras; el ctx sigue mandando.
		timer.Stop()
		return &response{Status: resp.StatusCode, Header: resp.Header, Stream: &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}}, nil
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	to := timedOut.Load()
	finish()
	if err != nil {
		return nil, c.connError(ctx, r.product, err, to, timeout)
	}
	return &response{Status: resp.StatusCode, Header: resp.Header, Body: data}, nil
}

// connError clasifica un fallo sin respuesta HTTP.
func (c *Client) connError(ctx context.Context, product string, err error, timedOut bool, timeout time.Duration) *ConnectionError {
	ce := &ConnectionError{Product: product, Err: err}
	switch {
	case timedOut:
		ce.timeout = true
		ce.Err = fmt.Errorf("sin respuesta en %s: %w", timeout, context.DeadlineExceeded)
	case ctx.Err() != nil:
		ce.timeout = errors.Is(ctx.Err(), context.DeadlineExceeded)
		ce.Err = ctx.Err()
	default:
		var ne net.Error
		ce.timeout = errors.As(err, &ne) && ne.Timeout()
		ce.beforeSend = isBeforeSend(err)
	}
	return ce
}

// isBeforeSend: fallos en los que la petición no llegó a salir (DNS, conexión
// rechazada); repetirla es seguro con cualquier método.
func isBeforeSend(err error) bool {
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// newIdempotencyKey genera un UUID v4.
func newIdempotencyKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("vocea: sin fuente de azar: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ---- ayudas para armar peticiones

// callJSON es la forma corriente: JSON de ida y de vuelta.
func (c *Client) callJSON(ctx context.Context, product, method, path string, query url.Values, body, out any, opts []RequestOption) error {
	r := &request{product: product, method: method, path: path, query: query, opts: collectOptions(opts)}
	if body != nil {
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

// callList es callJSON para respuestas que son una lista (sola o envuelta en
// key).
func callList[T any](ctx context.Context, c *Client, product, path string, query url.Values, key string, opts []RequestOption) ([]T, error) {
	r := &request{product: product, method: http.MethodGet, path: path, query: query, opts: collectOptions(opts)}
	resp, err := c.exec(ctx, r)
	if err != nil {
		return nil, err
	}
	return decodeSlice[T](resp.Body, key)
}

// callForm envía un multipart.
func (c *Client) callForm(ctx context.Context, product, method, path string, query url.Values, form *formSpec, out any, opts []RequestOption) error {
	data, ct, err := form.encode()
	if err != nil {
		return err
	}
	r := &request{product: product, method: method, path: path, query: query, body: data, contentType: ct, opts: collectOptions(opts)}
	resp, err := c.exec(ctx, r)
	if err != nil {
		return err
	}
	return decodeModel(resp.Body, out)
}

// callDownload pide un binario.
func (c *Client) callDownload(ctx context.Context, product, path string, query url.Values, opts []RequestOption) (*Download, error) {
	r := &request{product: product, method: http.MethodGet, path: path, query: query, download: true, opts: collectOptions(opts)}
	resp, err := c.exec(ctx, r)
	if err != nil {
		return nil, err
	}
	d := &Download{Body: resp.Stream, ContentType: resp.Header.Get("Content-Type"), ContentLength: -1}
	if resp.Header.Get("Content-Length") != "" {
		var n int64
		if _, err := fmt.Sscan(resp.Header.Get("Content-Length"), &n); err == nil {
			d.ContentLength = n
		}
	}
	return d, nil
}

// callIdempotent es un POST con Idempotency-Key: el SDK genera una si el
// llamador no dio ninguna y la mantiene igual en todos los reintentos. Devuelve
// la clave usada y si la respuesta fue una repetición (Idempotency-Replayed).
func (c *Client) callIdempotent(ctx context.Context, product, path string, body, out any, opts []RequestOption) (key string, replayed bool, err error) {
	ro := collectOptions(opts)
	key = ro.idempotencyKey
	if key == "" {
		key = newIdempotencyKey()
	}
	r := &request{product: product, method: http.MethodPost, path: path, idempotencyKey: key, opts: ro}
	if body != nil {
		if err := r.setJSON(body); err != nil {
			return key, false, err
		}
	}
	resp, err := c.exec(ctx, r)
	if err != nil {
		return key, false, err
	}
	replayed = resp.Header.Get("Idempotency-Replayed") == "true"
	return key, replayed, decodeModel(resp.Body, out)
}

// pathf arma una ruta escapando cada argumento: un id con "/", "?" o "#"
// cambiaría la ruta en silencio.
func pathf(format string, args ...string) string {
	escaped := make([]any, len(args))
	for i, a := range args {
		escaped[i] = url.PathEscape(a)
	}
	return fmt.Sprintf(format, escaped...)
}
