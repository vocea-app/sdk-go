package vocea

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func apiErr(status int, header map[string]string, body string) *APIError {
	h := http.Header{}
	for k, v := range header {
		h.Set(k, v)
	}
	return newAPIError(status, h, []byte(body), "speech", time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC))
}

func TestErrorFormatAccountAndCalls(t *testing.T) {
	e := apiErr(422, map[string]string{"X-Request-Id": "req-9"},
		`{"error":{"code":"success_url_not_allowed","message":"origen no permitido","field":"success_url","details":{"allowed":["a"]}}}`)
	if e.Status != 422 || e.RawCode != "success_url_not_allowed" || e.Code != "success_url_not_allowed" ||
		e.Message != "origen no permitido" || e.Field != "success_url" || e.RequestID != "req-9" ||
		e.Details["allowed"] == nil || e.Product != "speech" {
		t.Fatalf("%+v", e)
	}
	if !errors.Is(e, ErrBadRequest) || errors.Is(e, ErrNotFound) {
		t.Fatal("422 es ErrBadRequest")
	}
	want := "vocea: speech 422 success_url_not_allowed: origen no permitido [request_id=req-9]"
	if e.Error() != want {
		t.Fatalf("Error() = %q", e.Error())
	}
}

func TestErrorFormatSpeech(t *testing.T) {
	e := apiErr(402, nil, `{"statusCode":402,"errorCode":"INSUFFICIENT_BALANCE","details":{"required":1.5,"available":0}}`)
	if e.RawCode != "INSUFFICIENT_BALANCE" || e.Code != "insufficient_balance" || e.Details["required"] != 1.5 {
		t.Fatalf("%+v", e)
	}
	if e.Message != "Saldo insuficiente" {
		t.Fatalf("mensaje = %q", e.Message)
	}
	if !errors.Is(e, ErrPaymentRequired) {
		t.Fatal("402 es ErrPaymentRequired")
	}

	// Solo statusCode: sin código.
	e = apiErr(401, nil, `{"statusCode":401}`)
	if e.RawCode != "" || e.Code != "unauthenticated" || e.Message != "API key ausente, inválida o revocada" {
		t.Fatalf("%+v", e)
	}
	if len(e.Details) != 0 || e.Details == nil {
		t.Fatalf("details debe ser un mapa vacío: %#v", e.Details)
	}
	if !errors.Is(e, ErrUnauthenticated) {
		t.Fatal("401")
	}
	e = apiErr(400, nil, `{"statusCode":400}`)
	if e.Code != "bad_request" || !errors.Is(e, ErrBadRequest) {
		t.Fatalf("%+v", e)
	}
}

