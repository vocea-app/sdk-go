package vocea

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Tipos de evento de los webhooks de Calls. Type es un string abierto: pueden
// llegar tipos nuevos.
const (
	WebhookCallStarted        = "call.started"
	WebhookCallEnded          = "call.ended"
	WebhookCallAnalysisReady  = "call.analysis_ready"
	WebhookCallRecordingReady = "call.recording_ready"
	WebhookOrderUpdated       = "order.updated"
	WebhookCampaignPaused     = "campaign.paused"
	WebhookCampaignCompleted  = "campaign.completed"
	WebhookDataChanged        = "data.changed"
	WebhookCallbackScheduled  = "callback.scheduled"
	WebhookTest               = "webhook.test"
)

// CallsWebhookEvent es un evento de Calls ya verificado. Data es un mapa libre
// (sus campos están en la documentación de webhooks de Calls).
type CallsWebhookEvent struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	CreatedAt   string          `json:"created_at"`
	WorkspaceID string          `json:"workspace_id"`
	Data        map[string]any  `json:"data"`
	Raw         json.RawMessage `json:"-"`
}

// WebhookOption ajusta VerifyWebhook.
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	tolerance time.Duration
	now       time.Time
	nowSet    bool
}

// WithWebhookTolerance cambia la diferencia máxima entre la marca de tiempo y
// el reloj (300 s por omisión).
func WithWebhookTolerance(d time.Duration) WebhookOption {
	return func(c *webhookConfig) { c.tolerance = d }
}

// WithWebhookNow fija la hora actual (pruebas).
func WithWebhookNow(t time.Time) WebhookOption {
	return func(c *webhookConfig) { c.now, c.nowSet = t, true }
}

func webhookErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrWebhookVerification, fmt.Sprintf(format, args...))
}

// headerValues busca una cabecera sin distinguir mayúsculas, aunque el mapa no
// esté canonizado.
func headerValues(h http.Header, name string) []string {
	var out []string
	for k, vs := range h {
		if strings.EqualFold(k, name) {
			out = append(out, vs...)
		}
	}
	return out
}

// VerifyWebhook verifica la firma de una entrega de webhook de Calls, sin red y
// sin cliente, y devuelve el evento.
//
// payload tiene que ser el cuerpo CRUDO de la petición, byte a byte (en net/http,
// io.ReadAll(r.Body) antes de decodificar nada): volver a serializar el JSON
// cambia la firma. secret es el secreto completo "whsec_...".
//
//	firma = hex(HMAC-SHA256(secret, timestamp + "." + payload))
//	X-Vocea-Timestamp: segundos Unix del intento
//	X-Vocea-Signature: "v1=<hex>" o, durante una rotación, "v1=<nueva>,v1=<anterior>"
//
// Responda 2xx en menos de 10 s y deduplique por el id del evento: el SDK no lo
// hace. Un fallo responde a errors.Is(err, ErrWebhookVerification) y nunca
// incluye el secreto.
func VerifyWebhook(payload []byte, header http.Header, secret string, opts ...WebhookOption) (*CallsWebhookEvent, error) {
	cfg := webhookConfig{tolerance: 300 * time.Second}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	now := cfg.now
	if !cfg.nowSet {
		now = time.Now()
	}

	tsValues := headerValues(header, "X-Vocea-Timestamp")
	if len(tsValues) == 0 {
		return nil, webhookErr("falta la cabecera X-Vocea-Timestamp")
	}
	ts := strings.TrimSpace(tsValues[0])
	if !validTimestamp(ts) {
		return nil, webhookErr("X-Vocea-Timestamp no es una marca de tiempo válida")
	}
	secs, _ := strconv.ParseInt(ts, 10, 64)
	diff := now.Unix() - secs
	if diff < 0 {
		diff = -diff
	}
	if time.Duration(diff)*time.Second > cfg.tolerance {
		return nil, webhookErr("marca de tiempo fuera de tolerancia")
	}

	sigValues := headerValues(header, "X-Vocea-Signature")
	if len(sigValues) == 0 {
		return nil, webhookErr("falta la cabecera X-Vocea-Signature")
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write(payload)
	expected := mac.Sum(nil)

	matched := false
	for _, v := range sigValues {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			hexSig, ok := strings.CutPrefix(part, "v1=")
			if !ok || !validSigHex(hexSig) {
				continue
			}
			got, err := hex.DecodeString(hexSig)
			if err != nil {
				continue
			}
			// Sin cortocircuitar: se compara cada firma candidata.
			if hmac.Equal(got, expected) {
				matched = true
			}
		}
	}
	if !matched {
		return nil, webhookErr("la firma no coincide")
	}

	var ev CallsWebhookEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, webhookErr("el cuerpo no es JSON válido: %v", errors.Unwrap(err))
	}
	ev.Raw = append(json.RawMessage(nil), payload...)
	return &ev, nil
}

func validTimestamp(s string) bool {
	if len(s) < 1 || len(s) > 12 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// validSigHex: 64 hex en minúsculas.
func validSigHex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
