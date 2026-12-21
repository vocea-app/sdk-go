package vocea

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Centinelas para errors.Is. Cada error del SDK responde a la suya y, cuando
// la jerarquía tiene un padre, también a la del padre: un insufficient_scope
// es ErrInsufficientScope y ErrPermissionDenied; un 503 es ErrServiceUnavailable
// y ErrServer.
var (
	ErrConfig              = errors.New("vocea: configuración inválida")
	ErrDiscovery           = errors.New("vocea: descubrimiento no disponible")
	ErrProductUnavailable  = errors.New("vocea: producto no publicado en el descubrimiento")
	ErrConnection          = errors.New("vocea: error de conexión")
	ErrTimeout             = errors.New("vocea: tiempo de espera agotado")
	ErrInvalidArgument     = errors.New("vocea: argumento inválido")
	ErrWebhookVerification = errors.New("vocea: webhook no verificado")

	ErrBadRequest         = errors.New("vocea: solicitud inválida (400/422)")
	ErrUnauthenticated    = errors.New("vocea: no autenticado (401)")
	ErrPaymentRequired    = errors.New("vocea: pago requerido (402)")
	ErrPermissionDenied   = errors.New("vocea: permiso denegado (403)")
	ErrInsufficientScope  = errors.New("vocea: ámbito insuficiente")
	ErrAPIKeyNotAllowed   = errors.New("vocea: la ruta no admite claves de API")
	ErrProductNotEntitled = errors.New("vocea: la organización no tiene el producto")
	ErrNotFound           = errors.New("vocea: no encontrado (404)")
	ErrConflict           = errors.New("vocea: conflicto (409)")
	ErrRateLimited        = errors.New("vocea: demasiadas peticiones (429)")
	ErrServer             = errors.New("vocea: error del servidor (5xx)")
	ErrServiceUnavailable = errors.New("vocea: servicio no disponible (503)")
)

// maxErrorBody es lo máximo del cuerpo de un error que se conserva en
// APIError.Body.
const maxErrorBody = 64 << 10

// APIError es la respuesta HTTP no 2xx de cualquiera de las tres APIs. Las tres
// hablan formatos de error distintos; el SDK los reduce a estos campos.
type APIError struct {
	Status int
	// Code está normalizado: el código de la API en minúsculas
	// ("INSUFFICIENT_BALANCE" -> "insufficient_balance") o, si no mandó
	// ninguno, uno derivado del estado ("bad_gateway", "not_found"...).
	Code string
	// RawCode es el código tal cual llegó ("INSUFFICIENT_BALANCE",
	// "insufficient_scope" o "" si no vino).
	RawCode string
	Message string
	Field   string
	Details map[string]any
	// Product es "account", "speech", "calls" o el código del producto.
	Product string
	// RequestID es la cabecera X-Request-Id, si vino.
	RequestID string
	// RetryAfter es la espera que pidió el servidor; 0 si no pidió ninguna.
	RetryAfter time.Duration
	// Body es el cuerpo crudo de la respuesta (hasta 64 KiB).
	Body []byte

	// retryAfterSet distingue "Retry-After: 0" de "sin Retry-After".
	retryAfterSet bool
}

// Error da "vocea: <producto> <estado> <código>: <mensaje>", con el ámbito y el
// identificador de la petición si los hay. Nunca incluye la clave.
func (e *APIError) Error() string {
	var b strings.Builder
	b.WriteString("vocea: ")
	if e.Product != "" {
		b.WriteString(e.Product)
		b.WriteByte(' ')
	}
	b.WriteString(strconv.Itoa(e.Status))
	b.WriteByte(' ')
	b.WriteString(e.Code)
	b.WriteString(": ")
	b.WriteString(e.Message)
	if s := e.RequiredScope(); s != "" {
		b.WriteString(" (scope: ")
		b.WriteString(s)
		b.WriteByte(')')
	}
	if e.RequestID != "" {
		b.WriteString(" [request_id=")
		b.WriteString(e.RequestID)
		b.WriteByte(']')
	}
	return b.String()
}

