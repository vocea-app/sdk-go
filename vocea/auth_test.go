package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// El registro viaja en snake_case (full_name, birth_year), que no es la forma
// en la que la API devuelve luego el perfil (fullName). La asimetría es del
// backend: si alguien "unifica" las claves aquí, el alta deja de funcionar.
func TestAuthRegisterEnviaElCuerpoEnSnakeCaseYDevuelveElMensaje(t *testing.T) {
	var metodo, ruta, tipoContenido string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		tipoContenido = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"Verification email sent"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	mensaje, err := c.Auth.Register(context.Background(), RegisterRequest{
		FullName:     "Ada Lovelace",
		Email:        "ada@example.com",
		Password:     "secreta123",
		BirthYear:    1990,
		ReferralCode: "REF-7",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/register" {
		t.Errorf("ruta = %q, se esperaba /auth/register", ruta)
	}
	if tipoContenido != "application/json" {
		t.Errorf("Content-Type = %q, se esperaba application/json", tipoContenido)
	}
	if cuerpo["full_name"] != "Ada Lovelace" {
		t.Errorf("full_name = %v, se esperaba Ada Lovelace", cuerpo["full_name"])
	}
	if cuerpo["email"] != "ada@example.com" {
		t.Errorf("email = %v, se esperaba ada@example.com", cuerpo["email"])
	}
	if cuerpo["password"] != "secreta123" {
		t.Errorf("password = %v, se esperaba secreta123", cuerpo["password"])
	}
	if cuerpo["birth_year"] != float64(1990) {
		t.Errorf("birth_year = %v, se esperaba 1990 como número", cuerpo["birth_year"])
	}
	if cuerpo["referral_code"] != "REF-7" {
		t.Errorf("referral_code = %v, se esperaba REF-7", cuerpo["referral_code"])
	}
	if mensaje != "Verification email sent" {
		t.Errorf("mensaje = %q, se esperaba el campo message de la respuesta", mensaje)
	}
}

// El código de referido es opcional y lleva omitempty: mandar referral_code:""
// hace que el backend busque un afiliado con código vacío y rechace el alta.
func TestAuthRegisterOmiteElCodigoDeReferidoVacio(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Auth.Register(context.Background(), RegisterRequest{
		FullName:  "Ada Lovelace",
		Email:     "ada@example.com",
		Password:  "secreta123",
		BirthYear: 1990,
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if _, presente := cuerpo["referral_code"]; presente {
		t.Errorf("referral_code = %v, no debería viajar cuando está vacío", cuerpo["referral_code"])
	}
	if cuerpo["birth_year"] != float64(1990) {
		t.Errorf("birth_year = %v, se esperaba 1990: no lleva omitempty", cuerpo["birth_year"])
	}
}

// El SDK se publica antes de que el backend exija accept_terms, y el backend
// de hoy rechaza cualquier propiedad desconocida: el campo no debe viajar
// mientras quien llama no lo pase como verdadero (ni siquiera como false).
func TestAuthRegisterSinAcceptTermsOmiteElCampo(t *testing.T) {
	var crudo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		crudo = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Auth.Register(context.Background(), RegisterRequest{
		FullName:    "Ada Lovelace",
		Email:       "ada@example.com",
		Password:    "secreta123",
		BirthYear:   1990,
		AcceptTerms: false,
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if strings.Contains(crudo, "accept_terms") {
		t.Errorf("el cuerpo %s no debería llevar accept_terms", crudo)
	}
	var cuerpo map[string]any
	if err := json.Unmarshal([]byte(crudo), &cuerpo); err != nil {
		t.Fatalf("el cuerpo no es JSON válido: %v", err)
	}
	if len(cuerpo) != 4 {
		t.Errorf("el cuerpo tiene %d claves (%s), se esperaban las 4 de siempre", len(cuerpo), crudo)
	}
}

// Aceptar los términos es un acto de la persona: solo viaja cuando se pasó
// explícitamente como verdadero.
func TestAuthRegisterConAcceptTermsLoEnviaEnTrue(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if _, err := c.Auth.Register(context.Background(), RegisterRequest{
		FullName:    "Ada Lovelace",
		Email:       "ada@example.com",
		Password:    "secreta123",
		BirthYear:   1990,
		AcceptTerms: true,
	}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cuerpo["accept_terms"] != true {
		t.Errorf("accept_terms = %v, se esperaba true", cuerpo["accept_terms"])
	}
}

// Cuando el backend exija accept_terms, el desarrollador ve el mensaje del
// servidor intacto en el *APIError de siempre.
func TestAuthRegisterSinAceptarLosTerminosDevuelveAPIErrorConElMensaje(t *testing.T) {
	const mensaje = "Debes aceptar los Términos de Servicio y la Política de Privacidad"
	for _, estado := range []int{http.StatusBadRequest, http.StatusUnprocessableEntity} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(estado)
			_, _ = w.Write([]byte(`{"statusCode":` + strconv.Itoa(estado) + `,"message":["` + mensaje + `"],"error":"Bad Request"}`))
		}))

		c := New("", WithBaseURL(srv.URL))
		_, err := c.Auth.Register(context.Background(), RegisterRequest{
			FullName:  "Ada Lovelace",
			Email:     "ada@example.com",
			Password:  "secreta123",
			BirthYear: 1990,
		})
		srv.Close()

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("[%d] error = %T, se esperaba *APIError", estado, err)
		}
		if apiErr.StatusCode != estado {
			t.Errorf("StatusCode = %d, se esperaba %d", apiErr.StatusCode, estado)
		}
		if !strings.Contains(err.Error(), mensaje) {
			t.Errorf("[%d] error = %q, debería contener el mensaje del servidor", estado, err.Error())
		}
	}
}

// Register y Login son las únicas llamadas que existen para conseguir
// credenciales: tienen que funcionar con un cliente creado sin clave de API.
func TestAuthRegisterFuncionaSinClaveDeAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	defer srv.Close()

	c := New("", WithBaseURL(srv.URL))
	mensaje, err := c.Auth.Register(context.Background(), RegisterRequest{
		FullName:  "Ada Lovelace",
		Email:     "ada@example.com",
		Password:  "secreta123",
		BirthYear: 1990,
	})
	if err != nil {
		t.Fatalf("error inesperado sin clave de API: %v", err)
	}
	if mensaje != "ok" {
		t.Errorf("mensaje = %q, se esperaba ok", mensaje)
	}
}

