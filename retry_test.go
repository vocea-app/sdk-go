package vocea

import (
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"testing"
	"time"
)

const (
	meRoute       = "GET " + accountBase + "/me"
	generateRoute = "POST " + speechBase + "/audios/generate"
	createCall    = "POST " + callsBase + "/workspaces/w1/calls"
)

func genReq() SpeechGenerateAudioRequest {
	return SpeechGenerateAudioRequest{Text: "hola", LanguageCode: "es-ES", VoiceID: "v1"}
}

func TestRetryGet503ThenOK(t *testing.T) {
	f := newFake(t)
	f.sequence(meRoute, reply{status: 503, body: `{"error":{"code":"platform_unavailable","message":"x"}}`}, reply{status: 200, body: `{"id":"u1"}`})
	c := newTestClient(t, f)
	me, err := c.Account.Me(bg())
	mustNoErr(t, err)
	if me.ID != "u1" || len(f.requests()) != 2 {
		t.Fatalf("id=%q peticiones=%d", me.ID, len(f.requests()))
	}
	if s := c.slept(); len(s) != 1 || s[0] != 500*time.Millisecond {
		t.Fatalf("esperas = %v", s)
	}
}

func TestBackoffProgressionAndExhaustion(t *testing.T) {
	f := newFake(t)
	f.reply(meRoute, 503, `{"error":{"code":"platform_unavailable","message":"x"}}`)
	c := newTestClient(t, f)
	_, err := c.Account.Me(bg())
	if !errors.Is(err, ErrServiceUnavailable) || !errors.Is(err, ErrServer) {
		t.Fatalf("err = %v", err)
	}
	if len(f.requests()) != 3 {
		t.Fatalf("intentos = %d; 1 + 2 reintentos", len(f.requests()))
	}
	s := c.slept()
	if len(s) != 2 || s[0] != 500*time.Millisecond || s[1] != time.Second {
		t.Fatalf("esperas = %v", s)
	}
	// tope de 8 s
	if got := c.backoff(10); got != 8*time.Second {
		t.Fatalf("backoff(10) = %v", got)
	}
	// azar en [0,5; 1,0)
	c.jitter = defaultJitter
	for i := 0; i < 200; i++ {
		d := c.backoff(2) // 2 s
		if d < time.Second || d >= 2*time.Second {
			t.Fatalf("backoff con azar fuera de rango: %v", d)
		}
	}
}

func TestMaxRetriesOptions(t *testing.T) {
	f := newFake(t)
	f.reply(meRoute, 503, `{}`)
	c := newTestClient(t, f, WithMaxRetries(0))
	_, _ = c.Account.Me(bg())
	if len(f.requests()) != 1 {
		t.Fatalf("WithMaxRetries(0): %d intentos", len(f.requests()))
	}
	c2 := newTestClient(t, f)
	_, _ = c2.Account.Me(bg(), WithRequestMaxRetries(1))
	if len(f.requests()) != 3 {
		t.Fatalf("WithRequestMaxRetries(1): %d intentos en total", len(f.requests())-1)
	}
}

func TestNoRetryOfPostAfterSend(t *testing.T) {
	f := newFake(t)
	f.reply(generateRoute, 503, `{"statusCode":503,"errorCode":"AUTH_UNAVAILABLE"}`)
	c := newTestClient(t, f)
	_, err := c.Speech.Audios.Generate(bg(), genReq())
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if len(f.requests()) != 1 {
		t.Fatalf("audios.generate se reintentó tras enviarse: %d", len(f.requests()))
	}
}

func TestNoRetryOfDeleteAndPatch(t *testing.T) {
	f := newFake(t)
	f.reply("DELETE "+speechBase+"/audios/a1", 503, `{}`)
	f.reply("PATCH "+speechBase+"/voices/v1", 502, `<html>`)
	c := newTestClient(t, f)
	if err := c.Speech.Audios.Delete(bg(), "a1"); err == nil {
		t.Fatal("esperaba error")
	}
	_, _ = c.Speech.Voices.Update(bg(), "v1", SpeechVoicesUpdateParams{Name: "x"})
	if len(f.requests()) != 2 {
		t.Fatalf("peticiones = %d; DELETE y PATCH no se repiten", len(f.requests()))
	}
}