// RequiredScope es el ámbito que faltaba (details.scope) cuando Code es
// "insufficient_scope"; vacío en cualquier otro caso.
func (e *APIError) RequiredScope() string {
	if e.Code != "insufficient_scope" {
		return ""
	}
	s, _ := e.Details["scope"].(string)
	return s
}

// Is implementa la jerarquía de errors.Is: la clase se elige primero por
// código y luego por estado, y cada clase responde también por su padre.
func (e *APIError) Is(target error) bool {
	byCode := e.Code == "insufficient_scope" || e.Code == "api_key_not_allowed" || e.Code == "product_not_entitled"
	switch target {
	case ErrInsufficientScope:
		return e.Code == "insufficient_scope"
	case ErrAPIKeyNotAllowed:
		return e.Code == "api_key_not_allowed"
	case ErrProductNotEntitled:
		return e.Code == "product_not_entitled"
	case ErrPermissionDenied:
		return e.Status == http.StatusForbidden || byCode
	case ErrBadRequest:
		return !byCode && (e.Status == http.StatusBadRequest || e.Status == http.StatusUnprocessableEntity)
	case ErrUnauthenticated:
		return !byCode && e.Status == http.StatusUnauthorized
	case ErrPaymentRequired:
		return !byCode && e.Status == http.StatusPaymentRequired
	case ErrNotFound:
		return !byCode && e.Status == http.StatusNotFound
	case ErrConflict:
		return !byCode && e.Status == http.StatusConflict
	case ErrRateLimited:
		return !byCode && e.Status == http.StatusTooManyRequests
	case ErrServer:
		return e.Status >= 500 && e.Status <= 599
	case ErrServiceUnavailable:
		return e.Status == http.StatusServiceUnavailable
	}
	return false
}

// ConnectionError es un fallo de red sin respuesta HTTP: DNS, conexión
// rechazada o cortada, o tiempo agotado. Unwrap devuelve la causa, de modo que
// errors.Is(err, context.Canceled) y errors.Is(err, context.DeadlineExceeded)
// funcionan.
type ConnectionError struct {
	Product string
	Err     error

	timeout    bool
	beforeSend bool
}

func (e *ConnectionError) Error() string {
	what := "error de conexión"
	if e.timeout {
		what = "tiempo de espera agotado"
	}
	if e.Product != "" {
		return fmt.Sprintf("vocea: %s: %s: %v", e.Product, what, e.Err)
	}
	return fmt.Sprintf("vocea: %s: %v", what, e.Err)
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// Timeout dice si el fallo fue un tiempo agotado.
func (e *ConnectionError) Timeout() bool { return e.timeout }

func (e *ConnectionError) Is(target error) bool {
	return target == ErrConnection || (target == ErrTimeout && e.timeout)
}

// DiscoveryError: el documento de descubrimiento es ilegible, de una versión
// no soportada, o la cuenta es inalcanzable y no hay copia utilizable.
type DiscoveryError struct {
	Message string
	Err     error
}

func (e *DiscoveryError) Error() string {
	if e.Err != nil {
		return "vocea: " + e.Message + ": " + e.Err.Error()
	}
	return "vocea: " + e.Message
}

func (e *DiscoveryError) Unwrap() error { return e.Err }

func (e *DiscoveryError) Is(target error) bool { return target == ErrDiscovery }

// ProductUnavailableError: el descubrimiento es válido pero no publica ese
// producto. No es un error HTTP y no se intenta ningún otro host.
type ProductUnavailableError struct {
	Product    string
	AccountURL string
}

func (e *ProductUnavailableError) Error() string {
	return fmt.Sprintf("vocea: el producto «%s» no está publicado en el descubrimiento de %s", e.Product, e.AccountURL)
}

func (e *ProductUnavailableError) Is(target error) bool { return target == ErrProductUnavailable }

// configErr construye un error que responde a ErrConfig.
func configErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConfig, fmt.Sprintf(format, args...))
}

// argErr construye un error que responde a ErrInvalidArgument. Se devuelve sin
// tocar la red.
func argErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidArgument, fmt.Sprintf(format, args...))
}

