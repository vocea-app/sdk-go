package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// El saldo del usuario se sirve en GET /users/me/balance. La ruta anterior
// desapareció del backend: no hay alias.
func TestUsersBalanceLlamaALaRutaCorrecta(t *testing.T) {
	var ruta, metodo, autorizacion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo, autorizacion = r.URL.Path, r.Method, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance":10.42544375}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	saldo, err := c.Users.Balance(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/users/me/balance" {
		t.Errorf("ruta = %q, se esperaba /users/me/balance", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if saldo.Balance != 10.42544375 {
		t.Errorf("saldo = %v, se esperaba 10.42544375 sin pérdida de precisión", saldo.Balance)
	}
}

// Un 402 del backend llega al llamante como *APIError, con el cuerpo intacto.
func TestUsersBalancePropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "not enough balance"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Users.Balance(context.Background()); err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	} else {
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error = %T, se esperaba *APIError", err)
		}
		if apiErr.StatusCode != http.StatusPaymentRequired {
			t.Errorf("StatusCode = %d, se esperaba 402", apiErr.StatusCode)
		}
		if apiErr.Body["message"] != "not enough balance" {
			t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
		}
		if apiErr.Error() != "vocea: API error 402: not enough balance" {
			t.Errorf("Error() = %q", apiErr.Error())
		}
	}
}
