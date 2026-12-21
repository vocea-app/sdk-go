package vocea

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DiscoveryDocument es el documento de /.well-known/vocea.json (versión 1): de
// él salen las bases de la API de la cuenta y de cada producto. El SDK solo
// lleva escrito el host de la cuenta.
type DiscoveryDocument struct {
	Version  int                `json:"version"`
	Account  DiscoveryAccount   `json:"account"`
	Products []DiscoveryProduct `json:"products"`
	Raw      json.RawMessage    `json:"-"`
}

// DiscoveryAccount es la entrada de la cuenta.
type DiscoveryAccount struct {
	APIBaseURL string `json:"api_base_url"`
	AppURL     string `json:"app_url"`
}

// DiscoveryProduct es un producto publicado (calls, speech...).
type DiscoveryProduct struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	APIBaseURL string `json:"api_base_url"`
	AppURL     string `json:"app_url"`
}

const (
	discoveryPath       = "/.well-known/vocea.json"
	discoveryTimeout    = 10 * time.Second
	discoveryMinTTL     = 30 * time.Second
	discoveryMaxTTL     = time.Hour
	discoveryDefaultTTL = 300 * time.Second
	discoveryStaleMax   = 24 * time.Hour
	discoveryRetryAfter = 30 * time.Second
	discoveryMaxBody    = 1 << 20
)

// Discovery devuelve el documento vigente: el de la caché o, si caducó, el que
// se pide ahora (con If-None-Match). Una copia caducada hace menos de 24 h se
// sigue usando si la cuenta no responde.
func (c *Client) Discovery(ctx context.Context) (*DiscoveryDocument, error) {
	doc, err := c.disc.get(ctx, false)
	if err != nil {
		return nil, err
	}
	return doc.clone(), nil
}

// RefreshDiscovery pide el documento ya, saltándose la caché. Si falla y hay una
// copia utilizable, la conserva y no devuelve error.
func (c *Client) RefreshDiscovery(ctx context.Context) error {
	_, err := c.disc.get(ctx, true)
	return err
}

// Products devuelve los productos del documento vigente.
func (c *Client) Products(ctx context.Context) ([]DiscoveryProduct, error) {
	doc, err := c.disc.get(ctx, false)
	if err != nil {
		return nil, err
	}
	return doc.clone().Products, nil
}

func (d *DiscoveryDocument) clone() *DiscoveryDocument {
	cp := *d
	cp.Products = append([]DiscoveryProduct(nil), d.Products...)
	cp.Raw = append(json.RawMessage(nil), d.Raw...)
	return &cp
}

// baseFor resuelve la base de la API de un producto ("account" incluido).
func (c *Client) baseFor(ctx context.Context, product string, force bool) (string, error) {
	doc, err := c.disc.get(ctx, force)
	if err != nil {
		return "", err
	}
	if product == "account" {
		if base := doc.Account.APIBaseURL; c.baseAllowed(base) {
			return base, nil
		}
		return "", &ProductUnavailableError{Product: product, AccountURL: c.accountURL}
	}
	for _, p := range doc.Products {
		if p.Code == product {
			return p.APIBaseURL, nil
		}
	}
	return "", &ProductUnavailableError{Product: product, AccountURL: c.accountURL}
}

// baseAllowed dice si se puede enviar la clave a esa base: https siempre y, solo
// cuando la cuenta es local (pruebas), http a un host local.
func (c *Client) baseAllowed(base string) bool {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return c.allowLocalHTTP && isLocalHost(u.Hostname())
	}
	return false
}