func TestRetryPutIsSafe(t *testing.T) {
	f := newFake(t)
	f.sequence("PUT "+callsBase+"/workspaces/w1/agents/a1", reply{status: 502, body: `<html>`}, reply{status: 200, body: `{"id":"a1"}`})
	c := newTestClient(t, f)
	_, err := c.Calls.Agents.Replace(bg(), "w1", "a1", CallsAgentInput{Name: "n", VoiceID: "v"})
	mustNoErr(t, err)
	if len(f.requests()) != 2 {
		t.Fatalf("peticiones = %d", len(f.requests()))
	}
}

func TestRetry429(t *testing.T) {
	t.Run("con Retry-After se reintenta aunque sea POST", func(t *testing.T) {
		f := newFake(t)
		f.sequence(generateRoute,
			reply{status: 429, body: `{"statusCode":429}`, header: map[string]string{"Retry-After": "1"}},
			reply{status: 201, body: `{"id":"a1"}`})
		c := newTestClient(t, f)
		a, err := c.Speech.Audios.Generate(bg(), genReq())
		mustNoErr(t, err)
		if a.ID != "a1" || len(f.requests()) != 2 {
			t.Fatalf("id=%q peticiones=%d", a.ID, len(f.requests()))
		}
		if s := c.slept(); len(s) != 1 || s[0] != time.Second {
			t.Fatalf("esperas = %v; debía respetar Retry-After", s)
		}
	})
	t.Run("sin Retry-After no", func(t *testing.T) {
		f := newFake(t)
		f.reply(createCall, 429, `{"error":{"code":"too_many_imports","message":"x"}}`)
		c := newTestClient(t, f)
		_, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a", To: "+57", Authorized: true})
		if !errors.Is(err, ErrRateLimited) {
			t.Fatalf("err = %v", err)
		}
		if len(f.requests()) != 1 {
			t.Fatalf("peticiones = %d", len(f.requests()))
		}
	})
	t.Run("Retry-After de 120 s no se espera", func(t *testing.T) {
		f := newFake(t)
		f.reply(meRoute, 429, `{"error":{"code":"rate_limited","message":"x"}}`)
		f.sequence(meRoute, reply{status: 429, body: `{"error":{"code":"rate_limited","message":"x"}}`, header: map[string]string{"Retry-After": "120"}})
		c := newTestClient(t, f)
		_, err := c.Account.Me(bg())
		var ae *APIError
		if !errors.As(err, &ae) || ae.RetryAfter != 120*time.Second {
			t.Fatalf("err = %v", err)
		}
		if len(f.requests()) != 1 || len(c.slept()) != 0 {
			t.Fatalf("peticiones=%d esperas=%v", len(f.requests()), c.slept())
		}
	})
	t.Run("Retry-After de 60 s sí", func(t *testing.T) {
		f := newFake(t)
		f.sequence(meRoute, reply{status: 429, header: map[string]string{"Retry-After": "60"}}, reply{status: 200, body: `{}`})
		c := newTestClient(t, f)
		_, err := c.Account.Me(bg())
		mustNoErr(t, err)
		if s := c.slept(); len(s) != 1 || s[0] != 60*time.Second {
			t.Fatalf("esperas = %v", s)
		}
	})
}

func TestSettlementPendingIsNeverRetried(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+speechBase+"/audios/a1", 503, `{"statusCode":503,"errorCode":"SETTLEMENT_PENDING"}`)
	c := newTestClient(t, f)
	_, err := c.Speech.Audios.Get(bg(), "a1")
	var ae *APIError
	if !errors.As(err, &ae) || ae.Code != "settlement_pending" {
		t.Fatalf("err = %v", err)
	}
	if len(f.requests()) != 1 {
		t.Fatalf("SETTLEMENT_PENDING se reintentó: %d", len(f.requests()))
	}
}