// statusMessage es el texto en español cuando la API no manda ninguno.
var statusMessage = map[int]string{
	400: "Solicitud inválida",
	401: "API key ausente, inválida o revocada",
	402: "Saldo insuficiente",
	403: "Sin permiso sobre este recurso",
	404: "Recurso no encontrado",
	405: "Método no permitido",
	409: "Conflicto con el estado actual del recurso",
	413: "Contenido demasiado grande",
	415: "Tipo de contenido no soportado",
	422: "La solicitud no se puede procesar",
	429: "Demasiadas peticiones",
	500: "Error interno de la API",
	502: "Puerta de enlace inválida",
	503: "Servicio no disponible",
	504: "Tiempo de espera agotado en la puerta de enlace",
}

// statusCode es el código por estado cuando la API no manda ninguno.
var statusCode = map[int]string{
	400: "bad_request",
	401: "unauthenticated",
	402: "payment_required",
	403: "forbidden",
	404: "not_found",
	405: "method_not_allowed",
	409: "conflict",
	413: "payload_too_large",
	415: "unsupported_media_type",
	422: "unprocessable_entity",
	429: "rate_limited",
	500: "internal_error",
	502: "bad_gateway",
	503: "service_unavailable",
	504: "gateway_timeout",
}

// newAPIError lee una respuesta de error en cualquiera de los tres formatos:
//
//	cuenta y Calls  {"error":{"code","message","field"?,"details"?}}
//	Speech          {"statusCode":N,"errorCode"?,"details"?}
//	cualquier otro  (HTML de Cloudflare, cuerpo vacío, JSON sin esas formas)
func newAPIError(status int, header http.Header, body []byte, product string, now time.Time) *APIError {
	if len(body) > maxErrorBody {
		body = body[:maxErrorBody]
	}
	e := &APIError{
		Status:    status,
		Product:   product,
		RequestID: header.Get("X-Request-Id"),
		Body:      append([]byte(nil), body...),
		Details:   map[string]any{},
	}

	var top map[string]json.RawMessage
	if json.Unmarshal(body, &top) == nil && top != nil {
		parsed := false
		if raw, ok := top["error"]; ok {
			var inner struct {
				Code    string         `json:"code"`
				Message string         `json:"message"`
				Field   string         `json:"field"`
				Details map[string]any `json:"details"`
			}
			if json.Unmarshal(raw, &inner) == nil && (inner.Code != "" || inner.Message != "") {
				e.RawCode, e.Message, e.Field = inner.Code, inner.Message, inner.Field
				if inner.Details != nil {
					e.Details = inner.Details
				}
				parsed = true
			}
		}
		if !parsed {
			_, hasStatus := top["statusCode"]
			_, hasCode := top["errorCode"]
			if hasStatus || hasCode {
				_ = json.Unmarshal(top["errorCode"], &e.RawCode)
				var details map[string]any
				if json.Unmarshal(top["details"], &details) == nil && details != nil {
					e.Details = details
				}
				var msg string
				if json.Unmarshal(top["message"], &msg) == nil {
					e.Message = msg
				}
			}
		}
	}

	if e.RawCode != "" {
		e.Code = strings.ToLower(e.RawCode)
	} else if c, ok := statusCode[status]; ok {
		e.Code = c
	} else {
		e.Code = "http_" + strconv.Itoa(status)
	}
	if e.Message == "" {
		if m, ok := statusMessage[status]; ok {
			e.Message = m
		} else {
			e.Message = "Error HTTP " + strconv.Itoa(status)
		}
	}

	if v := strings.TrimSpace(header.Get("Retry-After")); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
			e.RetryAfter, e.retryAfterSet = time.Duration(secs)*time.Second, true
		} else if t, err := http.ParseTime(v); err == nil {
			d := t.Sub(now)
			if d < 0 {
				d = 0
			}
			e.RetryAfter, e.retryAfterSet = d, true
		}
	}
	if !e.retryAfterSet {
		if s, ok := e.Details["retry_after_s"].(float64); ok && s >= 0 {
			e.RetryAfter = time.Duration(s * float64(time.Second))
		}
	}
	return e
}
