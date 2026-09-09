package vocea

import (
	"fmt"
	"strings"
)

// statusText is the wording used when the API sends no readable hint at all.
// The keys are the statuses the API actually returns.
var statusText = map[int]string{
	400: "invalid request",
	401: "missing, invalid or revoked API key",
	402: "insufficient balance",
	403: "no permission over this resource",
	404: "resource not found",
	409: "conflict with the current state of the resource",
	413: "content too large",
	422: "the resource is not in a usable state",
	429: "too many requests",
	500: "internal API error",
}

// APIError is returned when the Vocea API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Body       map[string]any
}

// ErrorCode is the stable code of the API (INSUFFICIENT_BALANCE,
// VOICE_NOT_FOUND, UNSUPPORTED_AUDIO_FORMAT…) when it sends one, and an empty
// string when it does not. Prefer it over matching on the message to take
// decisions in the code that consumes the SDK.
func (e *APIError) ErrorCode() string {
	code, _ := e.Body["errorCode"].(string)
	return code
}

// describe picks the most useful text the body carries.
//
// The API sanitizes its errors and does not return `message`: it sends
// `{ statusCode, errorCode? }`. Reading only `message` produced messages like
// "vocea: API error 404: status 404" and dropped the errorCode, which is
// precisely the actionable part.
func (e *APIError) describe() string {
	switch msg := e.Body["message"].(type) {
	case string:
		if msg != "" {
			return msg
		}
	case []any:
		// Validation errors (400) arrive as a list of strings.
		parts := make([]string, 0, len(msg))
		for _, v := range msg {
			if s, ok := v.(string); ok && s != "" {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, ", ")
		}
	}
	if code := e.ErrorCode(); code != "" {
		return code
	}
	if text, ok := statusText[e.StatusCode]; ok {
		return text
	}
	return "unknown error"
}

func (e *APIError) Error() string {
	return fmt.Sprintf("vocea: API error %d: %s", e.StatusCode, e.describe())
}