func TestNoRetryOn500And4xx(t *testing.T) {
	for _, status := range []int{400, 401, 402, 403, 404, 409, 422, 500} {
		f := newFake(t)
		f.reply(meRoute, status, `{}`)
		c := newTestClient(t, f)
		_, _ = c.Account.Me(bg())
		if len(f.requests()) != 1 {
			t.Errorf("%d se reintentó (%d peticiones)", status, len(f.requests()))
		}
	}
}

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestCreateCallKeepsSameIdempotencyKeyAcrossRetries(t *testing.T) {
	f := newFake(t)
	f.sequence(createCall,
		reply{status: 503, body: `{"error":{"code":"platform_unavailable","message":"x"}}`},
		reply{status: 502, body: `<html>`},
		reply{status: 200, body: `{"id":"c1","kind":"real","status":"queued","scheduled":false}`, header: map[string]string{"Idempotency-Replayed": "true"}})
	c := newTestClient(t, f)
	got, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a1", To: "+573001112233", Authorized: true})
	mustNoErr(t, err)
	rs := f.requests()
	if len(rs) != 3 {
		t.Fatalf("intentos = %d", len(rs))
	}
	key := rs[0].Header.Get("Idempotency-Key")
	if !uuidV4.MatchString(key) {
		t.Fatalf("la clave generada no es un UUID v4: %q", key)
	}
	for i, r := range rs {
		if r.Header.Get("Idempotency-Key") != key {
			t.Fatalf("intento %d con otra clave: %q", i, r.Header.Get("Idempotency-Key"))
		}
	}
	if got.IdempotencyKey != key || !got.Replayed || got.ID != "c1" {
		t.Fatalf("resultado = %+v", got)
	}
}

func TestCreateCallUsesGivenKeyAndNewIsNotReplayed(t *testing.T) {
	f := newFake(t)
	f.reply(createCall, 201, `{"id":"c1","kind":"real","status":"queued"}`)
	c := newTestClient(t, f)
	got, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a1", To: "+57", Authorized: true}, WithIdempotencyKey("mi-clave-1"))
	mustNoErr(t, err)
	if f.last().Header.Get("Idempotency-Key") != "mi-clave-1" || got.IdempotencyKey != "mi-clave-1" || got.Replayed {
		t.Fatalf("resultado = %+v cabecera=%q", got, f.last().Header.Get("Idempotency-Key"))
	}
}

func TestIdempotencyInProgressIsRetried(t *testing.T) {
	f := newFake(t)
	f.sequence(createCall,
		reply{status: 409, body: `{"error":{"code":"idempotency_in_progress","message":"x"}}`},
		reply{status: 200, body: `{"id":"c1"}`, header: map[string]string{"Idempotency-Replayed": "true"}})
	c := newTestClient(t, f)
	got, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a1", To: "+57", Authorized: true})
	mustNoErr(t, err)
	if len(f.requests()) != 2 || !got.Replayed {
		t.Fatalf("peticiones=%d replayed=%v", len(f.requests()), got.Replayed)
	}
	// Otro 409 no se reintenta.
	f2 := newFake(t)
	f2.reply("DELETE "+callsBase+"/workspaces/w1/agents/a1", 409, `{"error":{"code":"agent_in_use","message":"x"}}`)
	c2 := newTestClient(t, f2)
	err = c2.Calls.Agents.Delete(bg(), "w1", "a1")
	if !errors.Is(err, ErrConflict) || len(f2.requests()) != 1 {
		t.Fatalf("err=%v peticiones=%d", err, len(f2.requests()))
	}
}