func TestErrorInsufficientScope(t *testing.T) {
	for name, body := range map[string]string{
		"speech": `{"statusCode":403,"errorCode":"INSUFFICIENT_SCOPE","details":{"scope":"speech:generate"}}`,
		"cuenta": `{"error":{"code":"insufficient_scope","message":"falta","details":{"scope":"speech:generate"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			e := apiErr(403, nil, body)
			if e.Code != "insufficient_scope" || e.RequiredScope() != "speech:generate" {
				t.Fatalf("%+v", e)
			}
			if !errors.Is(e, ErrInsufficientScope) || !errors.Is(e, ErrPermissionDenied) {
				t.Fatal("insufficient_scope es ErrInsufficientScope y ErrPermissionDenied")
			}
			if errors.Is(e, ErrAPIKeyNotAllowed) || errors.Is(e, ErrProductNotEntitled) || errors.Is(e, ErrBadRequest) {
				t.Fatal("clases de más")
			}
			if !strings.HasSuffix(e.Error(), "(scope: speech:generate)") && !strings.Contains(e.Error(), " (scope: speech:generate)") {
				t.Fatalf("Error() = %q", e.Error())
			}
		})
	}
	if apiErr(403, nil, `{"statusCode":403}`).RequiredScope() != "" {
		t.Fatal("RequiredScope sin código")
	}
}

func TestErrorClassesByCodeThenStatus(t *testing.T) {
	cases := []struct {
		status int
		body   string
		is     []error
		isNot  []error
	}{
		{403, `{"statusCode":403,"errorCode":"API_KEY_NOT_ALLOWED"}`, []error{ErrAPIKeyNotAllowed, ErrPermissionDenied}, []error{ErrInsufficientScope}},
		{403, `{"error":{"code":"product_not_entitled","message":"x"}}`, []error{ErrProductNotEntitled, ErrPermissionDenied}, []error{ErrAPIKeyNotAllowed}},
		{403, `{"statusCode":403,"errorCode":"ORGANIZATION_NOT_FOUND"}`, []error{ErrPermissionDenied}, []error{ErrNotFound}},
		{403, `{"statusCode":403,"errorCode":"FORBIDDEN"}`, []error{ErrPermissionDenied}, []error{ErrInsufficientScope}},
		{404, `{"error":{"code":"organization_not_found","message":"x"}}`, []error{ErrNotFound}, []error{ErrPermissionDenied}},
		{409, ``, []error{ErrConflict}, nil},
		{429, `{"error":{"code":"rate_limited","message":"x"}}`, []error{ErrRateLimited}, []error{ErrServer}},
		{500, ``, []error{ErrServer}, []error{ErrServiceUnavailable}},
		{502, `<html>`, []error{ErrServer}, []error{ErrServiceUnavailable}},
		{503, ``, []error{ErrServiceUnavailable, ErrServer}, nil},
		{504, ``, []error{ErrServer}, nil},
		{400, ``, []error{ErrBadRequest}, []error{ErrNotFound}},
		{418, ``, nil, []error{ErrBadRequest, ErrServer, ErrNotFound, ErrConnection, ErrConfig}},
	}
	for _, tc := range cases {
		e := apiErr(tc.status, nil, tc.body)
		for _, want := range tc.is {
			if !errors.Is(e, want) {
				t.Errorf("%d %q: debía responder a %v", tc.status, tc.body, want)
			}
		}
		for _, no := range tc.isNot {
			if errors.Is(e, no) {
				t.Errorf("%d %q: no debía responder a %v", tc.status, tc.body, no)
			}
		}
	}
}

func TestErrorFallbackCodesByStatus(t *testing.T) {
	want := map[int]string{400: "bad_request", 401: "unauthenticated", 402: "payment_required", 403: "forbidden", 404: "not_found",
		405: "method_not_allowed", 409: "conflict", 413: "payload_too_large", 415: "unsupported_media_type", 422: "unprocessable_entity",
		429: "rate_limited", 500: "internal_error", 502: "bad_gateway", 503: "service_unavailable", 504: "gateway_timeout",
		418: "http_418", 507: "http_507"}
	for status, code := range want {
		if got := apiErr(status, nil, "").Code; got != code {
			t.Errorf("%d: code = %q, esperaba %q", status, got, code)
		}
	}
}

func TestErrorHTMLBody(t *testing.T) {
	html := `<!DOCTYPE html><html><body><h1>502 Bad Gateway</h1>cloudflare</body></html>`
	e := apiErr(502, nil, html)
	if e.Code != "bad_gateway" || e.RawCode != "" || string(e.Body) != html || e.Message != "Puerta de enlace inválida" {
		t.Fatalf("%+v", e)
	}
	big := apiErr(500, nil, strings.Repeat("x", 100<<10))
	if len(big.Body) != 64<<10 {
		t.Fatalf("Body = %d bytes; el tope es 64 KiB", len(big.Body))
	}
	if !strings.HasPrefix(apiErr(500, nil, `{"foo":1}`).Message, "Error interno") {
		t.Fatal("JSON sin las formas conocidas usa el texto por estado")
	}
}

func TestErrorRetryAfter(t *testing.T) {
	e := apiErr(429, map[string]string{"Retry-After": "7"}, `{"error":{"code":"rate_limited","message":"x"}}`)
	if e.RetryAfter != 7*time.Second || !e.retryAfterSet {
		t.Fatalf("%+v", e)
	}
	e = apiErr(429, map[string]string{"Retry-After": "Mon, 21 Dec 2026 12:00:30 GMT"}, "")
	if e.RetryAfter != 30*time.Second {
		t.Fatalf("RetryAfter con fecha HTTP = %v", e.RetryAfter)
	}
	e = apiErr(429, nil, `{"error":{"code":"rate_limited","message":"x","details":{"retry_after_s":12}}}`)
	if e.RetryAfter != 12*time.Second || e.retryAfterSet {
		t.Fatalf("details.retry_after_s: %v set=%v (no cuenta como cabecera para reintentar)", e.RetryAfter, e.retryAfterSet)
	}
	e = apiErr(503, map[string]string{"Retry-After": "basura"}, "")
	if e.RetryAfter != 0 || e.retryAfterSet {
		t.Fatalf("%+v", e)
	}
}

func TestErrorsFromRequestsCarryRequestIDAndProduct(t *testing.T) {
	f := newFake(t)
	f.on("GET "+callsBase+"/workspaces/w9", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "abc-123")
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"error":{"code":"workspace_not_found","message":"no existe"}}`))
	})
	c := newTestClient(t, f)
	_, err := c.Calls.Workspaces.Get(bg(), "w9")
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v", err)
	}
	if ae.Product != "calls" || ae.RequestID != "abc-123" || ae.Status != 404 || !errors.Is(err, ErrNotFound) {
		t.Fatalf("%+v", ae)
	}
	if err.Error() != "vocea: calls 404 workspace_not_found: no existe [request_id=abc-123]" {
		t.Fatalf("Error() = %q", err.Error())
	}
}

func TestNonAPIErrorsAnswerToSentinels(t *testing.T) {
	cases := []struct {
		err  error
		is   error
		isNo error
	}{
		{&ConnectionError{Err: errors.New("x")}, ErrConnection, ErrTimeout},
		{&ConnectionError{Err: errors.New("x"), timeout: true}, ErrTimeout, ErrDiscovery},
		{&DiscoveryError{Message: "m"}, ErrDiscovery, ErrConnection},
		{&ProductUnavailableError{Product: "x"}, ErrProductUnavailable, ErrDiscovery},
		{argErr("x"), ErrInvalidArgument, ErrConfig},
		{configErr("x"), ErrConfig, ErrInvalidArgument},
	}
	for _, tc := range cases {
		if !errors.Is(tc.err, tc.is) || errors.Is(tc.err, tc.isNo) {
			t.Errorf("%T: Is(%v)=%v Is(%v)=%v", tc.err, tc.is, errors.Is(tc.err, tc.is), tc.isNo, errors.Is(tc.err, tc.isNo))
		}
	}
}

func TestDecodingFailureIsNotSilent(t *testing.T) {
	f := newFake(t)
	f.reply(meRoute, 200, `{"id": 5}`) // id numérico en vez de cadena
	c := newTestClient(t, f)
	_, err := c.Account.Me(bg())
	if err == nil || !strings.Contains(err.Error(), "respuesta ilegible") {
		t.Fatalf("err = %v", err)
	}
}
