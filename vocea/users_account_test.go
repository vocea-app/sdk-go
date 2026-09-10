package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// El perfil llega entero en GET /users/me, y trae el saldo con hasta 8
// decimales: si se truncara, el usuario vería un saldo distinto del que el
// backend le cobra.
func TestUsersMeDeserializaElPerfilCompleto(t *testing.T) {
	var ruta, metodo, autorizacion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo, autorizacion = r.URL.Path, r.Method, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"usr-1","email":"ana@vocea.app","fullName":"Ana Ruiz",
			"preferredLanguage":"es-ES","role":"user","isVerified":true,
			"balance":7.12345678,"createdAt":"2026-01-02T10:00:00.000Z",
			"updatedAt":"2026-03-04T11:30:00.000Z"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	usuario, err := c.Users.Me(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/users/me" {
		t.Errorf("ruta = %q, se esperaba /users/me", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if usuario.ID != "usr-1" || usuario.Email != "ana@vocea.app" {
		t.Errorf("id/email = %q/%q, se esperaban usr-1 y ana@vocea.app", usuario.ID, usuario.Email)
	}
	if usuario.FullName != "Ana Ruiz" {
		t.Errorf("FullName = %q, se esperaba Ana Ruiz (llega en camelCase)", usuario.FullName)
	}
	if usuario.PreferredLanguage != "es-ES" {
		t.Errorf("PreferredLanguage = %q, se esperaba es-ES", usuario.PreferredLanguage)
	}
	if usuario.Role != "user" || !usuario.IsVerified {
		t.Errorf("role/isVerified = %q/%v, se esperaban user y true", usuario.Role, usuario.IsVerified)
	}
	if usuario.Balance != 7.12345678 {
		t.Errorf("balance = %v, se esperaba 7.12345678 sin pérdida de precisión", usuario.Balance)
	}
	if usuario.CreatedAt != "2026-01-02T10:00:00.000Z" || usuario.UpdatedAt != "2026-03-04T11:30:00.000Z" {
		t.Errorf("createdAt/updatedAt = %q/%q, se esperaban las marcas de tiempo íntegras", usuario.CreatedAt, usuario.UpdatedAt)
	}
}

// La petición de actualización va en snake_case y la respuesta vuelve en
// camelCase: es la asimetría del contrato, no un descuido. Si el SDK mandara
// fullName el backend ignoraría el cambio en silencio.
func TestUsersUpdateEnviaSnakeCaseYRecibeCamelCase(t *testing.T) {
	var ruta, metodo, tipoContenido string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo, tipoContenido = r.URL.Path, r.Method, r.Header.Get("Content-Type")
		crudo, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(crudo, &cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v (%s)", err, crudo)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"usr-1","fullName":"Ana Ruiz","preferredLanguage":"en-US"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	usuario, err := c.Users.Update(context.Background(), UpdateUserRequest{
		FullName:          "Ana Ruiz",
		PreferredLanguage: "en-US",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPatch {
		t.Errorf("método = %q, se esperaba PATCH", metodo)
	}
	if ruta != "/users/me" {
		t.Errorf("ruta = %q, se esperaba /users/me", ruta)
	}
	if tipoContenido != "application/json" {
		t.Errorf("Content-Type = %q, se esperaba application/json", tipoContenido)
	}
	if cuerpo["full_name"] != "Ana Ruiz" {
		t.Errorf("full_name = %v, se esperaba Ana Ruiz en snake_case", cuerpo["full_name"])
	}
	if cuerpo["preferred_language"] != "en-US" {
		t.Errorf("preferred_language = %v, se esperaba en-US en snake_case", cuerpo["preferred_language"])
	}
	if _, hay := cuerpo["fullName"]; hay {
		t.Errorf("el cuerpo lleva fullName en camelCase: %v", cuerpo)
	}
	if usuario.FullName != "Ana Ruiz" || usuario.PreferredLanguage != "en-US" {
		t.Errorf("respuesta = %+v, se esperaba el perfil en camelCase ya deserializado", usuario)
	}
}

// PATCH es parcial: actualizar solo el nombre no debe mandar
// preferred_language, porque el backend lo tomaría como un cambio de idioma
// que el usuario nunca pidió. De eso se encarga el omitempty del request.
func TestUsersUpdateNoEnviaLosCamposVacios(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		crudo, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(crudo, &cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v (%s)", err, crudo)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"usr-1","fullName":"Ana Ruiz","preferredLanguage":"es-ES"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Users.Update(context.Background(), UpdateUserRequest{FullName: "Ana Ruiz"}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if _, hay := cuerpo["preferred_language"]; hay {
		t.Errorf("el cuerpo lleva preferred_language sin haberlo pedido: %v", cuerpo)
	}
	if len(cuerpo) != 1 || cuerpo["full_name"] != "Ana Ruiz" {
		t.Errorf("cuerpo = %v, se esperaba solo full_name", cuerpo)
	}
}

// El estado de la clave vive en una ruta propia y solo dice si existe: el
// backend guarda un hash, así que nunca puede devolver la clave en sí.
func TestUsersAPIKeyStatusConsultaSiExisteLaClave(t *testing.T) {
	var ruta, metodo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo = r.URL.Path, r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"hasApiKey":true}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	estado, err := c.Users.APIKeyStatus(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/users/me/api-key/status" {
		t.Errorf("ruta = %q, se esperaba /users/me/api-key/status", ruta)
	}
	if !estado.HasAPIKey {
		t.Error("HasAPIKey = false, se esperaba true: el JSON trae hasApiKey en camelCase")
	}
}

// Crear la clave es POST /users/me/api-key sin cuerpo, y la respuesta trae
// apiKey: es la única vez que la clave se puede leer, así que perderla al
// deserializar la deja irrecuperable.
func TestUsersCreateAPIKeyDevuelveLaClaveEnClaro(t *testing.T) {
	var ruta, metodo string
	var longitudCuerpo int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo, longitudCuerpo = r.URL.Path, r.Method, r.ContentLength
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"apiKey":"vca_nueva_clave"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	creada, err := c.Users.CreateAPIKey(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/users/me/api-key" {
		t.Errorf("ruta = %q, se esperaba /users/me/api-key", ruta)
	}
	if longitudCuerpo > 0 {
		t.Errorf("Content-Length = %d, se esperaba una petición sin cuerpo", longitudCuerpo)
	}
	if creada.APIKey != "vca_nueva_clave" {
		t.Errorf("APIKey = %q, se esperaba vca_nueva_clave", creada.APIKey)
	}
}

// Revocar la clave es la misma ruta que crearla, cambiando el verbo: es el
// método —y no el path— lo que separa emitir de revocar.
func TestUsersDeleteAPIKeyRevocaConDeleteYDevuelveElMensaje(t *testing.T) {
	var ruta, metodo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo = r.URL.Path, r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"API key revoked"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	mensaje, err := c.Users.DeleteAPIKey(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodDelete {
		t.Errorf("método = %q, se esperaba DELETE", metodo)
	}
	if ruta != "/users/me/api-key" {
		t.Errorf("ruta = %q, se esperaba /users/me/api-key", ruta)
	}
	if mensaje != "API key revoked" {
		t.Errorf("mensaje = %q, se esperaba API key revoked", mensaje)
	}
}

// Borrar la cuenta comparte ruta con leer y actualizar el perfil, así que el
// verbo es lo único que distingue una consulta de una baja irreversible.
// El backend contesta 204 y el SDK no debe intentar deserializar nada.
func TestUsersDeleteAccountUsaDeleteSobreElPerfil(t *testing.T) {
	var ruta, metodo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, metodo = r.URL.Path, r.Method
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Users.DeleteAccount(context.Background()); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodDelete {
		t.Errorf("método = %q, se esperaba DELETE", metodo)
	}
	if ruta != "/users/me" {
		t.Errorf("ruta = %q, se esperaba /users/me", ruta)
	}
}

// Con una clave revocada la API responde 401 sin `message`, solo con
// errorCode. El llamante tiene que poder distinguir ese caso por código, no
// leyendo el texto.
func TestUsersMePropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 401, "errorCode": "INVALID_API_KEY"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Users.Me(context.Background())
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, se esperaba 401", apiErr.StatusCode)
	}
	if apiErr.ErrorCode() != "INVALID_API_KEY" {
		t.Errorf("ErrorCode() = %q, se esperaba INVALID_API_KEY", apiErr.ErrorCode())
	}
	if apiErr.Error() != "vocea: API error 401: INVALID_API_KEY" {
		t.Errorf("Error() = %q, se esperaba que el mensaje cayera en el errorCode", apiErr.Error())
	}
}

// Un fallo al borrar la cuenta no puede quedarse en silencio: DeleteAccount
// solo devuelve error, y ese error es el de la API.
func TestUsersDeleteAccountPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "account has pending jobs"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	err := c.Users.DeleteAccount(context.Background())
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusConflict {
		t.Errorf("StatusCode = %d, se esperaba 409", apiErr.StatusCode)
	}
	if apiErr.Body["message"] != "account has pending jobs" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}

// Un PATCH sin campos gasta un viaje para no cambiar nada. Clone ya fallaba en
// el cliente ante una lista vacía de proveedores; esto lo deja coherente, y es
// lo que hace también el SDK de Python.
func TestUsersUpdateRechazaUnaPeticionVacia(t *testing.T) {
	var huboPeticion bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		huboPeticion = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"u1"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Users.Update(context.Background(), UpdateUserRequest{})
	if err == nil {
		t.Fatal("se esperaba error y no lo hubo")
	}
	if !strings.Contains(err.Error(), "at least one field") {
		t.Errorf("el error no explica el motivo: %v", err)
	}
	if huboPeticion {
		t.Error("no debe salir ninguna petición: el error se detecta en el cliente")
	}
}