func TestOrdersCreateIdempotency(t *testing.T) {
	f := newFake(t)
	route := "POST " + callsBase + "/workspaces/w1/campaigns/c1/orders"
	f.sequence(route,
		reply{status: 504, body: `<html>`},
		reply{status: 200, body: `{"results":[{"external_id":"e1","order_id":"o1","result":"created","status":"pending"}],"summary":{"created":1},"replayed":false}`, header: map[string]string{"Idempotency-Replayed": "true"}})
	c := newTestClient(t, f)
	res, err := c.Calls.Orders.Create(bg(), "w1", "c1", CallsCreateOrdersRequest{
		Orders:          []CallsOrderInput{{ExternalID: "e1", Phone: "+573001112233"}},
		DataDeclaration: CallsDataDeclarationAcceptance{Accepted: true, Version: "2026-10"},
	})
	mustNoErr(t, err)
	rs := f.requests()
	if len(rs) != 2 || rs[0].Header.Get("Idempotency-Key") != rs[1].Header.Get("Idempotency-Key") {
		t.Fatalf("claves distintas o intentos = %d", len(rs))
	}
	if !uuidV4.MatchString(res.IdempotencyKey) || !res.Replayed || res.Summary.Created != 1 || res.Results[0].OrderID != "o1" {
		t.Fatalf("resultado = %+v", res)
	}
}

func TestTimeoutAfterSend(t *testing.T) {
	block := func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}
	t.Run("GET se reintenta", func(t *testing.T) {
		f := newFake(t)
		f.on(meRoute, block)
		c := newTestClient(t, f)
		_, err := c.Account.Me(bg(), WithRequestTimeout(40*time.Millisecond))
		var ce *ConnectionError
		if !errors.As(err, &ce) || !ce.Timeout() || !errors.Is(err, ErrTimeout) || !errors.Is(err, ErrConnection) {
			t.Fatalf("err = %v", err)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("la causa debería ser DeadlineExceeded")
		}
		if len(f.requests()) != 3 {
			t.Fatalf("intentos = %d", len(f.requests()))
		}
	})
	t.Run("POST sin clave no", func(t *testing.T) {
		f := newFake(t)
		f.on(generateRoute, block)
		c := newTestClient(t, f)
		_, err := c.Speech.Audios.Generate(bg(), genReq(), WithRequestTimeout(40*time.Millisecond))
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("err = %v", err)
		}
		if len(f.requests()) != 1 {
			t.Fatalf("intentos = %d; no debía repetirse tras enviarse", len(f.requests()))
		}
	})
	t.Run("POST con clave sí", func(t *testing.T) {
		f := newFake(t)
		f.on(createCall, block)
		c := newTestClient(t, f)
		_, err := c.Calls.Calls.Create(bg(), "w1", CallsCreateCallRequest{AgentID: "a", To: "+57", Authorized: true}, WithRequestTimeout(40*time.Millisecond))
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("err = %v", err)
		}
		if len(f.requests()) != 3 {
			t.Fatalf("intentos = %d", len(f.requests()))
		}
	})
}

func TestCallerContextCancelIsNotRetried(t *testing.T) {
	f := newFake(t)
	f.on(meRoute, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	c := newTestClient(t, f)
	cctx, cancel := contextWithCancel()
	go func() { time.Sleep(40 * time.Millisecond); cancel() }()
	_, err := c.Account.Me(cctx)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrConnection) || errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v", err)
	}
	if len(f.requests()) != 1 {
		t.Fatalf("intentos = %d", len(f.requests()))
	}
	// Un plazo del contexto es un timeout.
	dctx, cancel2 := context.WithTimeout(bg(), 30*time.Millisecond)
	defer cancel2()
	_, err = c.Account.Me(dctx)
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}

func TestBodyReadCutIsRetriedForGet(t *testing.T) {
	f := newFake(t)
	var n int
	f.on(meRoute, func(w http.ResponseWriter, r *http.Request) {
		n++
		if n == 1 {
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(200)
			_, _ = io.WriteString(w, `{"id":`)
			return // la conexión se corta con el cuerpo a medias
		}
		_, _ = io.WriteString(w, `{"id":"u1"}`)
	})
	c := newTestClient(t, f)
	me, err := c.Account.Me(bg())
	mustNoErr(t, err)
	if me.ID != "u1" || n != 2 {
		t.Fatalf("id=%q intentos=%d", me.ID, n)
	}
}
