package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// El filtro global del backend sanitiza los errores: nunca envía message,
// sino {statusCode, errorCode?}. Leer solo message dejaba "status 402" y
// tiraba justo la parte accionable. La cadena es message, luego errorCode y
// luego un texto por statusCode.
func TestAPIErrorEligeElTextoMasUtilDelCuerpo(t *testing.T) {
	casos := []struct {
		nombre   string
		status   int
		cuerpo   map[string]any
		esperado string
	}{
		{
			nombre:   "une un message de tipo array con comas",
			status:   400,
			cuerpo:   map[string]any{"statusCode": 400.0, "message": []any{"a", "b"}},
			esperado: "vocea: API error 400: a, b",
		},
		{
			nombre:   "usa el message string cuando la API lo envía",
			status:   401,
			cuerpo:   map[string]any{"statusCode": 401.0, "message": "texto"},
			esperado: "vocea: API error 401: texto",
		},
		{
			nombre:   "cae al errorCode cuando no hay message",
			status:   402,
			cuerpo:   map[string]any{"statusCode": 402.0, "errorCode": "INSUFFICIENT_BALANCE"},
			esperado: "vocea: API error 402: INSUFFICIENT_BALANCE",
		},
		{
			nombre:   "ignora un array de messages vacío y sigue bajando la cadena",
			status:   404,
			cuerpo:   map[string]any{"statusCode": 404.0, "message": []any{}, "errorCode": "VOICE_NOT_FOUND"},
			esperado: "vocea: API error 404: VOICE_NOT_FOUND",
		},
		{
			nombre:   "ignora un message vacío y sigue bajando la cadena",
			status:   409,
			cuerpo:   map[string]any{"statusCode": 409.0, "message": "", "errorCode": "VOICE_ALREADY_PUBLIC"},
			esperado: "vocea: API error 409: VOICE_ALREADY_PUBLIC",
		},
		{
			nombre:   "cae al texto por statusCode cuando el cuerpo viene sanitizado del todo",
			status:   404,
			cuerpo:   map[string]any{"statusCode": 404.0},
			esperado: "vocea: API error 404: resource not found",
		},
		{
			nombre:   "cae a unknown error con un status que no está en la tabla",
			status:   418,
			cuerpo:   map[string]any{"statusCode": 418.0},
			esperado: "vocea: API error 418: unknown error",
		},
		{
			nombre:   "aguanta un cuerpo vacío sin inventarse un message",
			status:   500,
			cuerpo:   map[string]any{},
			esperado: "vocea: API error 500: internal API error",
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := &APIError{StatusCode: c.status, Body: c.cuerpo}
			if err.Error() != c.esperado {
				t.Errorf("Error() = %q, se esperaba %q", err.Error(), c.esperado)
			}
		})
	}
}

// El errorCode es el código estable de la API: se expone aparte para no
// obligar al que consume el SDK a comparar mensajes.
func TestAPIErrorExponeElErrorCodeAparte(t *testing.T) {
	conCodigo := &APIError{StatusCode: 402, Body: map[string]any{"errorCode": "INSUFFICIENT_BALANCE"}}
	if conCodigo.ErrorCode() != "INSUFFICIENT_BALANCE" {
		t.Errorf("ErrorCode() = %q, se esperaba INSUFFICIENT_BALANCE", conCodigo.ErrorCode())
	}
	sinCodigo := &APIError{StatusCode: 500, Body: map[string]any{}}
	if sinCodigo.ErrorCode() != "" {
		t.Errorf("ErrorCode() = %q, se esperaba vacío cuando la API no lo manda", sinCodigo.ErrorCode())
	}
}

// Un 402 real del backend viaja sanitizado —solo statusCode y errorCode— y
// tiene que llegar al llamante con el mensaje ya legible.
func TestUnErrorSanitizadoDeLaAPILlegaConMensajeUtil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"statusCode": 402,
			"errorCode":  "INSUFFICIENT_BALANCE",
		})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Users.Balance(context.Background())
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.Error() != "vocea: API error 402: INSUFFICIENT_BALANCE" {
		t.Errorf("Error() = %q, se esperaba el errorCode en el mensaje", apiErr.Error())
	}
	if apiErr.ErrorCode() != "INSUFFICIENT_BALANCE" {
		t.Errorf("ErrorCode() = %q, se esperaba INSUFFICIENT_BALANCE", apiErr.ErrorCode())
	}
}

// Un cuerpo que no es JSON —un 502 de un proxy, por ejemplo— no deja pista
// alguna: el SDK no debe fabricar un message, sino describir el status.
func TestUnCuerpoNoJSONCaeAlTextoDelStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("<html>502 Bad Gateway</html>"))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Users.Balance(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if _, hay := apiErr.Body["message"]; hay {
		t.Errorf("Body = %v, no debe inventarse un message que la API no mandó", apiErr.Body)
	}
	if apiErr.Error() != "vocea: API error 500: internal API error" {
		t.Errorf("Error() = %q, se esperaba el texto del status 500", apiErr.Error())
	}
}
