package vocea

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Los tres vectores salen de la entrada de docs/WEBHOOKS.md de Calls, pero solo
// el primero (whSig) coincide con lo que dice el documento. Los otros dos que
// el documento da (6a737ab5... y 00355f40...) no son el HMAC-SHA256 de esas
// entradas: se comprobó con Python (hmac/hashlib) y con el emisor de Calls
// (internal/webhooks.Sign). Aquí van los valores calculados con el mismo
// algoritmo y las mismas entradas.
const (
	whSecret = "whsec_0123456789abcdef0123456789abcdef"
	whTS     = "1700000000"
	whBody   = `{"id":"3f2b8c1e-5d4a-4b7e-9c1d-0a1b2c3d4e5f","type":"call.ended","created_at":"2026-10-28T15:04:05Z","workspace_id":"9a8b7c6d-1e2f-4a3b-8c4d-5e6f7a8b9c0d","data":{"call_id":"c1"}}`
	whSig    = "17ec65a4986c477cbfeacb6c6151daea6f1c37dc6d2b3deefa2bb9d54cc0d1e0"
	whSigOld = "26f4ca97985af740818a1d9dc02e4e65911402e1414197ac5c1eca6180169e15" // con whsec_ffff...
	whSigTS1 = "6d16d85cbe23598141087804764f4db54f98a329fe4894111e0e9c752f2b488b" // con marca 1700000001
)

func whHeaders(ts, sig string) http.Header {
	h := http.Header{}
	if ts != "" {
		h.Set("X-Vocea-Timestamp", ts)
	}
	if sig != "" {
		h.Set("X-Vocea-Signature", sig)
	}
	return h
}

func at(sec int64) WebhookOption { return WithWebhookNow(time.Unix(sec, 0)) }

func TestVerifyWebhookValid(t *testing.T) {
	ev, err := VerifyWebhook([]byte(whBody), whHeaders(whTS, "v1="+whSig), whSecret, at(1700000000))
	mustNoErr(t, err)
	if ev.ID != "3f2b8c1e-5d4a-4b7e-9c1d-0a1b2c3d4e5f" || ev.Type != WebhookCallEnded || ev.CreatedAt != "2026-10-28T15:04:05Z" ||
		ev.WorkspaceID != "9a8b7c6d-1e2f-4a3b-8c4d-5e6f7a8b9c0d" || ev.Data["call_id"] != "c1" {
		t.Fatalf("%+v", ev)
	}
	if string(ev.Raw) != whBody {
		t.Fatalf("Raw = %s", ev.Raw)
	}
}

func TestVerifyWebhookVectors(t *testing.T) {
	// La firma del vector con otro secreto y con otra marca son distintas y no valen entre sí.
	if _, err := VerifyWebhook([]byte(whBody), whHeaders(whTS, "v1="+whSigOld), whSecret, at(1700000000)); err == nil {
		t.Fatal("la firma de otro secreto no debe valer")
	}
	if _, err := VerifyWebhook([]byte(whBody), whHeaders(whTS, "v1="+whSigOld), "whsec_ffffffffffffffffffffffffffffffff", at(1700000000)); err != nil {
		t.Fatalf("vector con el otro secreto: %v", err)
	}
	if _, err := VerifyWebhook([]byte(whBody), whHeaders("1700000001", "v1="+whSigTS1), whSecret, at(1700000001)); err != nil {
		t.Fatalf("vector con la marca 1700000001: %v", err)
	}
	if _, err := VerifyWebhook([]byte(whBody), whHeaders("1700000001", "v1="+whSig), whSecret, at(1700000001)); err == nil {
		t.Fatal("la firma de otra marca no debe valer")
	}
}