// El login devuelve el token y el mismo perfil que GET /users/me. Quien acaba
// de iniciar sesión ya tiene el usuario entero: no debe hacer falta una
// segunda llamada para saber el saldo, el idioma o si está verificado.
func TestAuthLoginDeserializaElTokenYElPerfilCompleto(t *testing.T) {
	var metodo, ruta string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"access_token":"jwt-123",
			"user":{
				"id":"usr-1",
				"email":"ada@example.com",
				"fullName":"Ada Lovelace",
				"preferredLanguage":"es-ES",
				"role":"admin",
				"isVerified":true,
				"balance":10.42544375,
				"createdAt":"2026-01-02T03:04:05.000Z",
				"updatedAt":"2026-03-04T05:06:07.000Z"
			}
		}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	sesion, err := c.Auth.Login(context.Background(), "ada@example.com", "secreta123")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/login" {
		t.Errorf("ruta = %q, se esperaba /auth/login", ruta)
	}
	if cuerpo["email"] != "ada@example.com" || cuerpo["password"] != "secreta123" {
		t.Errorf("cuerpo = %v, se esperaban email y password", cuerpo)
	}
	if sesion.AccessToken != "jwt-123" {
		t.Errorf("AccessToken = %q, se esperaba jwt-123", sesion.AccessToken)
	}
	esperado := User{
		ID:                "usr-1",
		Email:             "ada@example.com",
		FullName:          "Ada Lovelace",
		PreferredLanguage: "es-ES",
		Role:              "admin",
		IsVerified:        true,
		Balance:           10.42544375,
		CreatedAt:         "2026-01-02T03:04:05.000Z",
		UpdatedAt:         "2026-03-04T05:06:07.000Z",
	}
	if sesion.User != esperado {
		t.Errorf("User = %+v, se esperaba el perfil entero %+v", sesion.User, esperado)
	}
}

// Unas credenciales malas llegan como *APIError con su errorCode intacto: es
// lo que permite distinguir "contraseña incorrecta" de "email sin verificar"
// sin mirar el texto del mensaje.
func TestAuthLoginPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"errorCode": "EMAIL_NOT_VERIFIED"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Auth.Login(context.Background(), "ada@example.com", "secreta123")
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
	if apiErr.ErrorCode() != "EMAIL_NOT_VERIFIED" {
		t.Errorf("ErrorCode() = %q, se esperaba EMAIL_NOT_VERIFIED", apiErr.ErrorCode())
	}
	if apiErr.Error() != "vocea: API error 401: EMAIL_NOT_VERIFIED" {
		t.Errorf("Error() = %q", apiErr.Error())
	}
}

// La verificación responde 204 sin cuerpo. El SDK no debe intentar
// deserializar nada ahí: un EOF convertiría un alta correcta en un error.
func TestAuthVerifyEmailEnviaElTokenYAceptaUn204(t *testing.T) {
	var metodo, ruta string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Auth.VerifyEmail(context.Background(), "tok-verify"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/verify-email" {
		t.Errorf("ruta = %q, se esperaba /auth/verify-email", ruta)
	}
	if len(cuerpo) != 1 || cuerpo["token"] != "tok-verify" {
		t.Errorf("cuerpo = %v, se esperaba solo {\"token\":\"tok-verify\"}", cuerpo)
	}
}