func isLocalHost(h string) bool {
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

type discoveryFlight struct {
	done chan struct{}
	doc  *DiscoveryDocument
	err  error
}

// discoveryCache guarda el documento en memoria, con una sola petición en
// vuelo (single-flight) y copia caducada utilizable durante 24 h.
type discoveryCache struct {
	c *Client

	mu      sync.Mutex
	doc     *DiscoveryDocument
	etag    string
	expires time.Time
	retryAt time.Time
	flight  *discoveryFlight
}

func (d *discoveryCache) get(ctx context.Context, force bool) (*DiscoveryDocument, error) {
	d.mu.Lock()
	now := d.c.now()
	if !force && d.doc != nil {
		if now.Before(d.expires) {
			doc := d.doc
			d.mu.Unlock()
			return doc, nil
		}
		// Caducó, pero una revalidación falló hace poco: se sigue con la copia
		// sin volver a intentarlo antes de 30 s.
		if now.Before(d.retryAt) && now.Sub(d.expires) < discoveryStaleMax {
			doc := d.doc
			d.mu.Unlock()
			return doc, nil
		}
	}
	f := d.flight
	if f == nil {
		f = &discoveryFlight{done: make(chan struct{})}
		d.flight = f
		etag := ""
		if d.doc != nil {
			etag = d.etag
		}
		// La petición no depende del contexto de quien la lanzó: las demás
		// llamadas que esperan el mismo documento no deben fallar porque la
		// primera se cancele.
		go d.run(context.WithoutCancel(ctx), f, etag)
	}
	d.mu.Unlock()

	select {
	case <-f.done:
		return f.doc, f.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (d *discoveryCache) run(ctx context.Context, f *discoveryFlight, etag string) {
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()
	res, err := d.c.fetchDiscovery(ctx, etag)

	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.c.now()
	switch {
	case err == nil && res.notModified:
		d.expires = now.Add(res.ttl)
		d.retryAt = time.Time{}
		f.doc = d.doc
	case err == nil:
		d.doc, d.etag = res.doc, res.etag
		d.expires = now.Add(res.ttl)
		d.retryAt = time.Time{}
		f.doc = d.doc
	case d.doc != nil && now.Sub(d.expires) < discoveryStaleMax:
		d.retryAt = now.Add(discoveryRetryAfter)
		f.doc = d.doc
	default:
		f.err = &DiscoveryError{
			Message: "no se pudo leer el descubrimiento de " + d.c.accountURL,
			Err:     err,
		}
	}
	d.flight = nil
	close(f.done)
}

type discoveryResult struct {
	doc         *DiscoveryDocument
	etag        string
	ttl         time.Duration
	notModified bool
}

func (c *Client) fetchDiscovery(ctx context.Context, etag string) (*discoveryResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.accountURL+discoveryPath, nil)
	if err != nil {
		return nil, err
	}
	// El documento es público: no se envía la clave.
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	ttl := parseMaxAge(resp.Header.Get("Cache-Control"))

	switch resp.StatusCode {
	case http.StatusNotModified:
		if etag == "" {
			return nil, fmt.Errorf("respuesta 304 sin copia previa")
		}
		return &discoveryResult{notModified: true, ttl: ttl}, nil
	case http.StatusOK:
		body, err := io.ReadAll(io.LimitReader(resp.Body, discoveryMaxBody))
		if err != nil {
			return nil, err
		}
		doc, err := parseDiscovery(body, c.allowLocalHTTP)
		if err != nil {
			return nil, err
		}
		return &discoveryResult{doc: doc, etag: resp.Header.Get("ETag"), ttl: ttl}, nil
	}
	return nil, fmt.Errorf("estado HTTP %d", resp.StatusCode)
}

// parseMaxAge lee max-age de Cache-Control, acotado a [30 s, 3600 s]; sin
// max-age, 300 s.
func parseMaxAge(cc string) time.Duration {
	for _, part := range strings.Split(cc, ",") {
		part = strings.TrimSpace(part)
		if len(part) > 8 && strings.EqualFold(part[:8], "max-age=") {
			n, err := strconv.Atoi(strings.Trim(part[8:], `"`))
			if err != nil || n < 0 {
				continue
			}
			ttl := time.Duration(n) * time.Second
			if ttl < discoveryMinTTL {
				ttl = discoveryMinTTL
			}
			if ttl > discoveryMaxTTL {
				ttl = discoveryMaxTTL
			}
			return ttl
		}
	}
	return discoveryDefaultTTL
}

// parseDiscovery valida el documento (§1.4): versión exactamente 1, base de la
// cuenta absoluta, productos en una lista. Un producto mal formado, o con una
// base que no se puede usar de forma segura, se ignora sin tumbar al resto.
func parseDiscovery(body []byte, allowLocalHTTP bool) (*DiscoveryDocument, error) {
	var raw struct {
		Version  json.RawMessage   `json:"version"`
		Account  *DiscoveryAccount `json:"account"`
		Products json.RawMessage   `json:"products"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("el documento no es un objeto JSON: %w", err)
	}
	var version float64
	if err := json.Unmarshal(raw.Version, &version); err != nil {
		return nil, fmt.Errorf("el documento no trae version")
	}
	if version != 1 {
		return nil, fmt.Errorf("versión del descubrimiento no soportada: %v; actualiza el SDK", version)
	}
	if raw.Account == nil || !isAbsoluteURL(raw.Account.APIBaseURL) {
		return nil, fmt.Errorf("account.api_base_url no es una URL absoluta")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw.Products, &items); err != nil || items == nil {
		return nil, fmt.Errorf("products no es una lista")
	}

	doc := &DiscoveryDocument{
		Version: 1,
		Account: DiscoveryAccount{
			APIBaseURL: strings.TrimRight(raw.Account.APIBaseURL, "/"),
			AppURL:     raw.Account.AppURL,
		},
		Products: []DiscoveryProduct{},
		Raw:      append(json.RawMessage(nil), body...),
	}
	for _, it := range items {
		var p DiscoveryProduct
		if json.Unmarshal(it, &p) != nil || p.Code == "" || p.APIBaseURL == "" {
			continue
		}
		u, err := url.Parse(p.APIBaseURL)
		if err != nil || u.Host == "" {
			continue
		}
		switch {
		case u.Scheme == "https":
		case u.Scheme == "http" && allowLocalHTTP && isLocalHost(u.Hostname()):
		default:
			continue
		}
		p.APIBaseURL = strings.TrimRight(p.APIBaseURL, "/")
		doc.Products = append(doc.Products, p)
	}
	return doc, nil
}

func isAbsoluteURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && u.Host != ""
}