func TestVerifyWebhookRotation(t *testing.T) {
	bad := strings.Repeat("0", 64)
	for name, sig := range map[string]string{
		"mala y buena":         "v1=" + bad + ",v1=" + whSig,
		"buena y mala":         "v1=" + whSig + ",v1=" + bad,
		"con espacios":         "v1=" + bad + " , v1=" + whSig,
		"parte v0 ignorada":    "v0=" + bad + ",v1=" + whSig,
		"parte sin prefijo":    "basura," + "v1=" + whSig,
		"mayúsculas ignoradas": "v1=" + strings.ToUpper(whSig) + ",v1=" + whSig,
		"hex corto ignorado":   "v1=abc,v1=" + whSig,
		"hex no hexadecimal":   "v1=" + strings.Repeat("z", 64) + ",v1=" + whSig,
	} {
		if _, err := VerifyWebhook([]byte(whBody), whHeaders(whTS, sig), whSecret, at(1700000000)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Ninguna buena.
	for name, sig := range map[string]string{
		"solo mala":            "v1=" + bad,
		"solo v0":              "v0=" + whSig,
		"mayúsculas":           "v1=" + strings.ToUpper(whSig),
		"hex de otra longitud": "v1=" + whSig[:62],
		"hex más largo":        "v1=" + whSig + "00",
		"vacía":                "",
		"sin v1=":              whSig,
	} {
		_, err := VerifyWebhook([]byte(whBody), whHeaders(whTS, sig), whSecret, at(1700000000))
		if !errors.Is(err, ErrWebhookVerification) {
			t.Errorf("%s: err = %v; esperaba ErrWebhookVerification sin pánico", name, err)
		}
	}
}

func TestVerifyWebhookTamperedBody(t *testing.T) {
	_, err := VerifyWebhook([]byte(strings.Replace(whBody, "c1", "c2", 1)), whHeaders(whTS, "v1="+whSig), whSecret, at(1700000000))
	if !errors.Is(err, ErrWebhookVerification) || !strings.Contains(err.Error(), "no coincide") {
		t.Fatalf("err = %v", err)
	}
	// Reserializar cambia la firma.
	_, err = VerifyWebhook([]byte(strings.ReplaceAll(whBody, ",", ", ")), whHeaders(whTS, "v1="+whSig), whSecret, at(1700000000))
	if err == nil {
		t.Fatal("el cuerpo debe ser el crudo")
	}
}

func TestVerifyWebhookTolerance(t *testing.T) {
	h := whHeaders(whTS, "v1="+whSig)
	for _, d := range []int64{300, -300, 0} {
		if _, err := VerifyWebhook([]byte(whBody), h, whSecret, at(1700000000+d)); err != nil {
			t.Errorf("a %+d s: %v", d, err)
		}
	}
	for _, d := range []int64{301, -301, 100000} {
		_, err := VerifyWebhook([]byte(whBody), h, whSecret, at(1700000000+d))
		if !errors.Is(err, ErrWebhookVerification) || !strings.Contains(err.Error(), "fuera de tolerancia") {
			t.Errorf("a %+d s: err = %v", d, err)
		}
	}
	// Tolerancia propia.
	if _, err := VerifyWebhook([]byte(whBody), h, whSecret, at(1700000500), WithWebhookTolerance(10*time.Minute)); err != nil {
		t.Errorf("con 10 min: %v", err)
	}
	if _, err := VerifyWebhook([]byte(whBody), h, whSecret, at(1700000030), WithWebhookTolerance(10*time.Second)); err == nil {
		t.Error("con 10 s a 30 s debía fallar")
	}
	// Sin WithWebhookNow se usa el reloj real: una marca de 2023 está fuera.
	if _, err := VerifyWebhook([]byte(whBody), h, whSecret); err == nil {
		t.Error("con el reloj real, la marca de 2023 debía fallar")
	}
}

func TestVerifyWebhookHeaders(t *testing.T) {
	cases := map[string]http.Header{
		"sin timestamp":                whHeaders("", "v1="+whSig),
		"sin firma":                    whHeaders(whTS, ""),
		"timestamp raro":               whHeaders("17e8", "v1="+whSig),
		"timestamp vacío con espacios": whHeaders(" ", "v1="+whSig),
		"timestamp negativo":           whHeaders("-1700000000", "v1="+whSig),
		"timestamp largo":              whHeaders("1700000000000", "v1="+whSig),
		"timestamp decimal":            whHeaders("1700000000.5", "v1="+whSig),
	}
	for name, h := range cases {
		_, err := VerifyWebhook([]byte(whBody), h, whSecret, at(1700000000))
		if !errors.Is(err, ErrWebhookVerification) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	// Las cabeceras no distinguen mayúsculas, aunque el mapa se haya armado a mano.
	manual := http.Header{"x-vocea-timestamp": {whTS}, "X-VOCEA-SIGNATURE": {"v1=" + whSig}}
	if _, err := VerifyWebhook([]byte(whBody), manual, whSecret, at(1700000000)); err != nil {
		t.Fatalf("cabeceras con otras mayúsculas: %v", err)
	}
	// Varias líneas de X-Vocea-Signature.
	multi := http.Header{}
	multi.Add("X-Vocea-Timestamp", whTS)
	multi.Add("X-Vocea-Signature", "v1="+strings.Repeat("1", 64))
	multi.Add("X-Vocea-Signature", "v1="+whSig)
	if _, err := VerifyWebhook([]byte(whBody), multi, whSecret, at(1700000000)); err != nil {
		t.Fatalf("firma en una segunda línea: %v", err)
	}
}

func TestVerifyWebhookBadJSONAfterSignature(t *testing.T) {
	// La firma es correcta pero el cuerpo no es JSON: se decodifica después.
	body := `no es json`
	h := whHeaders(whTS, "v1="+signForTest(whSecret, whTS, body))
	_, err := VerifyWebhook([]byte(body), h, whSecret, at(1700000000))
	if !errors.Is(err, ErrWebhookVerification) {
		t.Fatalf("err = %v", err)
	}
	// Y el error nunca incluye el secreto.
	_, err = VerifyWebhook([]byte(whBody), whHeaders(whTS, "v1="+whSigOld), whSecret, at(1700000000))
	if strings.Contains(err.Error(), "whsec_") || strings.Contains(err.Error(), whSecret) {
		t.Fatalf("el error incluye el secreto: %v", err)
	}
}

func TestVerifyWebhookEventTypesAreOpen(t *testing.T) {
	body := `{"id":"1","type":"call.nuevo_tipo","created_at":"x","workspace_id":"w","data":{}}`
	ev, err := VerifyWebhook([]byte(body), whHeaders(whTS, "v1="+signForTest(whSecret, whTS, body)), whSecret, at(1700000000))
	mustNoErr(t, err)
	if ev.Type != "call.nuevo_tipo" || ev.Data == nil {
		t.Fatalf("%+v", ev)
	}
}