// Reenviar la verificación se pide por email, no por id: quien no ha entrado
// nunca no tiene todavía un id que dar.
func TestAuthResendVerificationEnviaElEmail(t *testing.T) {
	var metodo, ruta string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Auth.ResendVerification(context.Background(), "ada@example.com"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/resend-verification" {
		t.Errorf("ruta = %q, se esperaba /auth/resend-verification", ruta)
	}
	if len(cuerpo) != 1 || cuerpo["email"] != "ada@example.com" {
		t.Errorf("cuerpo = %v, se esperaba solo {\"email\":\"ada@example.com\"}", cuerpo)
	}
}

// La API responde lo mismo exista o no la cuenta, y el SDK devuelve nil en
// ambos casos. Es deliberado: propagar un 404 aquí convertiría el formulario
// de recuperación en un comprobador de qué correos están registrados. Si
// alguien "arregla" esto para avisar de que el email no existe, rompe eso.
func TestAuthForgotPasswordNoRevelaSiLaCuentaExiste(t *testing.T) {
	var rutas []string
	var cuerpos []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rutas = append(rutas, r.URL.Path)
		var cuerpo map[string]any
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		cuerpos = append(cuerpos, cuerpo)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	for _, email := range []string{"ada@example.com", "nadie@example.com"} {
		if err := c.Auth.ForgotPassword(context.Background(), email); err != nil {
			t.Fatalf("email=%s: error inesperado: %v", email, err)
		}
	}
	if len(rutas) != 2 || rutas[0] != "/auth/forgot-password" || rutas[1] != "/auth/forgot-password" {
		t.Errorf("rutas = %v, se esperaban dos POST a /auth/forgot-password", rutas)
	}
	if len(cuerpos) != 2 || cuerpos[0]["email"] != "ada@example.com" || cuerpos[1]["email"] != "nadie@example.com" {
		t.Errorf("cuerpos = %v, se esperaba el email en cada petición", cuerpos)
	}
}

// El reinicio manda {"token","new_password"}: la clave es new_password en
// snake_case, no newPassword. Con el nombre equivocado el backend responde
// 400 y el usuario se queda sin poder recuperar la cuenta.
func TestAuthResetPasswordEnviaTokenYNuevaClave(t *testing.T) {
	var metodo, ruta string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("el cuerpo no es JSON válido: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Auth.ResetPassword(context.Background(), "tok-reset", "nueva123"); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/reset-password" {
		t.Errorf("ruta = %q, se esperaba /auth/reset-password", ruta)
	}
	if len(cuerpo) != 2 {
		t.Errorf("cuerpo = %v, se esperaban solo token y new_password", cuerpo)
	}
	if cuerpo["token"] != "tok-reset" {
		t.Errorf("token = %v, se esperaba tok-reset", cuerpo["token"])
	}
	if cuerpo["new_password"] != "nueva123" {
		t.Errorf("new_password = %v, se esperaba nueva123 bajo la clave new_password", cuerpo["new_password"])
	}
}

// Logout no tiene cuerpo: la sesión que se cierra es la de la cabecera
// Authorization, así que esa cabecera sí tiene que ir.
func TestAuthLogoutPostSinCuerpoYConAutorizacion(t *testing.T) {
	var metodo, ruta, autorizacion, tipoContenido string
	var bytesCuerpo []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		autorizacion = r.Header.Get("Authorization")
		tipoContenido = r.Header.Get("Content-Type")
		bytesCuerpo, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	if err := c.Auth.Logout(context.Background()); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodPost {
		t.Errorf("método = %q, se esperaba POST", metodo)
	}
	if ruta != "/auth/logout" {
		t.Errorf("ruta = %q, se esperaba /auth/logout", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if len(bytesCuerpo) != 0 {
		t.Errorf("cuerpo = %q, se esperaba una petición sin cuerpo", bytesCuerpo)
	}
	if tipoContenido != "" {
		t.Errorf("Content-Type = %q, sin cuerpo no debe enviarse", tipoContenido)
	}
}

// Un token de reinicio caducado llega como *APIError aunque la respuesta no
// lleve resultado que deserializar: los métodos sin cuerpo de vuelta también
// tienen que propagar el fallo.
func TestAuthResetPasswordPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "reset token expired"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	err := c.Auth.ResetPassword(context.Background(), "tok-caducado", "nueva123")
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, se esperaba 400", apiErr.StatusCode)
	}
	if apiErr.Error() != "vocea: API error 400: reset token expired" {
		t.Errorf("Error() = %q", apiErr.Error())
	}
}
