package vocea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// GET /tts-models es el único sitio del que el SDK saca providerId, que es lo
// que VoicesService.Clone exige. Antes se descartaba en silencio al
// deserializar y quien listaba modelos se quedaba sin poder clonar.
func TestModelsListConservaProviderIDYMaxCharacters(t *testing.T) {
	var metodo, ruta, autorizacion, consulta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		autorizacion, consulta = r.Header.Get("Authorization"), r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id":"modelo-1","name":"Minimax","description":"El bueno","isActive":true,"sortOrder":1,"createdAt":"2026-03-01T00:00:00.000Z","providerId":"prov-a","maxCharacters":5000},
			{"id":"modelo-2","name":"Inworld","description":null,"isActive":true,"sortOrder":2,"createdAt":"2026-03-02T00:00:00.000Z","providerId":"prov-b","maxCharacters":1000}
		]`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	modelos, err := c.Models.List(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/tts-models" {
		t.Errorf("ruta = %q, se esperaba /tts-models", ruta)
	}
	if autorizacion != "Bearer vca_test" {
		t.Errorf("Authorization = %q, se esperaba Bearer vca_test", autorizacion)
	}
	if consulta != "" {
		t.Errorf("query = %q, el listado no lleva parámetros", consulta)
	}
	if len(modelos) != 2 {
		t.Fatalf("modelos = %d, se esperaban 2", len(modelos))
	}
	if modelos[0].ProviderID != "prov-a" || modelos[1].ProviderID != "prov-b" {
		t.Errorf("providerId = %q y %q, se esperaban prov-a y prov-b", modelos[0].ProviderID, modelos[1].ProviderID)
	}
	if modelos[0].MaxCharacters != 5000 || modelos[1].MaxCharacters != 1000 {
		t.Errorf("maxCharacters = %d y %d, se esperaban 5000 y 1000", modelos[0].MaxCharacters, modelos[1].MaxCharacters)
	}
	// Los campos heredados de TtsModel siguen llegando: incrustar el tipo no
	// puede costar lo que ya servía el listado.
	if modelos[0].ID != "modelo-1" || modelos[0].Name != "Minimax" {
		t.Errorf("id/name = %q/%q, se esperaban modelo-1 y Minimax", modelos[0].ID, modelos[0].Name)
	}
	if modelos[0].Description == nil || *modelos[0].Description != "El bueno" {
		t.Errorf("description = %v, se esperaba El bueno", modelos[0].Description)
	}
	if modelos[1].Description != nil {
		t.Errorf("description = %v, un null de la API debe quedar en nil", *modelos[1].Description)
	}
	if !modelos[0].IsActive || modelos[1].SortOrder != 2 || modelos[0].CreatedAt != "2026-03-01T00:00:00.000Z" {
		t.Errorf("campos heredados perdidos: %+v", modelos[0])
	}
}

// El detalle devuelve TtsModel a secas porque la API no envía ahí providerId ni
// maxCharacters. Que el tipo tampoco los tenga es deliberado: si alguien los
// leyera de Get, obtendría un cero silencioso en vez de un fallo visible.
func TestModelsGetDevuelveElDetalleSinProviderID(t *testing.T) {
	var metodo, ruta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"modelo-1","name":"Minimax","description":"El bueno","isActive":true,"sortOrder":1,"createdAt":"2026-03-01T00:00:00.000Z"}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	modelo, err := c.Models.Get(context.Background(), "modelo-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/tts-models/modelo-1" {
		t.Errorf("ruta = %q, se esperaba /tts-models/modelo-1", ruta)
	}
	if modelo.ID != "modelo-1" || modelo.Name != "Minimax" {
		t.Errorf("id/name = %q/%q, se esperaban modelo-1 y Minimax", modelo.ID, modelo.Name)
	}
	if modelo.SortOrder != 1 || !modelo.IsActive {
		t.Errorf("modelo = %+v, se esperaba sortOrder 1 y activo", *modelo)
	}
	detalle := reflect.TypeOf(*modelo)
	for _, campo := range []string{"ProviderID", "MaxCharacters"} {
		if _, existe := detalle.FieldByName(campo); existe {
			t.Errorf("TtsModel tiene %s: el detalle no lo envía, ese campo solo vive en TtsModelListItem", campo)
		}
	}
	listado := reflect.TypeOf(TtsModelListItem{})
	for _, campo := range []string{"ProviderID", "MaxCharacters"} {
		if _, existe := listado.FieldByName(campo); !existe {
			t.Errorf("TtsModelListItem no tiene %s: el listado lo sirve y Clone lo necesita", campo)
		}
	}
}

// Son dos catálogos distintos —el completo de Minimax/ElevenLabs y el reducido
// de Inworld— en dos rutas distintas: /languages/lite no es un filtro de la otra.
func TestModelsLanguagesYLiteLanguagesUsanRutasDistintas(t *testing.T) {
	casos := []struct {
		nombre  string
		llamar  func(*Client) ([]TtsLanguage, error)
		ruta    string
		cuerpo  string
		primera string
	}{
		{
			nombre:  "Languages",
			llamar:  func(c *Client) ([]TtsLanguage, error) { return c.Models.Languages(context.Background()) },
			ruta:    "/tts-models/languages",
			cuerpo:  `[{"code":"es","name":"Español"},{"code":"en","name":"English"}]`,
			primera: "es",
		},
		{
			nombre:  "LiteLanguages",
			llamar:  func(c *Client) ([]TtsLanguage, error) { return c.Models.LiteLanguages(context.Background()) },
			ruta:    "/tts-models/languages/lite",
			cuerpo:  `[{"code":"en","name":"English"}]`,
			primera: "en",
		},
	}
	for _, caso := range casos {
		var metodo, ruta string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			metodo, ruta = r.Method, r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(caso.cuerpo))
		}))

		c := New("vca_test", WithBaseURL(srv.URL))
		idiomas, err := caso.llamar(c)
		srv.Close()
		if err != nil {
			t.Fatalf("%s: error inesperado: %v", caso.nombre, err)
		}
		if metodo != http.MethodGet {
			t.Errorf("%s: método = %q, se esperaba GET", caso.nombre, metodo)
		}
		if ruta != caso.ruta {
			t.Errorf("%s: ruta = %q, se esperaba %s", caso.nombre, ruta, caso.ruta)
		}
		if len(idiomas) == 0 {
			t.Fatalf("%s: no se deserializó ningún idioma", caso.nombre)
		}
		if idiomas[0].Code != caso.primera {
			t.Errorf("%s: code = %q, se esperaba %s", caso.nombre, idiomas[0].Code, caso.primera)
		}
		if idiomas[0].Name == "" {
			t.Errorf("%s: name vacío, se esperaba el nombre del idioma", caso.nombre)
		}
	}
}

// Config dice qué conjuntos de idiomas tiene habilitados la instancia: es lo que
// permite a un cliente saber si puede ofrecer el catálogo completo o solo el lite.
func TestModelsConfigDecodificaLosConjuntosHabilitados(t *testing.T) {
	var metodo, ruta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metodo, ruta = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"full":true,"lite":false}`))
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	cfg, err := c.Models.Config(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if metodo != http.MethodGet {
		t.Errorf("método = %q, se esperaba GET", metodo)
	}
	if ruta != "/tts-models/config" {
		t.Errorf("ruta = %q, se esperaba /tts-models/config", ruta)
	}
	if !cfg.Full {
		t.Error("Full = false, se esperaba true")
	}
	if cfg.Lite {
		t.Error("Lite = true, se esperaba false")
	}
}

// Pedir un modelo que no existe llega como *APIError con el 404 y el cuerpo de
// la API, no como una lista vacía que el llamante confundiría con un catálogo.
func TestModelsGetPropagaElErrorDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "TTS model not found"})
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	_, err := c.Models.Get(context.Background(), "no-existe")
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, se esperaba 404", apiErr.StatusCode)
	}
	if apiErr.Body["message"] != "TTS model not found" {
		t.Errorf("mensaje = %v, se esperaba el cuerpo íntegro de la API", apiErr.Body["message"])
	}
}

// Un 500 en el listado no puede devolver una lista vacía sin error: quien la
// recorra para elegir providerId debe enterarse de que no hubo catálogo.
func TestModelsListDevuelveErrorYNingunModeloSiFallaLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := New("vca_test", WithBaseURL(srv.URL))
	modelos, err := c.Models.List(context.Background())
	if err == nil {
		t.Fatal("se esperaba error y no hubo ninguno")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, se esperaba 500", apiErr.StatusCode)
	}
	if len(modelos) != 0 {
		t.Errorf("modelos = %+v, se esperaba ninguno", modelos)
	}
}
